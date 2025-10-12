package order

import (
	"sync"
	"time"

	"github.com/shopspring/decimal"
)

type OrderWebSocketClient struct {
	errSignal      chan error
	stop           chan struct{}
	reconnectTimes uint8
	reconnectDelay time.Duration
	running        struct {
		mu    sync.RWMutex
		value bool
	}
}

// OrderUpdate описывает структуру обновлений ордера из WebSocket Binance.
type OrderUpdate struct {
	Symbol           string          `json:"symbol"`
	OrderID          int64           `json:"orderId"`
	Price            decimal.Decimal `json:"price"`
	Quantity         decimal.Decimal `json:"origQty"`
	ExecutedQuantity decimal.Decimal `json:"executedQty"`
	Status           string          `json:"status"`
	OrderType        string          `json:"type"`
	Side             string          `json:"side"`
	TransactionTime  int64           `json:"transactTime"`
}

// NewOrderWebSocketClient создает нового клиента для работы с WebSocket.
func NewOrderWebSocketClient(reconnectTimes uint8, reconnectDelay time.Duration) *OrderWebSocketClient {
	return &OrderWebSocketClient{
		errSignal:      make(chan error),
		stop:           make(chan struct{}),
		reconnectTimes: reconnectTimes,
		reconnectDelay: reconnectDelay,
	}
}
