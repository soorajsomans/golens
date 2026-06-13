package parser

import (
	"bytes"

	pprofprofile "github.com/google/pprof/profile"
)

func Parse(data []byte) (*pprofprofile.Profile, error) {
	return pprofprofile.Parse(
		bytes.NewReader(data),
	)
}
