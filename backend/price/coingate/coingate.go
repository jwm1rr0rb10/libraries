package coingate

import (
	"context"
	"io"
	"net/http"
	"strconv"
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

// NewClient creates a new Client instance.
//
// If httpClient is nil, the default http.Client is used.
func NewClient(httpClient *http.Client, requestInterval time.Duration, urlApi string) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return &Client{
		httpClient:      httpClient,
		requestInterval: requestInterval,
		stop:            make(chan struct{}, 1), // Buffered channel to allow sending stop signal even if no goroutine is listening.
		urlAPI:          urlApi,
	}
}

// Run executes the Coingate client to fetch and process price data for specified pairs at set intervals.
func (c *Client) Run(ctx context.Context, data chan price.Price, pairs ...string) error {
	// Log the initiation of the Coingate client with pairs and request interval.
	logging.L(ctx).Info(
		"run coingate client",
		logging.AnyAttr("pairs", pairs),
		logging.DurationAttr("interval", c.requestInterval),
	)

	c.setRunning(true) // Set the client as running.

	// Check if the data channel is nil and return an error if so.
	if data == nil {
		return errors.New("data channel is nil")
	}

	// Initialize the data channel and working pairs.
	c.dataChannel = price.NewDataChannel(data)
	c.pairs = price.NewWorkingPairs(pairs)

	// Create a ticker to trigger events at each request interval.
	ticker := time.NewTicker(c.requestInterval)
	defer ticker.Stop() // Ensure the ticker is stopped to release resources.

	for {
		select {
		case <-ctx.Done():
			// Return error if the context is done (e.g., cancelled or timeout).
			return ctx.Err()
		case <-c.stop:
			// Exit gracefully if a stop signal is received.
			return nil
		case <-ticker.C:
			// Process pairs at each tick.
			err := c.processPairs(ctx)
			if err != nil {
				// Wrap and return the error if processing pairs fails.
				return errors.Wrap(err, "coingate: error process pairs")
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

// GetPrice returns the current price of a given pair from the Coingate API.
//
// If the pair is invalid, an error is returned.
func (c *Client) GetPrice(ctx context.Context, pair string) (decimal.Decimal, error) {
	// Split the pair into two currencies.
	split := strings.Split(pair, "/")
	if len(split) != price.PairLen {
		// Return an error if the pair is invalid.
		return decimal.Decimal{}, errors.New("invalid pair")
	}

	// Get the price from the Coingate API.
	resp, err := c.getPrice(ctx, split[0], split[1])
	if err != nil {
		// Wrap any error from getting the price and return it.
		return decimal.Decimal{}, errors.Wrap(err, "c.getPrice")
	}

	// Return the price as a decimal.
	return decimal.NewFromFloat(resp), nil
}

// AddPair adds a new pair to the set of pairs being tracked by the client.
//
// No error is returned if the pair already exists in the set.
func (c *Client) AddPair(pair string) {
	c.pairs.Add(pair)
}

// RemovePair removes a pair from the set of pairs being tracked by the client.
//
// No error is returned if the pair does not exist in the set.
func (c *Client) RemovePair(pair string) {
	c.pairs.Remove(pair)
}

// Stop halts the Coingate client's operation gracefully.
//
// The method ensures that the client is running before attempting to stop.
// It sends a stop signal to the stop channel and marks the client as not running.
func (c *Client) Stop() (err error) {
	// Wrap the stopping logic with a panic-safe function.
	wrapped := safe.SafeFunc(func() error {
		// Check if the client is currently running.
		if !c.isRunning() {
			// If not running, there's nothing to stop, return nil.
			return nil
		}
		// Send a signal to the stop channel to initiate stopping.
		c.stop <- struct{}{}
		// Set the running state to false.
		c.setRunning(false)
		return nil
	}, nil) // nil = DefaultRecover for handling panics.

	// Execute the wrapped function and return any error encountered.
	return wrapped()
}

// Close stops the Coingate client and closes the stop channel.
//
// The method ensures that the client is stopped and the stop channel is closed.
// It returns any error encountered during stopping.
func (c *Client) Close() error {
	// Stop the client and return any error encountered.
	err := c.Stop()
	if err != nil {
		return err
	}

	// Close the stop channel to prevent any further stop signals.
	close(c.stop)

	return nil
}

// processPairs processes each currency pair, retrieves their prices, and sends the price data through the data channel.
//
// This function checks if the data channel is set. For each pair, it calls GetPrice to fetch the current price.
// If successful, it creates a new Price object with the fetched data and the current timestamp, then sends it through the data channel.
func (c *Client) processPairs(ctx context.Context) error {
	// Ensure the data channel is set before proceeding.
	if !c.dataChannel.IsSet() {
		return errors.New("data channel is not set")
	}

	// Iterate over each pair to process them.
	for _, pair := range c.pairs.Pairs() {
		// Fetch the price from the API.
		apiResponse, err := c.GetPrice(ctx, pair)
		if err != nil {
			// Return the error if fetching the price fails.
			return err
		}

		// Capture the current time for the price data.
		t := time.Now()

		// Handle different channels and conditions.
		select {
		case <-ctx.Done():
			// Return context error if the context is cancelled or timed out.
			return ctx.Err()
		case <-c.stop:
			// Exit gracefully if a stop signal is received.
			return nil
		case c.dataChannel.Data() <- price.NewPrice(pair, SystemName, apiResponse.InexactFloat64(), t):
			// Send the price data through the data channel.
		}
	}

	// Return nil if all pairs are processed successfully.
	return nil
}

// getPrice retrieves the exchange rate for the given source and target currencies.
// The function constructs an HTTP GET request to the Coingate API and parses the response to obtain the rate.
func (c *Client) getPrice(ctx context.Context, srcCur, trgCur string) (float64, error) {
	// Create a new HTTP request with the provided context and API endpoint.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.urlAPI+"/rates/merchant/"+srcCur+"/"+trgCur,
		http.NoBody,
	)
	if err != nil {
		return 0, errors.Wrap(err, "http.NewRequestWithContext")
	}

	// Execute the HTTP request using the client's HTTP client.
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, errors.Wrap(err, "httpClient.Do")
	}

	// Ensure the response body is closed after processing.
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			logging.WithAttrs(ctx, logging.ErrAttr(closeErr)).Error("resp.Body.Close")
		}
	}()

	// Increment the request counter metric.
	incrementRequestCounter()

	// Read the response body.
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, errors.Wrap(err, "io.ReadAll")
	}

	// Check for a successful HTTP status code.
	if resp.StatusCode != http.StatusOK {
		// Log an error with details if the response is not valid.
		logging.L(ctx).Error(
			"invalid response",
			logging.StringAttr("source_currency", srcCur),
			logging.StringAttr("target_currency", trgCur),
			logging.AnyAttr("statusCode", resp.StatusCode),
			logging.AnyAttr("content-type", resp.Header.Get("Content-Type")),
		)
		logging.L(ctx).Debug(string(body))
		return 0, errors.New("invalid response")
	}

	// Parse the response body into a float64 exchange rate.
	rate, err := strconv.ParseFloat(string(body), 64)
	if err != nil {
		return 0, errors.Wrap(err, "strconv.ParseFloat")
	}

	// Return the parsed exchange rate.
	return rate, nil
}

// isRunning returns true if the client is running.
func (c *Client) isRunning() bool {
	c.running.mu.RLock()
	defer c.running.mu.RUnlock()
	return c.running.value
}

// setRunning sets the running status of the client.
//
// The method is used in the public Stop method and in the private Run method.
//

// setRunning sets the running status of the client.
//
// The method is used in the public Stop method and in the private Run method.
// It is thread-safe and can be called from any goroutine.
func (c *Client) setRunning(val bool) {
	// Lock the running mutex to protect the running flag.
	c.running.mu.Lock()
	defer c.running.mu.Unlock()
	// Set the running flag to the provided value.
	c.running.value = val
}
