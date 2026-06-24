package rabbitmqhelper

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

// HandlerFunc processes a single delivery. Returning nil acks the message;
// returning an error (or panicking) nacks it (requeued or dead-lettered per the
// SubscribeOption). Handlers MUST be idempotent: at-least-once delivery means a
// message can be redelivered (reconnect, redelivery after a missed ack).
type HandlerFunc func(ctx context.Context, d amqp.Delivery) error

// Consumer subscribes handlers to queues and runs a managed consume loop that
// re-declares topology and re-issues basic.consume after every reconnect, with
// manual ack, bounded concurrency, and graceful drain on Close.
type Consumer interface {
	// Subscribe registers a handler. Must be called before Start.
	Subscribe(queue string, h HandlerFunc, opts ...SubscribeOption) error
	// Start begins consuming. Non-blocking; lifetime is bound to ctx and Close.
	Start(ctx context.Context) error
	Close() error
}

type subscription struct {
	queue   string
	handler HandlerFunc
	opts    *subscribeOptions
}

type consumer struct {
	conn *ConsumerConnection
	topo Topology
	opts *serviceOptions
	log  *zap.Logger

	subs    []subscription
	started atomic.Bool

	ctx        context.Context
	cancel     context.CancelFunc
	closeOnce  sync.Once
	closedFlag atomic.Bool
	wg         sync.WaitGroup
}

func NewConsumer(conn *ConsumerConnection, topo Topology, opts ...ServiceOption) (Consumer, error) {
	o := applyServiceOptions(opts)
	return &consumer{
		conn: conn,
		topo: topo,
		opts: o,
		log:  resolveLogger(o.logger).With(zap.String("component", "rabbitmq-consumer")),
	}, nil
}

func (c *consumer) Subscribe(queue string, h HandlerFunc, opts ...SubscribeOption) error {
	if c.started.Load() {
		return errors.New("rabbitmqhelper: Subscribe called after Start")
	}
	so := defaultSubscribeOptions()
	for _, opt := range opts {
		opt(so)
	}
	c.subs = append(c.subs, subscription{queue: queue, handler: h, opts: so})
	return nil
}

func (c *consumer) Start(ctx context.Context) error {
	if !c.started.CompareAndSwap(false, true) {
		return errors.New("rabbitmqhelper: Start called twice")
	}
	if len(c.subs) == 0 {
		return errors.New("rabbitmqhelper: Start with no subscriptions")
	}
	c.ctx, c.cancel = context.WithCancel(ctx)
	for _, sub := range c.subs {
		c.wg.Add(1)
		go c.runSubscription(sub)
	}
	return nil
}

// runSubscription keeps a subscription alive across reconnects: on any channel
// loss it re-acquires a channel (which blocks until the connection recovers),
// re-declares topology, and re-issues basic.consume.
func (c *consumer) runSubscription(sub subscription) {
	defer c.wg.Done()

	tag := sub.opts.consumerTag
	if tag == "" {
		tag = "consumer-" + uuid.NewString()
	}
	backoff := time.Second

	for {
		if c.ctx.Err() != nil {
			return
		}
		ch, deliveries, err := c.consume(sub.queue, tag)
		if err != nil {
			c.log.Warn("consume setup failed",
				zap.String("queue", sub.queue), zap.Error(err))
			select {
			case <-c.ctx.Done():
				return
			case <-time.After(backoff):
			}
			backoff = min(backoff*2, 30*time.Second)
			continue
		}
		backoff = time.Second
		c.log.Info("consuming", zap.String("queue", sub.queue), zap.String("tag", tag))

		if graceful := c.dispatch(ch, deliveries, sub, tag); graceful {
			return
		}
		c.log.Warn("delivery channel closed, re-establishing",
			zap.String("queue", sub.queue))
	}
}

func (c *consumer) consume(queue, tag string) (*amqp.Channel, <-chan amqp.Delivery, error) {
	ch, err := c.conn.Channel(c.ctx)
	if err != nil {
		return nil, nil, err
	}
	if err := c.topo.Declare(ch); err != nil {
		_ = ch.Close()
		return nil, nil, err
	}
	if err := ch.Qos(c.opts.prefetch, 0, false); err != nil {
		_ = ch.Close()
		return nil, nil, err
	}
	deliveries, err := ch.Consume(queue, tag, false, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		return nil, nil, err
	}
	return ch, deliveries, nil
}

// dispatch fans deliveries out to a bounded worker pool. Returns true when the
// loop should stop permanently (Close / ctx cancel), false when the channel
// dropped and the subscription should re-establish.
func (c *consumer) dispatch(ch *amqp.Channel, deliveries <-chan amqp.Delivery, sub subscription, tag string) bool {
	sem := make(chan struct{}, c.opts.workerConcurrency)
	var inflight sync.WaitGroup
	ctxDone := c.ctx.Done()
	cancelled := false

	for {
		select {
		case <-ctxDone:
			// Graceful: stop new deliveries; the broker closes `deliveries`
			// after already-prefetched messages drain through.
			cancelled = true
			ctxDone = nil // disable this case to avoid a busy loop
			_ = ch.Cancel(tag, false)
		case d, ok := <-deliveries:
			if !ok {
				c.drain(&inflight, ch)
				return cancelled || c.closedFlag.Load() || c.ctx.Err() != nil
			}
			sem <- struct{}{}
			inflight.Add(1)
			go func(d amqp.Delivery) {
				defer inflight.Done()
				defer func() { <-sem }()
				c.handle(sub, d)
			}(d)
		}
	}
}

func (c *consumer) drain(inflight *sync.WaitGroup, ch *amqp.Channel) {
	done := make(chan struct{})
	go func() {
		inflight.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(c.opts.shutdownTimeout):
		c.log.Warn("shutdown timeout: in-flight handlers did not drain in time")
	}
	_ = ch.Close()
}

func (c *consumer) handle(sub subscription, d amqp.Delivery) {
	// Detached from c.ctx so an in-flight handler is allowed to finish during
	// graceful drain (the drain timeout is the upper bound, not ctx cancel).
	err := func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("handler panic: %v", r)
			}
		}()
		return sub.handler(context.Background(), d)
	}()

	if err != nil {
		c.log.Error("handler error",
			zap.String("queue", sub.queue),
			zap.String("messageId", d.MessageId),
			zap.Error(err))
		if nackErr := d.Nack(false, sub.opts.requeueOnError); nackErr != nil {
			c.log.Warn("nack failed", zap.String("messageId", d.MessageId), zap.Error(nackErr))
		}
		return
	}
	if ackErr := d.Ack(false); ackErr != nil {
		c.log.Warn("ack failed", zap.String("messageId", d.MessageId), zap.Error(ackErr))
	}
}

// Close stops all subscriptions, waits for in-flight handlers to drain (bounded
// by WithShutdownTimeout), and closes the consume channels. It does NOT close
// the underlying connection — that is owned by the DI container / shutdown.
func (c *consumer) Close() error {
	c.closeOnce.Do(func() {
		c.closedFlag.Store(true)
		if c.cancel != nil {
			c.cancel()
		}
	})
	c.wg.Wait()
	return nil
}
