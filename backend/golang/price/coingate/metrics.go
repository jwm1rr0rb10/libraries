package coingate

import "trade/app/pkg/metrics"

var (
	requestCounter = metrics.NewCounter(metrics.CounterOpts{
		Name: "coingate_request_total",
		Help: "Total number of requests to Coingate API using HTTP",
	})
)

func incrementRequestCounter() {
	requestCounter.Inc()
}
