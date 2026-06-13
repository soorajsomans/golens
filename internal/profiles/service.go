package profiles

import (
	"context"
	"time"

	"github.com/soorajsomans/golens/internal/parser"
	"github.com/soorajsomans/golens/internal/target"
)

type Service struct {
	target target.Target
}

func NewService(t target.Target) *Service {
	return &Service{
		target: t,
	}
}

func (s *Service) TargetName() string {
	return s.target.Name()
}

func (s *Service) CollectHeap(
	ctx context.Context,
) (*Profile, error) {

	data, err := s.target.HeapProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &Profile{
		Type:      TypeHeap,
		Timestamp: time.Now(),
		Data:      data,
	}, nil
}

func (s *Service) CollectGoroutines(
	ctx context.Context,
) (*Profile, error) {

	data, err := s.target.GoroutineProfile(ctx)
	if err != nil {
		return nil, err
	}

	return &Profile{
		Type:      TypeGoroutine,
		Timestamp: time.Now(),
		Data:      data,
	}, nil
}

func (s *Service) CollectCPU(
	ctx context.Context,
	seconds int,
) (*Profile, error) {

	data, err := s.target.CPUProfile(
		ctx,
		seconds,
	)

	if err != nil {
		return nil, err
	}

	return &Profile{
		Type:      TypeCPU,
		Timestamp: time.Now(),
		Data:      data,
	}, nil
}

func (s *Service) HeapSummary(
	ctx context.Context,
) (*parser.HeapSummary, error) {

	heapProfile, err := s.target.HeapProfile(ctx)
	if err != nil {
		return nil, err
	}

	pprofProfile, err := parser.Parse(heapProfile)
	if err != nil {
		return nil, err
	}

	summary, err := parser.ParseHeap(pprofProfile)
	if err != nil {
		return nil, err
	}

	summary.TargetName = s.target.Name()
	summary.ProfileTime = time.Now()

	return summary, nil
}
