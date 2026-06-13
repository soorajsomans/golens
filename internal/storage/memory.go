package storage

import (
	"errors"
	"sync"

	"github.com/soorajsomans/golens/pkg/models"
)

type MemoryRepository struct {
	mu        sync.RWMutex
	snapshots []*models.RuntimeSnapshot
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		snapshots: make([]*models.RuntimeSnapshot, 0),
	}
}

func (r *MemoryRepository) Save(snapshot *models.RuntimeSnapshot) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.snapshots = append(r.snapshots, snapshot)
	return nil
}

func (r *MemoryRepository) GetLatest() (*models.RuntimeSnapshot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.snapshots) == 0 {
		return nil, errors.New("no snapshots found")
	}

	return r.snapshots[len(r.snapshots)-1], nil
}

func (r *MemoryRepository) GetHistory(limit int) ([]*models.RuntimeSnapshot, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if limit > len(r.snapshots) {
		limit = len(r.snapshots)
	}

	start := len(r.snapshots) - limit

	return r.snapshots[start:], nil
}
