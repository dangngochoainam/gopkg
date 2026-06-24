// Package rabbitmqhelper provides an auto-reconnecting RabbitMQ connection wrapper.
//
// IMPORTANT: amqp091.Channel does NOT auto-reconnect — only the Connection does.
// After receiving a signal from NotifyReconnect(), callers must:
//   - call Channel() to get a fresh channel from the new connection
//   - re-declare all exchanges, queues, and bindings
//   - re-issue basic.Consume calls
//
// The helper signals reconnection; it cannot re-establish application-level topology.
package rabbitmqhelper

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"

	"github.com/dangngochoainam/gopkg/loghelper"
)

var ErrClosed = errors.New("rabbitmqhelper: connection is closed")

type RabbitMQHelperConfig struct {
	Host     string
	Port     uint32
	Username string
	Password string
	Vhost    string
}

func (c *RabbitMQHelperConfig) amqpURI(useTLS bool) string {
	scheme := "amqp"
	if useTLS {
		scheme = "amqps"
	}
	return fmt.Sprintf("%s://%s:%s@%s:%d/%s",
		scheme, c.Username, c.Password, c.Host, c.Port, c.Vhost)
}

// Connection is a thread-safe, auto-reconnecting wrapper around amqp091.Connection.
type Connection struct {
	cfg  *RabbitMQHelperConfig
	opts *rabbitMQHelperOptions

	mu          sync.RWMutex
	current     *amqp.Connection
	reconnectCh chan struct{}

	done          chan struct{}
	closed        atomic.Bool
	connectedFlag atomic.Bool

	wg  sync.WaitGroup
	log *zap.Logger
}

// PublisherConnection is a named wrapper so Dig can inject it separately from ConsumerConnection.
type PublisherConnection struct{ *Connection }

// ConsumerConnection is a named wrapper so Dig can inject it separately from PublisherConnection.
type ConsumerConnection struct{ *Connection }

// NewRabbitMQHelper dials RabbitMQ and starts a supervise goroutine.
// Returns an error if the initial dial fails — this surfaces config errors at boot time.
func NewRabbitMQHelper(cfg *RabbitMQHelperConfig, opts ...RabbitMQHelperOption) (*Connection, error) {
	options := defaultOptions()
	for _, opt := range opts {
		opt(options)
	}

	var log *zap.Logger
	switch {
	case options.logger != nil:
		log = options.logger
	case loghelper.Logger != nil && loghelper.Logger.SugaredLogger != nil:
		log = loghelper.Logger.Desugar()
	default:
		log = zap.NewNop()
	}

	c := &Connection{
		cfg:         cfg,
		opts:        options,
		reconnectCh: make(chan struct{}),
		done:        make(chan struct{}),
		log:         log.With(zap.String("connection", options.name)),
	}

	conn, notifyClose, err := c.dial()
	if err != nil {
		return nil, fmt.Errorf("rabbitmqhelper: initial dial failed: %w", err)
	}
	c.current = conn
	c.connectedFlag.Store(true)

	c.wg.Add(1)
	go c.supervise(notifyClose)

	return c, nil
}

func (c *Connection) GetConn() *amqp.Connection {
	return c.current
}

// Channel returns a fresh AMQP channel. If the connection is reconnecting, it
// blocks until reconnection succeeds, ctx is cancelled, or Close() is called.
func (c *Connection) Channel(ctx context.Context) (*amqp.Channel, error) {
	for {
		if c.closed.Load() {
			return nil, ErrClosed
		}

		c.mu.RLock()
		conn := c.current
		reconnectCh := c.reconnectCh
		c.mu.RUnlock()

		if conn != nil && !conn.IsClosed() {
			ch, err := conn.Channel()
			if err == nil {
				return ch, nil
			}
		}

		// Connection is not usable yet — wait for reconnect, ctx cancel, or close.
		select {
		case <-reconnectCh:
			// reconnect succeeded, retry
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.done:
			return nil, ErrClosed
		}
	}
}

