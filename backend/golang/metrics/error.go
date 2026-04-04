package metrics

import "github.com/ogamor69wm1rr0rb/libraries/backend/golang/errors"

var (
	ErrEmptyHost = errors.New("host cannot be empty")
	ErrZeroPort  = errors.New("port cannot be zero")
)
