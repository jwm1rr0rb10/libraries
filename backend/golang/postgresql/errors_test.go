package psql

import (
	"errors"
	"testing"
)

func TestErrorWrappersNilSafe(t *testing.T) {
	wrappers := []func(error) error{
		ErrCommit,
		ErrRollback,
		ErrCreateTx,
		ErrCreateQuery,
		ErrScan,
		ErrDoQuery,
		ErrTimeout,
		ErrOverload,
	}

	for i, wrap := range wrappers {
		if wrap(nil) != nil {
			t.Fatalf("wrapper %d should return nil for nil input", i)
		}
	}
}

func TestErrorWrappersWrap(t *testing.T) {
	root := errors.New("connection reset")
	err := ErrDoQuery(root)
	if !errors.Is(err, root) {
		t.Fatalf("expected wrapped root error")
	}
	if got := err.Error(); got != "execute query: connection reset" {
		t.Fatalf("unexpected message: %s", got)
	}
}
