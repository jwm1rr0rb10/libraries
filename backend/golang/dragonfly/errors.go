package dragonfly

import (
	"fmt"

	"github.com/jwm1rr0rb10/libraries/backend/golang/errors"
)

var (
	ErrNilConfig    = errors.New("dragonfly config is nil")
	ErrEmptyAddress = errors.New("dragonfly address is empty")
)

// Command-specific error wrappers.
// All errors use %w for proper wrapping and chaining.
// Messages are prefixed with "dragonfly:" for easy grepping in logs.

func ErrZAdd(err error) error   { return wrap(err, "ZADD failed") }
func ErrZRange(err error) error { return wrap(err, "ZRANGE failed") }
func ErrZRem(err error) error   { return wrap(err, "ZREM failed") }
func ErrLPush(err error) error  { return wrap(err, "LPUSH failed") }
func ErrRPush(err error) error  { return wrap(err, "RPUSH failed") }
func ErrLPop(err error) error   { return wrap(err, "LPOP failed") }
func ErrSAdd(err error) error   { return wrap(err, "SADD failed") }

func ErrCmd(err error, cmd string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("dragonfly: command %q failed: %w", cmd, err)
}

func wrap(err error, msg string) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("dragonfly: %s: %w", msg, err)
}
