package main

import "fmt"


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
	fmt.Println("balls??")
}
