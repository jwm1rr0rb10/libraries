package dragonfly

import "github.com/redis/go-redis/v9"

// Nil is returned when a key or member does not exist.
const Nil = redis.Nil

// Public command and data types.
// Callers should import only dragonfly — not go-redis directly.
type (
	StringCmd              = redis.StringCmd
	StatusCmd              = redis.StatusCmd
	IntCmd                 = redis.IntCmd
	BoolCmd                = redis.BoolCmd
	FloatCmd               = redis.FloatCmd
	StringSliceCmd         = redis.StringSliceCmd
	ZSliceCmd              = redis.ZSliceCmd
	ScanCmd                = redis.ScanCmd
	Cmder                  = redis.Cmder
	Pipeliner              = redis.Pipeliner
	Z                      = redis.Z
	ZStore                 = redis.ZStore
	GeoLocation            = redis.GeoLocation
	GeoRadiusQuery         = redis.GeoRadiusQuery
	GeoSearchQuery         = redis.GeoSearchQuery
	GeoSearchLocationQuery = redis.GeoSearchLocationQuery
	XAddArgs               = redis.XAddArgs
	XReadArgs              = redis.XReadArgs
	XReadGroupArgs         = redis.XReadGroupArgs
	XPendingExtArgs        = redis.XPendingExtArgs
	XClaimArgs             = redis.XClaimArgs
	XAutoClaimArgs         = redis.XAutoClaimArgs
	XInfoConsumer          = redis.XInfoConsumer
	XInfoGroup             = redis.XInfoGroup
	XInfoStream            = redis.XInfoStream
	XInfoStreamFull        = redis.XInfoStreamFull
)