// NotifyReconnect returns a channel that is closed when a successful reconnect occurs.
// Get a fresh channel after each reconnect — the old one is permanently closed.
func (c *Connection) NotifyReconnect() <-chan struct{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.reconnectCh
}

// IsConnected reports whether the connection is currently alive.
func (c *Connection) IsConnected() bool {
	return c.connectedFlag.Load()
}

// Close shuts down the connection idempotently. It waits for the supervise
// goroutine to exit before returning.
func (c *Connection) Close() error {
	if !c.closed.CompareAndSwap(false, true) {
		return nil
	}

	close(c.done)

	c.mu.RLock()
	conn := c.current
	c.mu.RUnlock()

	var closeErr error
	if conn != nil {
		closeErr = conn.Close()
	}

	c.wg.Wait()
	return closeErr
}

func (c *Connection) dial() (*amqp.Connection, <-chan *amqp.Error, error) {
	cfg := amqp.Config{
		Heartbeat: c.opts.heartbeat,
		Dial: func(network, addr string) (net.Conn, error) {
			return net.DialTimeout(network, addr, c.opts.dialTimeout)
		},
		TLSClientConfig: c.opts.tlsConfig,
		Properties: amqp.Table{
			"connection_name": c.opts.name,
		},
	}

	uri := c.cfg.amqpURI(c.opts.tlsConfig != nil)
	conn, err := amqp.DialConfig(uri, cfg)
	if err != nil {
		return nil, nil, err
	}

	// NOTE: Why Buffer Size 1
	notifyClose := make(chan *amqp.Error, 1)
	conn.NotifyClose(notifyClose)
	return conn, notifyClose, nil
}

func (c *Connection) setCurrent(newConn *amqp.Connection) {
	c.mu.Lock()
	c.current = newConn
	oldCh := c.reconnectCh
	c.reconnectCh = make(chan struct{})
	c.mu.Unlock()

	close(oldCh) // broadcast wake-up to all Channel() waiters
}

func (c *Connection) supervise(notifyClose <-chan *amqp.Error) {
	defer c.wg.Done()

	for {
		select {
		case <-c.done:
			return
		case amqpErr, ok := <-notifyClose:
			if ok {
				c.log.Warn("rabbitmq connection lost", zap.Error(amqpErr))
			}
			c.connectedFlag.Store(false)

			newConn, newNotifyClose, err := c.reconnectLoop()
			if err != nil {
				// max attempts exhausted — log and exit; Channel() callers will
				// time out via their own context
				c.log.Error("rabbitmq reconnect attempts exhausted", zap.Error(err))
				return
			}

			c.setCurrent(newConn)
			c.connectedFlag.Store(true)
			c.log.Info("rabbitmq reconnected")
			notifyClose = newNotifyClose
		}
	}
}

func (c *Connection) reconnectLoop() (*amqp.Connection, <-chan *amqp.Error, error) {
	delay := c.opts.reconnectInitial
	attempt := 0

	for {
		attempt++
		if c.opts.reconnectMaxAttempts > 0 && attempt > c.opts.reconnectMaxAttempts {
			return nil, nil, fmt.Errorf("exceeded %d reconnect attempts", c.opts.reconnectMaxAttempts)
		}

		c.log.Info("rabbitmq reconnecting",
			zap.Int("attempt", attempt),
			zap.Duration("delay", delay),
		)

		// Sleep with jitter, but exit immediately if Close() is called.
		jitter := time.Duration(float64(delay) * (0.8 + rand.Float64()*0.4))
		timer := time.NewTimer(jitter)
		select {
		case <-c.done:
			timer.Stop()
			return nil, nil, ErrClosed
		case <-timer.C:
		}

		conn, notifyClose, err := c.dial()
		if err != nil {
			c.log.Warn("rabbitmq reconnect failed", zap.Int("attempt", attempt), zap.Error(err))
			delay = min(delay*2, c.opts.reconnectMax)
			continue
		}

		return conn, notifyClose, nil
	}
}
