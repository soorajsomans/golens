package analyzer

import "github.com/soorajsomans/golens/pkg/models"

type Analyzer interface {
	Analyze(snapshot *models.RuntimeSnapshot)
}
