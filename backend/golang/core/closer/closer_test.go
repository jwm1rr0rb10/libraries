package closer_test

import (
	"errors"
	"testing"

	"github.com/jwm1rr0rb10/libraries/backend/golang/core/closer"
)

type closeRecorder struct {
	closed []int
	id     int
	err    error
}

func (c *closeRecorder) Close() error {
	c.closed = append(c.closed, c.id)
	return c.err
}

func TestLIFOCloserCloseOrder(t *testing.T) {
	first := &closeRecorder{id: 1}
	second := &closeRecorder{id: 2}

	lc := closer.NewLIFOCloser()
	lc.Add(first, second)

	if err := lc.Close(); err != nil {
		t.Fatalf("close failed: %v", err)
	}

	if len(first.closed) != 1 || len(second.closed) != 1 {
		t.Fatal("expected both closers to be called")
	}
	if second.closed[0] != 2 || first.closed[0] != 1 {
		t.Fatalf("expected LIFO order, got first=%v second=%v", first.closed, second.closed)
	}
}

func TestLIFOCloserJoinsErrors(t *testing.T) {
	lc := closer.NewLIFOCloser()
	lc.Add(
		&closeRecorder{id: 1, err: errors.New("first")},
		&closeRecorder{id: 2, err: errors.New("second")},
	)

	if err := lc.Close(); err == nil {
		t.Fatal("expected joined close errors")
	}
}
