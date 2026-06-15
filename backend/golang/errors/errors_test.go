package errors_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	pkgerrors "github.com/jwm1rr0rb10/libraries/backend/golang/errors"
)

func ExampleWrapf() {
	err := pkgerrors.New("connection refused")
	err = pkgerrors.Wrapf(err, "failed to dial %s:%d", "db.example.com", 5432)
	fmt.Println(err)
	// Output: failed to dial db.example.com:5432: connection refused
}

func ExamplePrefix() {
	err1 := pkgerrors.New("permission denied")
	err2 := pkgerrors.New("disk full")
	err := pkgerrors.Append(err1, err2)
	err = pkgerrors.Prefix(err, "backup failed")
	fmt.Println(err)
	// Output:
	// 2 errors occurred:
	//   - backup failed: permission denied
	//   - backup failed: disk full
}

func ExampleErrors() {
	err := pkgerrors.Append(
		pkgerrors.New("validation failed"),
		pkgerrors.New("user already exists"),
	)
	for _, e := range pkgerrors.Errors(err) {
		fmt.Println(e)
	}
	// Output:
	// validation failed
	// user already exists
}

func TestAppendNilHandling(t *testing.T) {
	if got := pkgerrors.Append(nil, nil, nil); got != nil {
		t.Fatal("expected nil")
	}
}

func TestJoinNilHandling(t *testing.T) {
	if got := pkgerrors.Join(nil, nil); got != nil {
		t.Fatal("expected nil")
	}
}

func TestFlattenSingleError(t *testing.T) {
	err := pkgerrors.New("boom")
	if got := pkgerrors.Flatten(pkgerrors.Append(err)); got.Error() != "boom" {
		t.Fatalf("Flatten should return the single error, got %q", got.Error())
	}
}

func TestFlattenJoinedErrors(t *testing.T) {
	err := pkgerrors.Join(pkgerrors.New("one"))
	if got := pkgerrors.Flatten(err); got.Error() != "one" {
		t.Fatalf("expected flattened single error, got %q", got.Error())
	}
}

func TestAppendFlattensNestedMultiErrors(t *testing.T) {
	err1 := pkgerrors.New("first")
	err2 := pkgerrors.New("second")
	err3 := pkgerrors.New("third")

	combined := pkgerrors.Append(err1, pkgerrors.Append(err2, err3))
	got := pkgerrors.Errors(combined)

	if len(got) != 3 {
		t.Fatalf("expected 3 errors, got %d: %v", len(got), got)
	}
}

func TestJoinMatchesAppendBehavior(t *testing.T) {
	err1 := pkgerrors.New("alpha")
	err2 := pkgerrors.New("beta")

	appendErr := pkgerrors.Append(err1, err2)
	joinErr := pkgerrors.Join(err1, err2)

	if appendErr.Error() != joinErr.Error() {
		t.Fatalf("Append and Join should format the same:\nappend=%q\njoin=%q", appendErr, joinErr)
	}

	if len(pkgerrors.Errors(appendErr)) != len(pkgerrors.Errors(joinErr)) {
		t.Fatal("Append and Join should expose the same number of errors")
	}
}

func TestPrefixWorksForJoin(t *testing.T) {
	err := pkgerrors.Join(
		pkgerrors.New("permission denied"),
		pkgerrors.New("disk full"),
	)
	err = pkgerrors.Prefix(err, "backup failed")

	output := err.Error()
	if !strings.Contains(output, "backup failed: permission denied") {
		t.Fatalf("unexpected output: %q", output)
	}
	if !strings.Contains(output, "backup failed: disk full") {
		t.Fatalf("unexpected output: %q", output)
	}
}

func TestWrapAndIs(t *testing.T) {
	root := pkgerrors.New("root cause")
	wrapped := pkgerrors.Wrap(pkgerrors.Wrap(root, "middle"), "outer")

	if !pkgerrors.Is(wrapped, root) {
		t.Fatal("expected wrapped error chain to match root cause")
	}
}

func TestMultiErrorSupportsStdlibIs(t *testing.T) {
	target := pkgerrors.New("target")
	err := pkgerrors.Append(pkgerrors.New("other"), target)

	if !errors.Is(err, target) {
		t.Fatal("expected stdlib errors.Is to work with multi-error")
	}
}

func TestWithMessage(t *testing.T) {
	err := pkgerrors.WithMessage(pkgerrors.New("original"), "extra")
	got := pkgerrors.Errors(err)

	if len(got) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(got))
	}
}

func TestCount(t *testing.T) {
	if pkgerrors.Count(nil) != 0 {
		t.Fatal("expected zero count for nil")
	}

	err := pkgerrors.Append(pkgerrors.New("one"), pkgerrors.Append(pkgerrors.New("two"), pkgerrors.New("three")))
	if pkgerrors.Count(err) != 3 {
		t.Fatalf("expected count 3, got %d", pkgerrors.Count(err))
	}
}

func TestMultiErrorVerboseFormat(t *testing.T) {
	err := pkgerrors.Append(
		pkgerrors.New("first"),
		pkgerrors.New("second"),
	)

	formatted := fmt.Sprintf("%+v", err)
	if !strings.Contains(formatted, "first") || !strings.Contains(formatted, "second") {
		t.Fatalf("expected verbose format to include nested errors, got %q", formatted)
	}
}
