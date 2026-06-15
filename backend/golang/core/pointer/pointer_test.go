package pointer_test

import (
	"testing"

	"github.com/jwm1rr0rb10/libraries/backend/golang/core/pointer"
)

func TestFromPointerOr(t *testing.T) {
	value := 42
	if got := pointer.FromPointerOr(&value, 0); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
	if got := pointer.FromPointerOr[int](nil, 7); got != 7 {
		t.Fatalf("expected fallback 7, got %d", got)
	}
}

func TestCopyComparable(t *testing.T) {
	original := "hello"
	copied, err := pointer.Copy(&original)
	if err != nil {
		t.Fatalf("copy failed: %v", err)
	}
	if copied == nil || *copied != original {
		t.Fatalf("unexpected copied value: %v", copied)
	}

	original = "changed"
	if *copied != "hello" {
		t.Fatal("copy should be independent from original")
	}
}
