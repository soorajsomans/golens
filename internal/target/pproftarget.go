package target

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

type PprofTarget struct {
	name    string
	baseURL string
	client  *http.Client
}

func NewPprofTarget(name string, url string) *PprofTarget {
	return &PprofTarget{
		name:    name,
		baseURL: url,
		client:  &http.Client{},
	}
}

func (p *PprofTarget) Name() string {
	return p.name
}

func (p *PprofTarget) fetch(
	ctx context.Context,
	path string,
) ([]byte, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		p.baseURL+path,
		nil,
	)

	if err != nil {
		return nil, err
	}

	resp, err := p.client.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (p *PprofTarget) HeapProfile(ctx context.Context) ([]byte, error) {
	return p.fetch(ctx, "/debug/pprof/heap")
}
func (p *PprofTarget) GoroutineProfile(
	ctx context.Context,
) ([]byte, error) {

	return p.fetch(
		ctx,
		"/debug/pprof/goroutine?debug=2",
	)
}

func (p *PprofTarget) CPUProfile(
	ctx context.Context,
	seconds int,
) ([]byte, error) {

	return p.fetch(
		ctx,
		fmt.Sprintf(
			"/debug/pprof/profile?seconds=%d",
			seconds,
		),
	)
}

func (p *PprofTarget) Runtime(
	ctx context.Context,
) ([]byte, error) {

	return p.fetch(
		ctx,
		"/debug/pprof/goroutine?debug=1",
	)
}

var _ Target = (*PprofTarget)(nil)
