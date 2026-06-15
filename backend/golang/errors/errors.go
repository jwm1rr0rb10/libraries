// Package errors provides utilities for creating, wrapping, combining,
// and inspecting errors.
//
// It is 100% dependency-free and works perfectly with the standard
// library's errors package (Go 1.20+). Multi-errors support errors.Is,
// errors.As, and errors.Unwrap out of the box.
package errors

import (
	"errors"
	"fmt"
	"strings"
)

// multiError is our internal multi-error type. It implements the
// same Unwrap() []error convention that errors.Join uses, so stdlib
// functions work seamlessly.
type multiError []error

func (m multiError) Error() string {
	if len(m) == 0 {
		return ""
	}
	if len(m) == 1 {
		return m[0].Error()
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("%d errors occurred:\n", len(m)))
	for i, err := range m {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString("  - ")
		b.WriteString(err.Error())
	}
	return b.String()
}

func (m multiError) Format(s fmt.State, verb rune) {
	switch verb {
	case 'v':
		if s.Flag('+') {
			if len(m) == 1 {
				fmt.Fprintf(s, "%+v", m[0])
				return
			}

			for i, err := range m {
				if i > 0 {
					fmt.Fprint(s, "\n")
				}
				fmt.Fprint(s, "  - ")
				fmt.Fprintf(s, "%+v", err)
			}
			return
		}
	}

	fmt.Fprint(s, m.Error())
}

func (m multiError) Unwrap() []error { return m }

// New creates a new error with the given message (never returns nil).
func New(msg string) error {
	return errors.New(msg)
}

// Errorf creates a formatted error. Use %w to wrap another error.
func Errorf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}

// Wrap wraps err with additional context.
// If err is nil, returns nil.
func Wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", msg, err)
}

// Wrapf wraps err with a formatted message.
// If err is nil, returns nil.
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf(format+": %w", append(args, err)...)
}

// Append combines multiple errors into a multi-error.
// Nested multi-errors and joined errors are flattened.
// Returns nil if all errors are nil.
func Append(err error, errs ...error) error {
	return joinNonNil(append([]error{err}, errs...)...)
}

// Join combines multiple errors into a multi-error.
// Nested multi-errors and joined errors are flattened.
// Returns nil if all errors are nil.
func Join(errs ...error) error {
	return joinNonNil(errs...)
}

// Flatten returns a single error if err contains only one underlying error.
// Otherwise returns the multi-error unchanged.
func Flatten(err error) error {
	if err == nil {
		return nil
	}

	errs := extractErrors(err)
	switch len(errs) {
	case 0:
		return nil
	case 1:
		return errs[0]
	default:
		return joinNonNil(errs...)
	}
}

// Prefix adds the same prefix to every error inside err
// (works for both single errors and multi-errors).
func Prefix(err error, prefix string) error {
	if err == nil {
		return nil
	}

	errs := extractErrors(err)
	if len(errs) == 0 {
		return nil
	}

	prefixed := make([]error, len(errs))
	for i, e := range errs {
		prefixed[i] = Wrap(e, prefix)
	}

	return joinNonNil(prefixed...)
}

// Errors returns the list of underlying errors.
// Nested multi-errors and joined errors are flattened.
// If err is a single error, returns a single-element slice.
func Errors(err error) []error {
	return extractErrors(err)
}

// Count returns the number of underlying errors contained in err.
func Count(err error) int {
	return len(extractErrors(err))
}

// WithMessage adds msg as a sibling error.
// If err is nil, returns a plain error with msg.
func WithMessage(err error, msg string) error {
	if err == nil {
		return New(msg)
	}
	return Append(err, New(msg))
}

// Unwrap, Is, and As are re-exported for convenience.
func Unwrap(err error) error        { return errors.Unwrap(err) }
func Is(err, target error) bool     { return errors.Is(err, target) }
func As(err error, target any) bool { return errors.As(err, target) }

// extractErrors returns the flattened list of errors contained in err.
func extractErrors(err error) []error {
	if err == nil {
		return nil
	}

	if m, ok := err.(multiError); ok {
		return append([]error(nil), m...)
	}

	if u, ok := err.(interface{ Unwrap() []error }); ok {
		if errs := u.Unwrap(); len(errs) > 0 {
			return append([]error(nil), errs...)
		}
	}

	return []error{err}
}

// joinNonNil is the internal helper that builds our multiError.
func joinNonNil(errs ...error) error {
	var nonNil []error
	for _, err := range errs {
		for _, extracted := range extractErrors(err) {
			if extracted != nil {
				nonNil = append(nonNil, extracted)
			}
		}
	}

	switch len(nonNil) {
	case 0:
		return nil
	case 1:
		return nonNil[0]
	default:
		return multiError(nonNil)
	}
}
