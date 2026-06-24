package rabbitmqhelper

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Topology is a declarative description of the exchanges, queues, and bindings a
// publisher/consumer depends on. It is declared idempotently on connect and
// re-declared after every reconnect — channels do NOT auto-recover topology.
type Topology struct {
	Exchanges []ExchangeSpec
	Queues    []QueueSpec
	Bindings  []BindingSpec
}

type ExchangeSpec struct {
	Name       string
	Kind       string // "direct" | "fanout" | "topic" | "headers"
	Durable    bool
	AutoDelete bool
	Internal   bool
	Args       amqp.Table
}

type QueueSpec struct {
	Name       string
	Durable    bool
	AutoDelete bool
	Exclusive  bool
	Args       amqp.Table // e.g. {"x-dead-letter-exchange": "..."}
}

type BindingSpec struct {
	Queue      string
	Exchange   string
	RoutingKey string
	Args       amqp.Table
}

// Declare applies the topology to ch in dependency order: exchanges, then
// queues, then bindings. All declarations are idempotent on the broker as long
// as their properties match an existing definition.
func (t Topology) Declare(ch *amqp.Channel) error {
	for _, e := range t.Exchanges {
		if err := ch.ExchangeDeclare(e.Name, e.Kind, e.Durable, e.AutoDelete, e.Internal, false, e.Args); err != nil {
			return fmt.Errorf("rabbitmqhelper: declare exchange %q: %w", e.Name, err)
		}
	}
	for _, q := range t.Queues {
		if _, err := ch.QueueDeclare(q.Name, q.Durable, q.AutoDelete, q.Exclusive, false, q.Args); err != nil {
			return fmt.Errorf("rabbitmqhelper: declare queue %q: %w", q.Name, err)
		}
	}
	for _, b := range t.Bindings {
		if err := ch.QueueBind(b.Queue, b.RoutingKey, b.Exchange, false, b.Args); err != nil {
			return fmt.Errorf("rabbitmqhelper: bind queue %q to %q: %w", b.Queue, b.Exchange, err)
		}
	}
	return nil
}
