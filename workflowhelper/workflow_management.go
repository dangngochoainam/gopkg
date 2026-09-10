package workflowhelper

import (
	"context"
	"log"
	"slices"

	"github.com/dangngochoainam/gopkg/rabbitmqhelper"
	"github.com/dangngochoainam/gopkg/workflowhelper/workflowdb"
	amqp "github.com/rabbitmq/amqp091-go"
)

type workflowManagement struct {
	messaging          Messaging
	workflow           Workflow
	distributor        Distributor
	workflowRepository WorkflowRepository
}

type WorkflowManagement interface {
	Start()
	Stop()
}

// TODO: should be add logger to workflow management
func NewWorkflowManagement(amqpConn *amqp.Connection,
	workflow Workflow,
	workflowRepository WorkflowRepository,
	wfHelper WorkflowHelper,
	publisherConn *rabbitmqhelper.PublisherConnection,
	consumerConn *rabbitmqhelper.ConsumerConnection,

) WorkflowManagement {
	workflowDef := workflow.GetDEF()

	topology := rabbitmqhelper.Topology{
		Queues: []rabbitmqhelper.QueueSpec{
			{
				Name:    workflowDef.Address.Name,
				Durable: workflowDef.Address.Durable,
			},
		},
	}
	publisher, err := rabbitmqhelper.NewPublisher(publisherConn, topology)
	if err != nil {
		log.Fatalf("error while creating publisher, err: %v", err)
	}
	consumer, err := rabbitmqhelper.NewConsumer(consumerConn, topology)
	if err != nil {
		log.Fatalf("error while creating consumer, err: %v", err)
	}

	messaging := NewMessaging(amqpConn, workflowDef.Address, consumer)

	distributor := NewDistributor(amqpConn, workflowDef, workflowRepository, wfHelper, publisher)

	return &workflowManagement{
		workflow:           workflow,
		messaging:          messaging,
		distributor:        distributor,
		workflowRepository: workflowRepository,
	}
}

func (w *workflowManagement) Stop() {}

func (w *workflowManagement) Start() {
	log.Printf("start workflow management for workflow: %s", w.workflow.GetDEF().Name)
	transport := make(chan Message, 1)
	go w.messaging.Listen(transport)
	w.distributor.Start()
	for message := range transport {
		w.execute(message)
	}
}

func (w *workflowManagement) isWorkflowValid(wfItem *WorkflowOutput) bool {
	return wfItem != nil &&
		!wfItem.IsFinished &&
		!slices.Contains(workflowdb.WorkflowFinalStatuses, wfItem.Status) &&
		wfItem.CurrentAttempt < wfItem.MaxAttempt
}

func (w *workflowManagement) isFirstTimeExecute(wfItem *WorkflowOutput) bool {
	return wfItem != nil &&
		!wfItem.IsExecuted &&
		wfItem.Status == workflowdb.WorkflowStatusNew &&
		wfItem.CurrentAttempt == 0
}

func (w *workflowManagement) isFinalRunStatus(runStatus RunStatus) bool {
	finalRunStatus := []RunStatus{RunStatusFailed, RunStatusSucceeded}
	return slices.Contains(finalRunStatus, runStatus)
}

func (w *workflowManagement) mapRunStatusToWfStatus(runStatus RunStatus) workflowdb.WorkflowStatus {
	switch runStatus {
	case RunStatusFailed:
		return workflowdb.WorkflowStatusFailed
	case RunStatusSucceeded:
		return workflowdb.WorkflowStatusDone
	case RunStatusContinue:
		return workflowdb.WorkflowStatusProcessing
	case RunStatusSkip:
		return workflowdb.WorkflowStatusProcessing
	}
	return workflowdb.WorkflowStatusFailed
}

// TODO: should be add lock to lock workflow item when execute, to avoid multiple distributor distribute same workflow item at same time
func (w *workflowManagement) execute(message Message) {
	ctx := context.Background()

	wfItem, err := w.workflowRepository.FindByID(ctx, message.WorkflowID)
	if err != nil {
		log.Printf("error while finding workflow by ID, err: %v", err)
		return
	}

	if !w.isWorkflowValid(wfItem) {
		log.Printf("workflow item with id: %s is not valid, skip processing", wfItem.ID)
		return
	}

	if w.isFirstTimeExecute(wfItem) {
		_, err = w.workflowRepository.UpdateFirstTimeExecute(ctx, wfItem.ID)
		if err != nil {
			log.Printf("error while update workflow status, err: %v", err)
			return
		}
	}

	runStatus, err := w.workflow.Run(ctx, message)
	if err != nil {
		log.Printf("error while running workflow, err: %v", err)
	}
	wfStatus := w.mapRunStatusToWfStatus(runStatus)

	if runStatus != RunStatusSkip {
		_, err = w.workflowRepository.IncreaseAttempt(ctx, wfItem.ID)
		if err != nil {
			log.Printf("error while increase attempt, err: %v", err)
			return
		}
	}

	wfItem, err = w.workflowRepository.FindByID(ctx, message.WorkflowID)
	if err != nil {
		log.Printf("error while finding workflow after run by ID, err: %v", err)
		return
	}

	isMaxAttempt := wfItem.CurrentAttempt >= wfItem.MaxAttempt
	if isMaxAttempt && !w.isFinalRunStatus(runStatus) {
		wfStatus = workflowdb.WorkflowStatusFailed
	}

	_, err = w.workflowRepository.UpdateStatus(ctx, &UpdateWorkflowStatusInput{
		ID:     wfItem.ID,
		Status: wfStatus,
	})
	if err != nil {
		log.Printf("error while updating status, err: %v", err)
		return
	}

	if slices.Contains(workflowdb.WorkflowFinalStatuses, wfStatus) {
		err := w.workflow.OnFinish(ctx, message)
		if err != nil {
			log.Printf("error while run OnFinish, err: %v", err)
			return
		}
	}
}
