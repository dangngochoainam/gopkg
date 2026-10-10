package workflowhelper

import (
	"encoding/json"
	"log"

	"github.com/dangngochoainam/gopkg/rabbitmqhelper"
	amqp "github.com/rabbitmq/amqp091-go"
)

type Address struct {
	Name    string
	Durable bool
}

type Message struct {
	MessageID     string `json:"message_id"`
	Timestamp     string `json:"timestamp"`
	CorrelationID string `json:"correlation_id"`
	WorkflowID    string `json:"workflow_id"`
	Payload       string `json:"payload"`
}

func (m *Message) Marshal() ([]byte, error) {
	return json.Marshal(m)
}

func (m *Message) Unmarshal(data []byte) error {
	return json.Unmarshal(data, m)
}

type messaging struct {
	c        *amqp.Connection
	Address  *Address
	consumer rabbitmqhelper.Consumer ``
}

type Messaging interface {
	Listen(msg chan<- Message)
}

func NewMessaging(
	connection *amqp.Connection,
	address *Address,
	consumer rabbitmqhelper.Consumer,
) Messaging {

	return &messaging{
		c:        connection,
		Address:  address,
		consumer: consumer,
	}
}

func (m *messaging) Listen(transport chan<- Message) {
	ch, err := m.c.Channel()
	if err != nil {
		log.Panicf("error while create channel in listen, err: %v", err)
	}

	q, err := ch.QueueDeclare(m.Address.Name, m.Address.Durable, false, false, false, nil)
	if err != nil {
		log.Panicf("error while queue declare in listen, err: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Panicf("error while consume in listen, err: %v", err)
	}

	forever := make(chan struct{}, 1)

	go func() {
		for msg := range msgs {
			// TODO: should be transfer message to 1 worker pool to handle
			message := Message{}
			if err := message.Unmarshal(msg.Body); err != nil {
				log.Printf("error while unmarshal message, drop it, err: %v, body: %s", err, msg.Body)
				// requeue=false: a malformed body would fail again on every redelivery.
				if err := msg.Nack(false, false); err != nil {
					log.Printf("error while nack message, err: %v", err)
				}
				continue
			}
			transport <- message
			log.Printf("Received a message: %s", msg.Body)
			log.Printf("Done")
			if err := msg.Ack(true); err != nil {
				log.Printf("error while ack message, err: %v", err)
			}
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever

}
