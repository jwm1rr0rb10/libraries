package pprof

import "errors"

var (
	ErrInvalidPort = errors.New("pprof: port must be positive")
)
