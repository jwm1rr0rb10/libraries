package binance

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/adshao/go-binance/v2"
	"github.com/shopspring/decimal"

	"trade/app/pkg/core/safe"
	"trade/app/pkg/errors"
	"trade/app/pkg/logging"
	"trade/app/pkg/price"
)

type Client struct {
	dataChannel    price.DataChannel
	errSignal      chan error
	reconnectTimes uint8
	reconnectDelay time.Duration
	stop           chan struct{}
	httpClient     *http.Client
	urlAPI         string
	urlFastAPI     string
	running        struct {
		mu    sync.RWMutex
		value bool
	}

	pairs price.WorkingPairs
}

func NewClient(
	reconnectTimes uint8,
	reconnectDelay time.Duration,
	httpClient *http.Client,
	urlHttpAPI, urlFastAPI string,
) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Client{
		errSignal:      make(chan error),
		reconnectTimes: reconnectTimes,
		reconnectDelay: reconnectDelay,
		stop:           make(chan struct{}, 1), // Буферизированный канал
		httpClient:     httpClient,
		urlAPI:         urlHttpAPI,
		urlFastAPI:     urlFastAPI,
	}
}

func (c *Client) Run(
	ctx context.Context,
	data chan price.Price,
	pairs ...string,
) error {
	logging.L(ctx).Info("run binance client", logging.AnyAttr("pairs", pairs))

	c.setRunning(true) // Устанавливаем флаг running
	defer c.setRunning(false)

	if data == nil { // Проверка на nil, как в fastforex
		return errors.New("data channel is nil")
	}

	c.dataChannel = price.NewDataChannel(data)

	c.pairs = price.NewWorkingPairs(pairs)

	var reconnectTimes uint8 = 0

	for {
		logging.L(ctx).Info("connecting to binance websocket...")

		err := c.startChan(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return err
			}

			logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("reconnect binance websocket")
		} else {
			return nil
		}

		reconnectTimes++
		if reconnectTimes >= c.reconnectTimes {
			return price.ErrReconnectTooManyTimes
		}

		logging.L(ctx).Info("reconnect binance websocket. waiting..")
		time.Sleep(c.reconnectDelay)
	}
}

func (c *Client) GetPrice(ctx context.Context, pair string) (decimal.Decimal, error) {
	endpoint := c.urlFastAPI + strings.ToUpper(pair)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return decimal.Decimal{}, errors.Wrap(err, "http.NewRequestWithContext")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return decimal.Decimal{}, errors.Wrap(err, "client.Do")
	}

	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			logging.WithAttrs(
				ctx,
				logging.ErrAttr(closeErr),
			).Error("resp.Body.Close")
		}
	}()

	incrementRequestCounter()

	if resp.StatusCode != http.StatusOK {
		return decimal.Decimal{}, errors.New(resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return decimal.Decimal{}, errors.Wrap(err, "io.ReadAll")
	}

	var ticker tickerResponse
	if errUnmarshal := json.Unmarshal(body, &ticker); err != nil {
		return decimal.Decimal{}, errors.Wrap(errUnmarshal, "json.Unmarshal")
	}

	priceDecimal, err := decimal.NewFromString(ticker.Price)
	if err != nil {
		return decimal.Decimal{}, errors.Wrap(err, "decimal.NewFromString")
	}

	return priceDecimal, nil
}

func (c *Client) AddPair(pair string) {
	c.pairs.Add(pair)
}

func (c *Client) RemovePair(pair string) {
	c.pairs.Remove(pair)
}

func (c *Client) Stop() (err error) {
	wrapped := safe.SafeFunc(func() error {
		if !c.isRunning() {
			return nil
		}
		c.stop <- struct{}{}
		c.setRunning(false)
		return nil
	}, nil) // nil = DefaultRecover
	return wrapped()
}

func (c *Client) Close() error {
	err := c.Stop()
	close(c.stop) // Закрываем канал
	return err
}

func (c *Client) startChan(ctx context.Context) error {
	if !c.dataChannel.IsSet() {
		return errors.New("data channel is not set")
	}

	processHandler := func(event binance.WsAllMiniMarketsStatEvent) {
		for _, e := range event {
			p, err := c.newBinancePrice(e.Symbol, e.LastPrice, e.Time)
			if err != nil {
				logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("error processing price")
				continue
			}

			select {
			case <-ctx.Done():
				return
			case <-c.stop:
				return
			case c.dataChannel.Data() <- p:
			}
		}
	}

	errHandler := func(err error) {
		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("error from binance websocket")
		c.errSignal <- err
	}

	doneSocket, stopSocket, err := binance.WsAllMiniMarketsStatServe(processHandler, errHandler)
	if err != nil {
		logging.WithAttrs(ctx, logging.ErrAttr(err)).Error("error connect to binance websocket")
		return err
	}

	logging.L(ctx).Info("connected to binance websocket")

	select {
	case <-ctx.Done():
		close(stopSocket)
		<-doneSocket
		return ctx.Err()
	case err = <-c.errSignal:
		close(stopSocket)
		<-doneSocket
		return err
	case <-c.stop:
		close(stopSocket)
		<-doneSocket
		return nil
	}
}

type tickerResponse struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

func (c *Client) isRunning() bool {
	c.running.mu.RLock()
	defer c.running.mu.RUnlock()
	return c.running.value
}

func (c *Client) setRunning(val bool) {
	c.running.mu.Lock()
	c.running.value = val
	c.running.mu.Unlock()
}

func (c *Client) newBinancePrice(name, priceData string, updateTime int64) (price.Price, error) {
	f, err := strconv.ParseFloat(priceData, 64)
	if err != nil {
		return price.Price{}, err
	}

	t := time.UnixMilli(updateTime)

	return price.NewPrice(strings.ToLower(name), SystemName, f, t), nil
}
