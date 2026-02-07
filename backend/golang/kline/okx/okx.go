package okx

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"trade/app/pkg/kline"
)

var (
	ErrReconnectTooManyTimes = fmt.Errorf("reconnect too many times")
	ErrIncompleteBatch       = fmt.Errorf("incomplete batch of candles")
)

type OKXClient struct {
	baseURL     string
	httpClient  *http.Client
	concurrency int
	rateLimit   int
	retryDelay  time.Duration
	maxRetries  int
}

type OKXCandle struct {
	Ts          string `json:"ts"`
	Open        string `json:"o"`
	High        string `json:"h"`
	Low         string `json:"l"`
	Close       string `json:"c"`
	Vol         string `json:"vol"`
	VolCcy      string `json:"volCcy"`
	VolCcyQuote string `json:"volCcyQuote"`
	Confirm     string `json:"confirm"`
}

func NewOKXClient() *OKXClient {
	return &OKXClient{
		baseURL:     "https://www.okx.com",
		httpClient:  &http.Client{Timeout: 10 * time.Second},
		concurrency: 4,
		rateLimit:   18,
		retryDelay:  time.Second * 2,
		maxRetries:  3,
	}
}

func (c *OKXClient) SetConcurrency(n int) {
	c.concurrency = n
}

func (c *OKXClient) SupportedIntervals() []string {
	return []string{
		string(Interval1s), string(Interval1m), string(Interval3m),
		string(Interval5m), string(Interval15m), string(Interval30m),
		string(Interval1h), string(Interval2h), string(Interval4h),
		string(Interval6h), string(Interval12h), string(Interval1D),
		string(Interval2D), string(Interval3D), string(Interval1W),
		string(Interval1M), string(Interval3M),
	}
}

func (c *OKXClient) ParseCandles(req kline.CandleRequest) ([]kline.CandleResponse, error) {
	const batchSize = 100
	var allCandles []kline.CandleResponse
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	ticker := time.NewTicker(time.Second / time.Duration(c.rateLimit))
	defer ticker.Stop()

	duration := req.End.Sub(req.Start)
	candlesPerInterval := c.candlesPerInterval(Interval(req.Interval))
	totalCandles := int(duration / candlesPerInterval)
	totalRequests := int(math.Ceil(float64(totalCandles) / float64(batchSize)))

	sem := make(chan struct{}, c.concurrency)

	for i := 0; i < totalRequests; i++ {
		<-ticker.C
		sem <- struct{}{}
		wg.Add(1)

		startTime := req.Start.Add(candlesPerInterval * time.Duration(i*batchSize))
		endTime := startTime.Add(candlesPerInterval * time.Duration(batchSize))
		if endTime.After(req.End) {
			endTime = req.End
		}

		go func(startTs, endTs time.Time) {
			defer wg.Done()
			defer func() { <-sem }()

			candles, err := c.fetchCandles(req.Instrument, req.Interval, startTs, endTs, batchSize)
			if err != nil {
				log.Printf("Error fetching candles: %v", err)
				return
			}

			expectedSize := batchSize
			if endTs.Equal(req.End) && totalCandles%batchSize != 0 {
				expectedSize = totalCandles % batchSize
			}
			if len(candles) != expectedSize {
				log.Printf("Warning: %w (expected %d, got %d)", ErrIncompleteBatch, expectedSize, len(candles))
			}

			mu.Lock()
			allCandles = append(allCandles, candles...)
			mu.Unlock()
		}(startTime, endTime)
	}

	wg.Wait()
	return allCandles, nil
}

func (c *OKXClient) fetchCandles(instrument, interval string, start, end time.Time, limit int) ([]kline.CandleResponse, error) {
	u, _ := url.Parse(c.baseURL)
	u.Path = "/api/v5/market/history-candles"
	q := u.Query()
	q.Add("instId", instrument)
	q.Add("bar", interval)
	q.Add("after", strconv.FormatInt(start.UnixMilli(), 10))
	q.Add("before", strconv.FormatInt(end.UnixMilli(), 10))
	q.Add("limit", strconv.Itoa(limit))
	u.RawQuery = q.Encode()
	url := u.String()

	retryDelay := c.retryDelay
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		resp, err := c.httpClient.Get(url)
		if err != nil {
			if attempt == c.maxRetries {
				if resp.StatusCode == 429 {
					return nil, kline.ErrRateLimitExceeded
				}
				return nil, kline.ErrConnectionFailed
			}
			time.Sleep(retryDelay)
			retryDelay *= 2
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 429 {
			if attempt == c.maxRetries {
				return nil, kline.ErrRateLimitExceeded
			}
			time.Sleep(retryDelay)
			retryDelay *= 2
			continue
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		}

		var rawData struct {
			Code string      `json:"code"`
			Msg  string      `json:"msg"`
			Data []OKXCandle `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&rawData); err != nil {
			return nil, kline.ErrInvalidResponse
		}

		if rawData.Code != "0" {
			return nil, fmt.Errorf("API error: %s", rawData.Msg)
		}

		return c.convertCandles(rawData.Data), nil
	}
	return nil, ErrReconnectTooManyTimes
}

func (c *OKXClient) convertCandles(raw []OKXCandle) []kline.CandleResponse {
	candles := make([]kline.CandleResponse, len(raw))
	for i, r := range raw {
		ts, _ := strconv.ParseInt(r.Ts, 10, 64)
		open, _ := strconv.ParseFloat(r.Open, 64)
		high, _ := strconv.ParseFloat(r.High, 64)
		low, _ := strconv.ParseFloat(r.Low, 64)
		closeVal, _ := strconv.ParseFloat(r.Close, 64)
		vol, _ := strconv.ParseFloat(r.Vol, 64)
		volCcy, _ := strconv.ParseFloat(r.VolCcy, 64)
		volQuote, _ := strconv.ParseFloat(r.VolCcyQuote, 64)
		confirm := r.Confirm == "1"

		candles[i] = kline.ConstructCandle(
			ts, open, high, low, closeVal, vol, volCcy, volQuote, confirm,
		)
	}
	return candles
}

func (c *OKXClient) candlesPerInterval(interval Interval) time.Duration {
	now := time.Now()
	switch interval {
	case Interval1s:
		return time.Second
	case Interval1m:
		return time.Minute
	case Interval3m:
		return 3 * time.Minute
	case Interval5m:
		return 5 * time.Minute
	case Interval15m:
		return 15 * time.Minute
	case Interval30m:
		return 30 * time.Minute
	case Interval1h:
		return time.Hour
	case Interval2h:
		return 2 * time.Hour
	case Interval4h:
		return 4 * time.Hour
	case Interval6h:
		return 6 * time.Hour
	case Interval12h:
		return 12 * time.Hour
	case Interval1D:
		return 24 * time.Hour
	case Interval2D:
		return 2 * 24 * time.Hour
	case Interval3D:
		return 3 * 24 * time.Hour
	case Interval1W:
		return 7 * 24 * time.Hour
	case Interval1M:
		return now.AddDate(0, 1, 0).Sub(now)
	case Interval3M:
		return now.AddDate(0, 3, 0).Sub(now)
	default:
		return time.Minute
	}
}
