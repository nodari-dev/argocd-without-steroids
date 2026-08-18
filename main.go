package main

import (
	"fmt"
	"os"

	"github.com/go-git/go-git/v6"
)

func check_if_error(err error){
	if err != nil{
		fmt.Printf("ERROR: %s\n", err.Error())
	}
}

func main(){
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
	const repo = "https://github.com/nodari-dev/argocd-without-steroids/tree/playground"
	fmt.Println("Lets pull the repo")

	path, err := os.Getwd()
	check_if_error(err)

	_, err = git.PlainClone(path + "/tmp", &git.CloneOptions{
		URL: repo,
		Progress: os.Stdout,
	})

	check_if_error(err)

}
