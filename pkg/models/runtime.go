package models

import "time"

type RuntimeSnapshot struct {
	Timestamp   time.Time `json:"timestamp"`
	Goroutines  int       `json:"goroutines"`
	HeapAlloc   uint64    `json:"heap_alloc"`
	HeapSys     uint64    `json:"heap_sys"`
	HeapObjects uint64    `json:"heap_objects"`

	NumGC uint32 `json:"num_gc"`
}
