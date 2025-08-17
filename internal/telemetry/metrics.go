package telemetry

import "github.com/prometheus/client_golang/prometheus"

var (
	ReqCounter = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "http_requests_total", Help: "Total HTTP requests."},
		[]string{"route","method","code"},
	)
	ReqLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "Latency."},
		[]string{"route","method"},
	)
)

func MustRegister() {
	prometheus.MustRegister(ReqCounter, ReqLatency)
}
