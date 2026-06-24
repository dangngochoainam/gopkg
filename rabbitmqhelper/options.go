package rabbitmqhelper

import (
	"crypto/tls"
	"time"

	"go.uber.org/zap"
)

type RabbitMQHelperOption func(*rabbitMQHelperOptions)

type rabbitMQHelperOptions struct {
	heartbeat            time.Duration
	dialTimeout          time.Duration
	reconnectInitial     time.Duration
	reconnectMax         time.Duration
	reconnectMaxAttempts int
	name                 string
	logger               *zap.Logger
	tlsConfig            *tls.Config
}

func defaultOptions() *rabbitMQHelperOptions {
	return &rabbitMQHelperOptions{
		heartbeat:            10 * time.Second,
		dialTimeout:          30 * time.Second,
		reconnectInitial:     1 * time.Second,
		reconnectMax:         30 * time.Second,
		reconnectMaxAttempts: 0,
		name:                 "go-app",
	}
}

func WithHeartbeat(d time.Duration) RabbitMQHelperOption {
	return func(o *rabbitMQHelperOptions) {
		o.heartbeat = d
	}
}

func WithDialTimeout(d time.Duration) RabbitMQHelperOption {
	return func(o *rabbitMQHelperOptions) {
		o.dialTimeout = d
	}
}

func WithReconnect(initial, max time.Duration, maxAttempts int) RabbitMQHelperOption {
	return func(o *rabbitMQHelperOptions) {
		o.reconnectInitial = initial
		o.reconnectMax = max
		o.reconnectMaxAttempts = maxAttempts
	}
}

// WithName sets the AMQP connection_name property, visible in the RabbitMQ
// management UI. Use distinct names for publisher and consumer connections
// to make ops triage practical.
func WithName(name string) RabbitMQHelperOption {
	return func(o *rabbitMQHelperOptions) {
		o.name = name
	}
}

func WithLogger(l *zap.Logger) RabbitMQHelperOption {
	return func(o *rabbitMQHelperOptions) {
		o.logger = l
	}
}

func WithTLSConfig(cfg *tls.Config) RabbitMQHelperOption {
	return func(o *rabbitMQHelperOptions) {
		o.tlsConfig = cfg
	}
}
