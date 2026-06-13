package main

import (
	"log"
	"net/http"
	"time"

	"github.com/soorajsomans/golens/internal/api"
	"github.com/soorajsomans/golens/internal/collector"
	runtimeCollector "github.com/soorajsomans/golens/internal/runtime"
	"github.com/soorajsomans/golens/internal/storage"
)

func main() {
	repo := storage.NewMemoryRepository()

	runtimeColelctor := runtimeCollector.NewRuntimeCollector()

	manager := collector.NewManager(
		runtimeColelctor,
		repo,
		1*time.Second,
	)

	manager.Start()

	handler := api.NewHandler(repo)

	router := api.NewRouter(handler)

	log.Println("GoLens server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
