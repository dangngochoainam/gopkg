package workflowhelper

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type workflowhelper struct {
	c                  *amqp.Connection
	workflowRepository WorkflowRepository
}

type WorkflowHelper interface {
	SyncRequest(ctx context.Context, wfDef *WorkflowDefinition) error
	TriggerWorkflow(ctx context.Context, wfDef *WorkflowDefinition, workflow *WorkflowOutput) error
}

func NewWorkflowHelper(connection *amqp.Connection, workflowRepository WorkflowRepository) WorkflowHelper {
	return &workflowhelper{
		c:                  connection,
		workflowRepository: workflowRepository,
	}
}

func (w *workflowhelper) TriggerWorkflow(ctx context.Context, wfDef *WorkflowDefinition, workflow *WorkflowOutput) error {
	message := &Message{
		MessageID:  uuid.NewString(),
		Timestamp:  time.Now().Format(time.RFC3339),
		WorkflowID: workflow.ID,
		Payload:    string(workflow.Payload),
	}
	err := w.enqueue(ctx, wfDef, message)
	if err != nil {
		log.Printf("error while enqueue, err: %v", err)
		return err
	}
	return nil
}

func (w *workflowhelper) SyncRequest(ctx context.Context, wfDef *WorkflowDefinition) error {
	wf, err := w.workflowRepository.CreateWorkflow(context.Background(), &CreateWorkflowInput{
		Name:       wfDef.Name,
		MaxAttempt: 3,
		Payload:    []byte("{}"),
	})
	if err != nil {
		log.Printf("error while create workflow, err: %v", err)
		return err
	}

	err = w.TriggerWorkflow(ctx, wfDef, wf)
	if err != nil {
		log.Panicf("error while trigger workflow, err: %v", err)
		return err
	}

	return nil
}

func (w *workflowhelper) enqueue(ctx context.Context, wfDef *WorkflowDefinition, message *Message) error {
	ch, err := w.c.Channel()
	if err != nil {
		log.Panicf("error while create channel in listen, err: %v", err)
		return err
	}

	q, err := ch.QueueDeclare(wfDef.Address.Name, wfDef.Address.Durable, false, false, false, nil)
	if err != nil {
		log.Panicf("error while queue declare in listen, err: %v", err)
		return err
	}

	body, err := message.Marshal()
	if err != nil {
		log.Printf("error while marshal message, err: %v", err)
		return err
	}

	err = ch.PublishWithContext(ctx,
		"",
		q.Name,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "text/plain",
			Body:         body,
		})
	if err != nil {
		log.Printf("error while publish a message, err: %v", err)
		return err
	}
	log.Printf(" [x] Sent %s", message.MessageID)
	return nil
}
