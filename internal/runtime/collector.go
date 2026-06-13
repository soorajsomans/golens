package runtime

import (
	stdruntime "runtime"
	"time"

	"github.com/soorajsomans/golens/pkg/models"
)

type Collector interface {
	Collect() (*models.RuntimeSnapshot, error)
}

type RuntimeCollector struct{}

func NewRuntimeCollector() *RuntimeCollector {
	return &RuntimeCollector{}
}

func (c *RuntimeCollector) Collect() (*models.RuntimeSnapshot, error) {
	var memStats stdruntime.MemStats

	stdruntime.ReadMemStats(&memStats)

	return &models.RuntimeSnapshot{
		Timestamp:   time.Now(),
		Goroutines:  stdruntime.NumGoroutine(),
		HeapAlloc:   memStats.HeapAlloc,
		HeapSys:     memStats.HeapSys,
		HeapObjects: memStats.HeapObjects,
		NumGC:       memStats.NumGC,
	}, nil
}
