package dragonfly

import (
	"github.com/redis/go-redis/v9"
)

// Common DragonflyDB / Redis error and command result types.
// Aliases decouple our public API from the underlying go-redis/v9 implementation.
// This makes it easier to swap the underlying engine in the future without breaking callers.
// Since DragonflyDB is fully Redis-protocol compatible, these aliases work perfectly.

const (
	Nil = redis.Nil // Special error returned when key does not exist
)

// Command result wrappers (type aliases) for full backward compatibility
// while providing a clean abstraction layer.
type (
	// StringCmd represents string value command result
	StringCmd = redis.StringCmd

	// StatusCmd represents status response command (e.g. "OK")
	StatusCmd = redis.StatusCmd

	// IntCmd represents integer result command
	IntCmd = redis.IntCmd

	// BoolCmd represents boolean result command
	BoolCmd = redis.BoolCmd

	// FloatCmd represents floating-point number result
	FloatCmd = redis.FloatCmd

	// StringSliceCmd represents string slice result
	StringSliceCmd = redis.StringSliceCmd

	// ZSliceCmd represents sorted set entry slice result
	ZSliceCmd = redis.ZSliceCmd

	// ScanCmd represents SCAN command result
	ScanCmd = redis.ScanCmd
)
