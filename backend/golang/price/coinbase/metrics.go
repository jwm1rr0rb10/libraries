package coinbase

import "trade/app/pkg/metrics"

var (
	requestCounter = metrics.NewCounter(metrics.CounterOpts{
		Name: "coinbase_request_total",
		Help: "Total number of requests to Coinbase API using HTTP",
	})
)

func incrementRequestCounter() {
	requestCounter.Inc()
}
