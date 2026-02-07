package price

import (
	"context"

	"github.com/shopspring/decimal"
)

type Client interface {
	Run(ctx context.Context, currencies ...string) error
	GetPrice(ctx context.Context, pair string) (decimal.Decimal, error)
	Stop() error
	Close() error
}
