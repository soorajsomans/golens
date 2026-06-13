package storage

import "github.com/soorajsomans/golens/pkg/models"

type SnapshotRepository interface {
	Save(snapshot *models.RuntimeSnapshot) error

	GetLatest() (*models.RuntimeSnapshot, error)

	GetHistory(limit int) ([]*models.RuntimeSnapshot, error)
}
