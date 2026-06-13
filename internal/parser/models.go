package parser

import "time"

type FunctionAllocation struct {
	Function  string `json:"function"`
	FlatBytes int64  `json:"flat_bytes"`
	CumBytes  int64  `json:"cum_bytes"`
}

type HeapSummary struct {
	TargetName string

	ProfileTime time.Time

	TotalSamples int
	TotalBytes   int64

	TopAllocations []FunctionAllocation
}
