package order_sent

//import (
//	"context"
//	"net/http"
//	"time"
//
//	"github.com/adshao/go-binance/v2"
//	"github.com/shopspring/decimal"
//	"trade/app/pkg/logging"
//)
//
//type ClientOrderManager struct {
//	client         *binance.Client
//	apiKey         string
//	secretKey      string
//	httpClient     *http.Client
//	reconnectTimes uint8
//	reconnectDelay time.Duration
//}
//
//// NewClientOrderManager creates a new client for sending orders.
//func NewClientOrderManager(
//	apiKey string,
//	secretKey string,
//	httpClient *http.Client,
//	reconnectTimes uint8,
//	reconnectDelay time.Duration,
//) *ClientOrderManager {
//	if httpClient == nil {
//		httpClient = http.DefaultClient
//	}
//
//	// Initialize Binance client
//	client := binance.NewClient(apiKey, secretKey)
//	client.HTTPClient = httpClient
//
//	return &ClientOrderManager{
//		client:         client,
//		apiKey:         apiKey,
//		secretKey:      secretKey,
//		httpClient:     httpClient,
//		reconnectTimes: reconnectTimes,
//		reconnectDelay: reconnectDelay,
//	}
//}
//
//// PlaceMarketOrder отправляет рыночный ордер на покупку или продажу.
//func (c *ClientOrderManager) PlaceMarketOrder(ctx context.Context, symbol string, side binance.SideType, quantity decimal.Decimal) (*binance.CreateOrderResponse, error) {
//	logging.L(ctx).Info("Отправка рыночного ордера", logging.AnyAttr("symbol", symbol), logging.AnyAttr("side", side))
//
//	// Создаем рыночный ордер
//	order, err := c.client.NewCreateOrderService().
//		Symbol(symbol).
//		Side(side).
//		Type(binance.OrderTypeMarket).
//		Quantity(quantity.String()).
//		Do(ctx)
//
//	if err != nil {
//		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("Ошибка при отправке рыночного ордера")
//		return nil, err
//	}
//
//	logging.L(ctx).Info("Рыночный ордер успешно отправлен", logging.AnyAttr("orderID", order.OrderID))
//	return order, nil
//}
//
//// PlaceLimitOrder отправляет лимитный ордер на покупку или продажу.
//func (c *ClientOrderManager) PlaceLimitOrder(ctx context.Context, symbol string, side binance.SideType, quantity, price decimal.Decimal) (*binance.CreateOrderResponse, error) {
//	logging.L(ctx).Info("Отправка лимитного ордера", logging.AnyAttr("symbol", symbol), logging.AnyAttr("side", side))
//
//	// Создаем лимитный ордер
//	order, err := c.client.NewCreateOrderService().
//		Symbol(symbol).
//		Side(side).
//		Type(binance.OrderTypeLimit).
//		Quantity(quantity.String()).
//		Price(price.String()).
//		TimeInForce(binance.TimeInForceGTC). // GTC (Good Till Cancelled) - ордер будет висеть до отмены
//		Do(ctx)
//
//	if err != nil {
//		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("Ошибка при отправке лимитного ордера")
//		return nil, err
//	}
//
//	logging.L(ctx).Info("Лимитный ордер успешно отправлен", logging.AnyAttr("orderID", order.OrderID))
//	return order, nil
//}
//
//// PlaceTakeProfitOrder отправляет ордер Take Profit.
//func (c *ClientOrderManager) PlaceTakeProfitOrder(ctx context.Context, symbol string, side binance.SideType, quantity, stopPrice, limitPrice decimal.Decimal) (*binance.CreateOrderResponse, error) {
//	logging.L(ctx).Info("Отправка ордера Take Profit", logging.AnyAttr("symbol", symbol), logging.AnyAttr("side", side))
//
//	// Создаем ордер Take Profit
//	order, err := c.client.NewCreateOrderService().
//		Symbol(symbol).
//		Side(side).
//		Type(binance.OrderTypeTakeProfitLimit).
//		Quantity(quantity.String()).
//		Price(limitPrice.String()).
//		StopPrice(stopPrice.String()). // Цена срабатывания Take Profit
//		TimeInForce(binance.TimeInForceGTC).
//		Do(ctx)
//
//	if err != nil {
//		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("Ошибка при отправке ордера Take Profit")
//		return nil, err
//	}
//
//	logging.L(ctx).Info("Ордера Take Profit успешно отправлен", logging.AnyAttr("orderID", order.OrderID))
//	return order, nil
//}
//
//// PlaceStopLossOrder отправляет ордер Stop Loss.
//func (c *ClientOrderManager) PlaceStopLossOrder(ctx context.Context, symbol string, side binance.SideType, quantity, stopPrice, limitPrice decimal.Decimal) (*binance.CreateOrderResponse, error) {
//	logging.L(ctx).Info("Отправка ордера Stop Loss", logging.AnyAttr("symbol", symbol), logging.AnyAttr("side", side))
//
//	// Создаем ордер Stop Loss
//	order, err := c.client.NewCreateOrderService().
//		Symbol(symbol).
//		Side(side).
//		Type(binance.OrderTypeStopLossLimit).
//		Quantity(quantity.String()).
//		Price(limitPrice.String()).    // Лимитная цена ордера после срабатывания стопа
//		StopPrice(stopPrice.String()). // Цена срабатывания Stop Loss
//		TimeInForce(binance.TimeInForceGTC).
//		Do(ctx)
//
//	if err != nil {
//		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("Ошибка при отправке ордера Stop Loss")
//		return nil, err
//	}
//
//	logging.L(ctx).Info("Ордера Stop Loss успешно отправлен", logging.AnyAttr("orderID", order.OrderID))
//	return order, nil
//}
//
//// CancelOrder отменяет ордер по его идентификатору.
//func (c *ClientOrderManager) CancelOrder(ctx context.Context, symbol string, orderID int64) error {
//	logging.L(ctx).Info("Отправка запроса на отмену ордера", logging.AnyAttr("orderID", orderID))
//
//	err := c.client.NewCancelOrderService().
//		Symbol(symbol).
//		OrderID(orderID).
//		Do(ctx)
//
//	if err != nil {
//		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("Ошибка при отмене ордера")
//		return err
//	}
//
//	logging.L(ctx).Info("Ордера успешно отменен", logging.AnyAttr("orderID", orderID))
//	return nil
//}
