package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	// "github.com/go-git/go-git/v6"
	// "github.com/go-git/go-git/v6/storage/memory"
)

func check_if_error(err error){
	if err != nil{
		fmt.Printf("ERROR: %s\n", err.Error())
	}
}

func controller(ctx context.Context, wg *sync.WaitGroup){
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select{
		case <- ticker.C:
			fmt.Println("call made")
		case <- ctx.Done():
			fmt.Printf("\n TERMINATED CONTROLLER")
			wg.Done()
			return
		}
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

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	var wg sync.WaitGroup

	wg.Add(1)
	go controller(ctx, &wg)

	wg.Wait()
	// const repo = "https://github.com/nodari-dev/argocd-without-steroids"
	// fmt.Println("Lets pull the repo")
	//
	// r, err := git.Clone(memory.NewStorage(), nil, &git.CloneOptions{
	// 	URL: repo,
	// })
	//
	// check_if_error(err)
	//
	// ref, err := r.Head()
	// check_if_error(err)
	//
	// fmt.Println(ref.Hash().String())
}
