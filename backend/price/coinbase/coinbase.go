package coinbase

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"

	"trade/app/pkg/core/safe"
	"trade/app/pkg/errors"
	"trade/app/pkg/logging"
	"trade/app/pkg/price"
)

type Client struct {
	httpClient      *http.Client
	requestInterval time.Duration
	dataChannel     price.DataChannel
	stop            chan struct{}
	urlAPI          string
	running         struct {
		mu    sync.RWMutex
		value bool
	}

	pairs price.WorkingPairs
}

func NewClient(httpClient *http.Client, requestInterval time.Duration, urlApi string) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Client{
		httpClient:      httpClient,
		requestInterval: requestInterval,
		stop:            make(chan struct{}, 1),
		urlAPI:          urlApi,
	}
}

func (c *Client) Run(
	ctx context.Context,
	data chan price.Price,
	pairs ...string,
) error {
	logging.L(ctx).Info(
		"run coinbase client",
		logging.AnyAttr("pairs", pairs),
		logging.DurationAttr("interval", c.requestInterval),
	)

	c.setRunning(true)

	if data == nil {
		return errors.New("data channel is nil")
	}

	c.dataChannel = price.NewDataChannel(data)

	c.pairs = price.NewWorkingPairs(pairs)

	ticker := time.NewTicker(c.requestInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stop:
			return nil
		case <-ticker.C:
			err := c.processPairs(ctx)
			if err != nil {
				return errors.Wrap(err, "coinbase: error process pairs")
			}
		}
	}
}

type APIResponse struct {
	Data struct {
		Currency string            `json:"currency"`
		Rates    map[string]string `json:"rates"`
	} `json:"data"`
}

func (c *Client) GetPrice(ctx context.Context, pair string) (decimal.Decimal, error) {
	split := strings.Split(pair, "/")
	if len(split) != price.PairLen {
		return decimal.Decimal{}, errors.New("invalid pair")
	}

	resp, err := c.getPrice(ctx, split[0], split[1])
	if err != nil {
		return decimal.Decimal{}, errors.Wrap(err, "c.getPrice")
	}

	return decimal.NewFromFloat(resp), nil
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
	close(c.stop)
	return err
}

func (c *Client) processPairs(ctx context.Context) error {
	if !c.dataChannel.IsSet() {
		return errors.New("data channel is not set")
	}

	for _, pair := range c.pairs.Pairs() {
		apiResponse, err := c.GetPrice(ctx, pair)
		if err != nil {
			return err
		}

		t := time.Now()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.stop:
			return nil
		case c.dataChannel.Data() <- price.NewPrice(pair, SystemName, apiResponse.InexactFloat64(), t):
		}
	}

	return nil
}

func (c *Client) getPrice(ctx context.Context, srcCur, trgCur string) (float64, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.urlAPI+"/v2/tradecore-rates?currency="+srcCur,
		http.NoBody,
	)
	if err != nil {
		return 0, errors.Wrap(err, "http.NewRequestWithContext")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, errors.Wrap(err, "httpClient.Do")
	}

	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			logging.WithAttrs(ctx, logging.ErrAttr(closeErr)).Error("resp.Body.Close")
		}
	}()

	incrementRequestCounter()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, errors.Wrap(err, "io.ReadAll")
	}

	if resp.StatusCode != http.StatusOK {
		logging.L(ctx).Error(
			"invalid response",
			logging.AnyAttr("statusCode", resp.StatusCode),
			logging.AnyAttr("content-type", resp.Header.Get("Content-Type")),
		)
		return 0, errors.New("invalid response")
	}

	var apiResp APIResponse
	if errUnmarshal := json.Unmarshal(body, &apiResp); errUnmarshal != nil {
		return 0, errors.Wrap(errUnmarshal, "json.Unmarshal")
	}

	var rateVal float64

	for currency, rate := range apiResp.Data.Rates {
		if !strings.EqualFold(currency, trgCur) {
			continue
		}

		fromString, err := decimal.NewFromString(rate)
		if err != nil {
			return 0, errors.Wrap(err, "decimal.NewFromString")
		}

		rateVal = fromString.InexactFloat64()
		break
	}

	return rateVal, nil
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
