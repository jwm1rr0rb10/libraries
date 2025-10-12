package order_get

//import (
//	"context"
//	"time"
//
//	"github.com/adshao/go-binance/v2"
//	"github.com/shopspring/decimal"
//
//	"trade/app/pkg/errors"
//	"trade/app/pkg/logging"
//)
//
//// Run подключает WebSocket для получения обновлений ордеров.
//func (c *OrderWebSocketClient) Run(
//	ctx context.Context,
//	dataChan chan OrderUpdate,
//	listenKey string, // Listen Key для подключения к событиям аккаунта
//) error {
//	logging.L(ctx).Info("connecting to binance websocket for order updates")
//
//	c.setRunning(true)
//	defer c.setRunning(false)
//
//	var reconnectCount uint8 = 0
//
//	for {
//		// Обработчик обновлений ордера
//		processHandler := func(event *binance.WsUserDataEvent) {
//			if event.OrderUpdate != nil {
//				order := event.OrderUpdate
//
//				orderUpdate := OrderUpdate{
//					Symbol:           order.Symbol,
//					OrderID:          order.OrderID,
//					Price:            decimal.NewFromFloat(order.Price),
//					Quantity:         decimal.NewFromFloat(order.Quantity),
//					ExecutedQuantity: decimal.NewFromFloat(order.ExecutedQuantity),
//					Status:           order.Status,
//					OrderType:        order.Type,
//					Side:             order.Side,
//					TransactionTime:  order.TransactionTime,
//				}
//
//				// Отправляем обновление в dataChan
//				select {
//				case <-ctx.Done():
//					return
//				case <-c.stop:
//					return
//				case dataChan <- orderUpdate:
//				}
//			}
//		}
//
//		// Обработчик ошибок WebSocket
//		errHandler := func(err error) {
//			logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("error from binance websocket (order update)")
//			c.errSignal <- err
//		}
//
//		// Подключение к WebSocket для user data stream
//		doneSocket, stopSocket, err := binance.WsUserDataServeWithListenKey(listenKey, processHandler, errHandler)
//		if err != nil {
//			logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("error connect to binance websocket (order updates)")
//			return err
//		}
//
//		logging.L(ctx).Info("connected to binance websocket for order updates")
//
//		select {
//		case <-ctx.Done():
//			close(stopSocket)
//			<-doneSocket
//			return ctx.Err()
//		case err = <-c.errSignal:
//			close(stopSocket)
//			<-doneSocket
//
//			reconnectCount++
//			if reconnectCount >= c.reconnectTimes {
//				return errors.New("too many reconnections, exiting")
//			}
//
//			logging.L(ctx).Info("reconnecting to binance websocket for order updates...")
//			time.Sleep(c.reconnectDelay)
//		case <-c.stop:
//			close(stopSocket)
//			<-doneSocket
//			return nil
//		}
//	}
//}
//
//// Stop останавливает WebSocket-клиента.
//func (c *OrderWebSocketClient) Stop() error {
//	if c.isRunning() {
//		c.stop <- struct{}{}
//		c.setRunning(false)
//	}
//	return nil
//}
//
//// isRunning проверяет, запущен ли клиент.
//func (c *OrderWebSocketClient) isRunning() bool {
//	c.running.mu.RLock()
//	defer c.running.mu.RUnlock()
//
//	return c.running.value
//}
//
//// setRunning устанавливает статус работы клиента.
//func (c *OrderWebSocketClient) setRunning(val bool) {
//	c.running.mu.Lock()
//	c.running.value = val
//	c.running.mu.Unlock()
//}
