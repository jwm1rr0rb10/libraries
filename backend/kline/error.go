package kline

import "trade/app/pkg/errors"

var (
	ErrInvalidSymbol     = errors.New("invalid symbol format")
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrInvalidResponse   = errors.New("invalid response from exchange")
	ErrConnectionFailed  = errors.New("connection to exchange failed")
)
