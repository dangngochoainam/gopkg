package workflowhelper

import (
	"context"
	"log"
	"time"

	"github.com/dangngochoainam/gopkg/rabbitmqhelper"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type workflowhelper struct {
	c                  *amqp.Connection
	workflowRepository WorkflowRepository
	publisher          rabbitmqhelper.Publisher
}

type WorkflowHelper interface {
	SyncRequest(ctx context.Context, wfDef *WorkflowDefinition) error
	TriggerWorkflow(ctx context.Context, wfDef *WorkflowDefinition, workflow *WorkflowOutput) error
}

func NewWorkflowHelper(
	connection *amqp.Connection,
	workflowRepository WorkflowRepository,
	publisherConn *rabbitmqhelper.PublisherConnection,
) WorkflowHelper {

	topology := rabbitmqhelper.Topology{}
	publisher, err := rabbitmqhelper.NewPublisher(publisherConn, topology)
	if err != nil {
		log.Fatalf("error while creating publisher, err: %v", err)
	}
	return &workflowhelper{
		c:                  connection,
		workflowRepository: workflowRepository,
		publisher:          publisher,
	}
}

func (w *workflowhelper) TriggerWorkflow(ctx context.Context, wfDef *WorkflowDefinition, workflow *WorkflowOutput) error {
	message := &Message{
		MessageID:     uuid.NewString(),
		Timestamp:     time.Now().Format(time.RFC3339),
		WorkflowID:    workflow.ID,
		Payload:       string(workflow.Payload),
		CorrelationID: workflow.CorrelationID,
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
	body, err := message.Marshal()
	if err != nil {
		log.Printf("error while marshal message, err: %v", err)
		return err
	}

	publishMsg := amqp.Publishing{
		MessageId:    message.MessageID,
		DeliveryMode: amqp.Persistent,
		ContentType:  "text/plain",
		Body:         body,
	}
	return w.publisher.Publish(ctx, "", wfDef.Address.Name, publishMsg)
}
