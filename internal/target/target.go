package target

import "context"

type Target interface {
	Name() string
	Runtime(ctx context.Context) ([]byte, error)
	HeapProfile(ctx context.Context) ([]byte, error)
	GoroutineProfile(ctx context.Context) ([]byte, error)

	CPUProfile(
		ctx context.Context,
		seconds int,
	) ([]byte, error)
}
