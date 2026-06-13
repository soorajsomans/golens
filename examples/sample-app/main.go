package main

import (
	"net/http"
	_ "net/http/pprof"
)

func main() {

	go func() {
		http.ListenAndServe(
			":6060",
			nil,
		)
	}()

	data := make([][]byte, 0)

	for {
		data = append(
			data,
			make([]byte, 1024*100),
		)
	}
}
