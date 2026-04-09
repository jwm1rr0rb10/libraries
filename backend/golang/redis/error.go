// error.go
package redis

import "fmt"

// Command-specific error wrappers.
// All errors use %w for proper wrapping and chaining (Go 1.13+ best practice).
// Messages are prefixed with "redis:" for easy grepping in logs.

func ErrZAdd(err error) error {
	return fmt.Errorf("redis: ZADD failed: %w", err)
}

func ErrZRange(err error) error {
	return fmt.Errorf("redis: ZRANGE failed: %w", err)
}

func ErrZRem(err error) error {
	return fmt.Errorf("redis: ZREM failed: %w", err)
}

// List errors
func ErrLPush(err error) error {
	return fmt.Errorf("redis: LPUSH failed: %w", err)
}

func ErrRPush(err error) error {
	return fmt.Errorf("redis: RPUSH failed: %w", err)
}

func ErrLPop(err error) error {
	return fmt.Errorf("redis: LPOP failed: %w", err)
}

// Set errors
func ErrSAdd(err error) error {
	return fmt.Errorf("redis: SADD failed: %w", err)
}

// Generic command error
func ErrCmd(err error, cmd string) error {
	return fmt.Errorf("redis: command %q failed: %w", cmd, err)
}
