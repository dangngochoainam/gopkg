package redisclienthelper

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisClientHelperOption func(*redis.Options)

type RedisClientHelperOptions struct {
	MaxRetries      int // retries when the command fails (e.g., network timeout, temporary Redis unavailability, read/write errors)
	MinRetryBackoff time.Duration
	MaxRetryBackoff time.Duration

	DialTimeout        time.Duration
	DialerRetries      int
	DialerRetryTimeout time.Duration

	ReadTimeout  time.Duration
	WriteTimeout time.Duration

	PoolSize        int
	MinIdleConns    int
	MaxIdleConns    int
	ConnMaxIdleTime time.Duration
}

// WithDialerOptions configures dialer settings for Redis connections when connecting to the Redis server
func WithDialerOptions(dialTimeout time.Duration, dialerRetries int, dialerRetryTimeout time.Duration) RedisClientHelperOption {
	return func(options *redis.Options) {
		options.DialTimeout = dialTimeout
		options.DialerRetries = dialerRetries
		options.DialerRetryTimeout = dialerRetryTimeout

	}
}

// WithRetryOptions configures retry behavior for Redis operations commands
func WithRetryOptions(maxRetries int, minRetryBackoff, maxRetryBackoff time.Duration) RedisClientHelperOption {
	return func(options *redis.Options) {
		options.MaxRetries = maxRetries
		options.MinRetryBackoff = minRetryBackoff
		options.MaxRetryBackoff = maxRetryBackoff
	}
}

// WithTimeoutOptions configures read and write timeouts for Redis operations commands
func WithTimeoutOptions(readTimeout, writeTimeout time.Duration) RedisClientHelperOption {
	return func(options *redis.Options) {
		options.ReadTimeout = readTimeout
		options.WriteTimeout = writeTimeout
	}
}

// WithPoolOptions configures connection pool settings for Redis
func WithPoolOptions(poolSize, minIdleConns, maxIdleConns int, connMaxIdleTime time.Duration) RedisClientHelperOption {
	return func(options *redis.Options) {
		options.PoolSize = poolSize
		options.MinIdleConns = minIdleConns
		options.MaxIdleConns = maxIdleConns
		options.ConnMaxIdleTime = connMaxIdleTime
	}
}
