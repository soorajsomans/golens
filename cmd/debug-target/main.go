package main

import (
	"context"
	"fmt"
	"log"

	"github.com/soorajsomans/golens/internal/profiles"
	"github.com/soorajsomans/golens/internal/target"
)

func main() {

	pprofTarget := target.NewPprofTarget(
		"sample-app",
		"http://localhost:6060",
	)

	service := profiles.NewService(pprofTarget)

	summary, err := service.HeapSummary(
		context.Background(),
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("======================================")
	fmt.Printf("Target       : %s\n", summary.TargetName)
	fmt.Printf("Heap Usage   : %.2f MB\n",
		float64(summary.TotalBytes)/(1024*1024))
	fmt.Printf("Profile Time : %s\n",
		summary.ProfileTime.Format("15:04:05"))
	fmt.Println("======================================")

	fmt.Println()
	fmt.Println("Top Allocators:")
	fmt.Println("--------------------------------------")

	for i, alloc := range summary.TopAllocations {

		if i >= 10 {
			break
		}

		fmt.Printf(
			"%-50s %10.2f MB\n",
			alloc.Function,
			float64(alloc.FlatBytes)/(1024*1024),
		)
	}
}
