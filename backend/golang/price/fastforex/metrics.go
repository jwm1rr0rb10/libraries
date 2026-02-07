package fastforex

import "trade/app/pkg/metrics"

var (
	requestCounter = metrics.NewCounter(metrics.CounterOpts{
		Name: "fastforex_request_total",
		Help: "Total number of requests to FastForex API using HTTP",
	})
)

func incrementRequestCounter() {
	requestCounter.Inc()
}
