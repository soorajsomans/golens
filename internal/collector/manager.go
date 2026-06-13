package collector

import (
	"log"
	"time"

	collectorRuntime "github.com/soorajsomans/golens/internal/runtime"
	"github.com/soorajsomans/golens/internal/storage"
)

type Manager struct {
	collector collectorRuntime.Collector
	repo      storage.SnapshotRepository
	interval  time.Duration
}

func NewManager(
	collector collectorRuntime.Collector,
	repo storage.SnapshotRepository,
	interval time.Duration,
) *Manager {
	return &Manager{
		collector: collector,
		repo:      repo,
		interval:  interval,
	}
}

func (m *Manager) Start() {
	ticker := time.NewTicker(m.interval)

	go func() {
		for {
			snapshot, err := m.collector.Collect()
			if err != nil {
				log.Printf("collect error: %v", err)
				continue
			}

			_ = m.repo.Save(snapshot)

			<-ticker.C
		}
	}()
}
