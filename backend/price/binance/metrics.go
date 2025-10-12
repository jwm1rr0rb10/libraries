package binance

import "trade/app/pkg/metrics"

var (
	requestCounter = metrics.NewCounter(metrics.CounterOpts{
		Name: "binance_request_total",
		Help: "Total number of requests to Binance API using HTTP",
	})
)

func incrementRequestCounter() {
	requestCounter.Inc()
}
