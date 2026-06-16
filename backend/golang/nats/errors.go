package nats

import "github.com/jwm1rr0rb10/libraries/backend/golang/errors"

var (
	ErrNilConfig       = errors.New("nats config is nil")
	ErrEmptyServers    = errors.New("at least one NATS server must be specified")
	ErrEmptyStreamName = errors.New("stream name cannot be empty")
	ErrEmptySubjects   = errors.New("at least one subject must be specified")
)
