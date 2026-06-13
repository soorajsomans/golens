package parser

import (
	"sort"

	pprofprofile "github.com/google/pprof/profile"
)

func ParseHeap(p *pprofprofile.Profile) (*HeapSummary, error) {
	allocations := map[string]int64{}

	for _, sample := range p.Sample {
		if len(sample.Value) == 0 {
			continue
		}

		bytes := sample.Value[0]

		for _, loc := range sample.Location {
			for _, line := range loc.Line {
				name := line.Function.Name
				allocations[name] += bytes
			}
		}
	}
	var funcs []FunctionAllocation

	for fn, bytes := range allocations {
		funcs = append(funcs,
			FunctionAllocation{
				Function:  fn,
				FlatBytes: bytes,
				CumBytes:  bytes,
			})
	}

	sort.Slice(
		funcs,
		func(i, j int) bool {
			return funcs[i].FlatBytes > funcs[j].FlatBytes
		},
	)

	if len(funcs) > 20 {
		funcs = funcs[:20]
	}

	var totalBytes int64

	for _, sample := range p.Sample {

		if len(sample.Value) == 0 {
			continue
		}

		bytes := sample.Value[0]

		totalBytes += bytes

		for _, loc := range sample.Location {
			for _, line := range loc.Line {

				name := line.Function.Name

				allocations[name] += bytes
			}
		}
	}
	return &HeapSummary{
		TotalSamples:   len(p.Sample),
		TotalBytes:     totalBytes,
		TopAllocations: funcs,
	}, nil

}
