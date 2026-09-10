package workflowhelper

import (
	"context"
	"log"

	"github.com/dangngochoainam/gopkg/rabbitmqhelper"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/robfig/cron/v3"
)

type ScheduleConfig struct {
	Crontab string
}

type distributor struct {
	def                *WorkflowDefinition
	cron               *cron.Cron
	workflowRepository WorkflowRepository
	connection         *amqp.Connection
	workflowHelper     WorkflowHelper
	publisher          rabbitmqhelper.Publisher
}

type Distributor interface {
	Start()
}

func NewDistributor(connection *amqp.Connection,
	def *WorkflowDefinition,
	workflowRepository WorkflowRepository,
	workflowHelper WorkflowHelper,
	publisher rabbitmqhelper.Publisher,
) Distributor {
	return &distributor{def: def,
		cron:               cron.New(),
		workflowRepository: workflowRepository,
		connection:         connection,
		workflowHelper:     workflowHelper,
		publisher:          publisher,
	}
}

func (d *distributor) Start() {
	_, err := d.cron.AddFunc(d.def.ScheduleConfig.Crontab, d.distributeWorkflowItems)
	if err != nil {
		log.Panicf("error while start workflow, err: %v", err)
	}
	d.cron.Start()
}

func (d *distributor) distributeWorkflowItems() {
	workflows, err := d.workflowRepository.FindPendingByName(context.Background(), d.def.Name)
	if err != nil {
		log.Printf("error while find pending workflow, err: %v", err)
		return
	}
	log.Println("get pending workflow items with name: ", d.def.Name, " - count: ", len(workflows))

	for _, wf := range workflows {
		d.distributeWorkflow(wf)
	}
}

func (d *distributor) distributeWorkflow(wf *WorkflowOutput) {
	ctx := context.Background()
	err := d.workflowHelper.TriggerWorkflow(ctx, d.def, wf)
	if err != nil {
		log.Printf("error while trigger workflow, err: %v", err)
		return
	}
}
