package rabbitmqhelper

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

// Publisher publishes messages with at-least-once delivery: a dedicated
// confirm-mode channel, broker confirms waited per message, and transient
// failures retried after re-acquiring the channel. The declared Topology is
// re-applied automatically after every reconnect.
//
// Publish is safe for concurrent use; calls are serialized because a
// confirm-mode channel with deferred confirms is not goroutine-safe.
type Publisher interface {
	Publish(ctx context.Context, exchange, routingKey string, msg amqp.Publishing) error
	Close() error
}

type publisher struct {
	conn *PublisherConnection
	topo Topology
	opts *serviceOptions
	log  *zap.Logger

	mu sync.Mutex // serializes publishes and channel rebuilds
	ch *amqp.Channel

	closeOnce  sync.Once
	closedFlag atomic.Bool
	done       chan struct{}
	wg         sync.WaitGroup
}

func NewPublisher(conn *PublisherConnection, topo Topology, opts ...ServiceOption) (Publisher, error) {
	o := applyServiceOptions(opts)
	p := &publisher{
		conn: conn,
		topo: topo,
		opts: o,
		log:  resolveLogger(o.logger).With(zap.String("component", "rabbitmq-publisher")),
		done: make(chan struct{}),
	}

	ctx, cancel := context.WithTimeout(context.Background(), o.publishTimeout)
	defer cancel()
	p.mu.Lock()
	err := p.rebuildLocked(ctx)
	p.mu.Unlock()
	if err != nil {
		return nil, fmt.Errorf("rabbitmqhelper: publisher init: %w", err)
	}

	p.wg.Add(1)
	go p.watchReconnect()
	return p, nil
}

// rebuildLocked acquires a fresh channel, declares topology, and enables
// publisher confirms. Caller must hold p.mu.
func (p *publisher) rebuildLocked(ctx context.Context) error {
	ch, err := p.conn.Channel(ctx)
	if err != nil {
		return err
	}
	err = p.topo.Declare(ch)
	if err != nil {
		_ = ch.Close()
		return err
	}
	err = ch.Confirm(false)
	if err != nil {
		_ = ch.Close()
		return err
	}
	p.ch = ch
	return nil
}

func (p *publisher) Publish(ctx context.Context, exchange, routingKey string, msg amqp.Publishing) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if msg.DeliveryMode == 0 {
		msg.DeliveryMode = amqp.Persistent
	}
	if msg.MessageId == "" {
		msg.MessageId = uuid.NewString()
	}
	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	var lastErr error
	for attempt := 0; attempt <= p.opts.publishRetries; attempt++ {
		if p.closedFlag.Load() {
			return ErrClosed
		}
		if p.ch == nil || p.ch.IsClosed() {
			if err := p.rebuildLocked(ctx); err != nil {
				lastErr = err
				continue
			}
		}

		actx, cancel := context.WithTimeout(ctx, p.opts.publishTimeout)
		dc, err := p.ch.PublishWithDeferredConfirmWithContext(actx, exchange, routingKey, false, false, msg)
		if err != nil {
			cancel()
			lastErr = err
			p.ch = nil // force rebuild on next attempt
			continue
		}
		acked, err := dc.WaitContext(actx)
		cancel()
		if err != nil {
			lastErr = err
			p.ch = nil
			continue
		}
		if !acked {
			lastErr = fmt.Errorf("broker nacked the message")
			continue
		}
		return nil
	}
	return fmt.Errorf("rabbitmqhelper: publish failed after %d attempts: %w", p.opts.publishRetries+1, lastErr)
}

// watchReconnect proactively rebuilds the channel after each reconnect so the
// next publish doesn't pay the rebuild cost (and topology is re-declared).
func (p *publisher) watchReconnect() {
	defer p.wg.Done()
	for {
		notify := p.conn.NotifyReconnect()
		select {
		case <-p.done:
			return
		case <-notify:
			if p.closedFlag.Load() {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), p.opts.publishTimeout)
			p.mu.Lock()
			if err := p.rebuildLocked(ctx); err != nil {
				p.log.Warn("rebuild after reconnect failed", zap.Error(err))
				p.ch = nil
			} else {
				p.log.Info("channel rebuilt after reconnect")
			}
			p.mu.Unlock()
			cancel()
		}
	}
}

// Close stops the reconnect watcher and closes the channel. It does NOT close
// the underlying connection — that is owned by the DI container / shutdown.
func (p *publisher) Close() error {
	p.closeOnce.Do(func() {
		p.closedFlag.Store(true)
		close(p.done)
	})
	p.wg.Wait()

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ch != nil && !p.ch.IsClosed() {
		return p.ch.Close()
	}
	return nil
}
