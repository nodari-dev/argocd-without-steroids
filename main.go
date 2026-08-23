package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/storage/memory"
	"github.com/goccy/go-yaml"
)

func check_if_error(err error) {
	if err != nil {
		fmt.Printf("ERROR: %s\n", err.Error())
	}
}

const repo = "https://github.com/nodari-dev/argocd-without-steroids"
const repo_branch = "playground"


type ManifestCache struct {
	files map[string][]byte
}

func getManifests(dir string) ([]string, error){
	var manifests []string

	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}		

		// Do not add path to arr but iterate inside
		if entry.IsDir() {
			return nil
		}

		fileExtention := filepath.Ext(path)

		if fileExtention == ".yaml" || fileExtention == ".yml"{
			manifests = append(manifests, path)
		}


		return nil
	})

	return manifests, err
}

func controller(ctx context.Context, wg *sync.WaitGroup, globalState *GlobalState) {
	// what to do:
	// 1. compare revision
	// 2. clone if new rev
	// 3. parse
	// 4. compare
	// 5. apply

	// How diff works?
	// 1. git comparison with cluser
	// 2. git is the same but cluser was updated munually

	// for now I will cover only the option 1:
	// 1. create of a manifest
	// 2. update of manifest
	// 3. deletion of manifest
	// we get new git revision
	// TODO: CHECK WHICH FILES CHANGED
	// get all manifest and call k8s to compare for changes
	// COMPARISON will provide check for fields and nested fields
	// it should chose that field1 and field1 are diffent (including nesting)
	// not just 'two files are different'
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			r, err := git.CloneContext(ctx, memory.NewStorage(), nil, &git.CloneOptions{
				URL:           repo,
				ReferenceName: plumbing.NewBranchReferenceName(repo_branch),
				SingleBranch:  true,
			})

			check_if_error(err)

			ref, err := r.Head()
			check_if_error(err)

			if ref.Hash() != globalState.latestRevision {
				// TODO: CHECK WHICH FILES CHANGED
				globalState.latestRevision = ref.Hash()
				fmt.Println("New revision detected:", globalState.latestRevision.String())

				dir, err := os.MkdirTemp("", "tmp-argo-without-steroids")
				check_if_error(err)
				fmt.Println("Clonning into: ", dir)

				_, err = git.PlainCloneContext(ctx, dir, &git.CloneOptions{
					URL:           repo,
					ReferenceName: plumbing.NewBranchReferenceName(repo_branch),
					SingleBranch:  true,
					Progress: os.Stdout,
				})

				if err != nil{
					os.RemoveAll(dir)
					fmt.Println("Could not clone repo: ", err.Error())
					return
				}

				manifests, err := getManifests(dir)
				if err != nil {
					// TODO: errro handling
					fmt.Println(err.Error())
				}

				for _, manifestPath := range manifests{
					content, err := os.ReadFile(manifestPath)
					if err != nil {
						// TODO: errro handling
						fmt.Println(err.Error())
					}

					globalState.manifestCache.files[manifestPath] = content
				}


				for key, value := range globalState.manifestCache.files{
					fmt.Println(key, ": ", value)
				}
			}
		case <-ctx.Done():
			fmt.Println("TERMINATED CONTROLLER")
			wg.Done()
			return
		}
	}
}

type GlobalState struct {
	latestRevision plumbing.Hash
	manifestCache ManifestCache
}

type Metadata struct {
	name string
}

type Manifest struct {
	apiVersion string
	kind       string
	metadata   Metadata
}

func parseYaml() {
	// var v struct {
	// 	A int
	// 	B string
	// }
	// v.A = 1
	// v.B = "hello"
	// bytes, err := yaml.Marshal(v)
	// if err != nil {
	// 	//...
	// }
	// fmt.Println(string(bytes)) // "a: 1\nb: hello\n"
	const yml = `
apiVersion: apps/v1
kind: Deployment
metadata:
  name: my-app
spec:
	replicas: 3
`

	var manifest Manifest
	err := yaml.Unmarshal([]byte(yml), &manifest)
	check_if_error(err)
	fmt.Println(manifest.apiVersion, manifest.metadata)
}

func main() {
	// 1. yaml reader
	// 1.1 configurate argocd using yaml (this shit is namespace in k8s cluster)
	// 2. github repo puller
	// 2.1 monitor github repo changes -> webhooks?
	// 3. storage for application status
	// 4. comparison of actual and desired state (reconcilation loop?)
	// 5. apply new updated state using kubectl apply
	// 6. statuses: SYNCED, OUT OF SYNC
	// 7. application heath: HEALTHY, BROKEN
	// 7.1 how to communicate with cluster or pods -> CLI?
	// 7.2 automatic rollback?
	// 7.3 some basic ui with server?
	// 7.4 application status will contain all the pods info??

	// ==== Future enum for kind recognitions ====
	// Pod
	// Deployment
	// StatefulSet
	// DaemonSet
	// Service
	// ConfigMap
	// Secret
	// Namespace
	// Job
	// CronJob
	// Ingress
	// ServiceAccount
	// Role
	// RoleBinding
	// PersistentVolume
	// PersistentVolumeClaim

	// ==== Things to look at ====
	// kind
	// namespace
	// name

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	var globalState GlobalState
	globalState.manifestCache = ManifestCache{}
	globalState.manifestCache.files = make(map[string][]byte)

	var wg sync.WaitGroup

	wg.Add(1)
	go controller(ctx, &wg, &globalState)

	wg.Wait()
}
