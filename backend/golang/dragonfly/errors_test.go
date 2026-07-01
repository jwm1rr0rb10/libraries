package dragonfly

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorWrappersNilSafe(t *testing.T) {
	wrappers := []func(error) error{
		ErrZAdd,
		ErrZRange,
		ErrZRem,
		ErrLPush,
		ErrRPush,
		ErrLPop,
		ErrSAdd,
		func(err error) error { return ErrCmd(err, "GET") },
	}

	for i, wrap := range wrappers {
		if wrap(nil) != nil {
			t.Fatalf("wrapper %d should return nil for nil input", i)
		}
	}
}

func TestErrorWrappersWrap(t *testing.T) {
	root := errors.New("connection reset")
	err := ErrCmd(root, "GET")

	if !errors.Is(err, root) {
		t.Fatalf("expected wrapped root error, got %v", err)
	}
	if got := err.Error(); got != `dragonfly: command "GET" failed: connection reset` {
		t.Fatalf("unexpected message: %s", got)
	}
}

func TestErrZAddMessage(t *testing.T) {
	root := fmt.Errorf("timeout")
	err := ErrZAdd(root)
	if got := err.Error(); got != "dragonfly: ZADD failed: timeout" {
		t.Fatalf("unexpected message: %s", got)
	}
}
