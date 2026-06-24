package prometheushelper

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"google.golang.org/grpc"
)

var registry *prometheus.Registry

func GetRegistry() *prometheus.Registry {
	if registry == nil {
		registry = prometheus.NewRegistry()
	}
	return registry
}

func GetActiveConnectionsGaugeUnaryServerInterceptor(prometheusRegistry *prometheus.Registry) grpc.UnaryServerInterceptor {
	activeConnectionsGauge := promauto.With(prometheusRegistry).NewGauge(prometheus.GaugeOpts{
		Name: "grpc_server_active_connections",
		Help: "Number of active connections to the gRPC server",
	})
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		activeConnectionsGauge.Inc()
		resp, err := handler(ctx, req)
		activeConnectionsGauge.Dec()
		return resp, err
	}
}

// func NewCounterVec(opts prometheus.CounterOpts, labels []string) *prometheus.CounterVec {
// 	if opts.Name == "" {
// 		opts.Name = "http_requests_total"
// 		opts.Help = "Total number of HTTP requests received"
// 	}

// 	if len(labels) == 0 {
// 		labels = []string{"status", "path", "method"}
// 	}

// 	return prometheus.NewCounterVec(opts, labels)
// }

// func NewGauge(opts prometheus.GaugeOpts) prometheus.Gauge {
// 	if opts.Name == "" {
// 		opts.Name = "http_active_requests"
// 		opts.Help = "Number of active connections to the service"
// 	}

// 	return prometheus.NewGauge(opts)
// }

// func NewHistogramVec(opts prometheus.HistogramOpts, labels []string) *prometheus.HistogramVec {
// 	if opts.Name == "" {
// 		opts.Name = "http_request_duration_seconds"
// 		opts.Help = "Duration of HTTP requests in seconds"
// 		opts.Buckets = []float64{0.1, 0.5, 1, 2.5, 5, 10}
// 	}

// 	if len(labels) == 0 {
// 		labels = []string{"status", "path", "method"}
// 	}

// 	return prometheus.NewHistogramVec(opts, labels)
// }

// func NewSummary(opts prometheus.SummaryOpts) prometheus.Summary {
// 	if opts.Name == "" {
// 		opts.Name = "post_request_duration_seconds"
// 		opts.Help = "Duration of HTTP requests in seconds"
// 		opts.Objectives = map[float64]float64{
// 			0.5:  0.05,  // Median (50th percentile) with a 5% tolerance
// 			0.9:  0.01,  // 90th percentile with a 1% tolerance
// 			0.99: 0.001, // 99th percentile with a 0.1% tolerance
// 		}
// 	}

// 	return prometheus.NewSummary(opts)
// }
