package rabbitmqhelper

import (
	"time"

	"go.uber.org/zap"

	"github.com/dangngochoainam/gopkg/loghelper"
)

// ServiceOption configures a Publisher or Consumer. Mirrors the connection-level
// option pattern in options.go.
type ServiceOption func(*serviceOptions)

type serviceOptions struct {
	prefetch          int           // consumer QoS prefetch count
	workerConcurrency int           // consumer worker pool size
	publishTimeout    time.Duration // per-attempt publish+confirm deadline
	publishRetries    int           // additional attempts after the first
	shutdownTimeout   time.Duration // max wait for in-flight handlers to drain
	logger            *zap.Logger
}

func defaultServiceOptions() *serviceOptions {
	return &serviceOptions{
		prefetch:          16,
		workerConcurrency: 16,
		publishTimeout:    5 * time.Second,
		publishRetries:    3,
		shutdownTimeout:   30 * time.Second,
	}
}

// WithPrefetch sets the consumer QoS prefetch (unacked messages the broker will
// push before waiting for acks). Keep it aligned with WithWorkerConcurrency.
func WithPrefetch(n int) ServiceOption {
	return func(o *serviceOptions) { o.prefetch = n }
}

// WithWorkerConcurrency caps the number of deliveries processed in parallel.
func WithWorkerConcurrency(n int) ServiceOption {
	return func(o *serviceOptions) { o.workerConcurrency = n }
}

// WithPublishTimeout bounds a single publish+confirm attempt.
func WithPublishTimeout(d time.Duration) ServiceOption {
	return func(o *serviceOptions) { o.publishTimeout = d }
}

// WithPublishRetries sets how many extra attempts a publish gets after the
// first failure (transient errors only).
func WithPublishRetries(n int) ServiceOption {
	return func(o *serviceOptions) { o.publishRetries = n }
}

// WithShutdownTimeout bounds how long Consumer.Close() waits for in-flight
// handlers to finish before forcing the channel closed.
func WithShutdownTimeout(d time.Duration) ServiceOption {
	return func(o *serviceOptions) { o.shutdownTimeout = d }
}

// WithServiceLogger overrides the logger. Falls back to loghelper.Logger, then
// a no-op logger — identical resolution to NewRabbitMQHelper.
func WithServiceLogger(l *zap.Logger) ServiceOption {
	return func(o *serviceOptions) { o.logger = l }
}

func applyServiceOptions(opts []ServiceOption) *serviceOptions {
	o := defaultServiceOptions()
	for _, opt := range opts {
		opt(o)
	}
	return o
}

func resolveLogger(l *zap.Logger) *zap.Logger {
	switch {
	case l != nil:
		return l
	case loghelper.Logger != nil && loghelper.Logger.SugaredLogger != nil:
		return loghelper.Logger.Desugar()
	default:
		return zap.NewNop()
	}
}

// SubscribeOption configures a single Consumer.Subscribe call.
type SubscribeOption func(*subscribeOptions)

type subscribeOptions struct {
	requeueOnError bool
	consumerTag    string
}

func defaultSubscribeOptions() *subscribeOptions {
	return &subscribeOptions{requeueOnError: false}
}

// WithRequeueOnError controls the Nack requeue flag when a handler returns an
// error. Default false so failed messages dead-letter instead of hot-looping.
func WithRequeueOnError(requeue bool) SubscribeOption {
	return func(o *subscribeOptions) { o.requeueOnError = requeue }
}

// WithConsumerTag sets a stable consumer tag (visible in the management UI).
func WithConsumerTag(tag string) SubscribeOption {
	return func(o *subscribeOptions) { o.consumerTag = tag }
}
