package workflowhelper

import "context"

type WorkflowDefinition struct {
	Name           string
	Address        *Address
	ScheduleConfig *ScheduleConfig
}

type RunStatus string

const (
	RunStatusSkip      RunStatus = "SKIP"
	RunStatusContinue  RunStatus = "CONTINUE"
	RunStatusFailed    RunStatus = "FAIL"
	RunStatusSucceeded RunStatus = "SUCCESS"
)

type Workflow interface {
	GetDEF() *WorkflowDefinition
	Run(ctx context.Context, payload any) (RunStatus, error)
	OnFinish(ctx context.Context, payload any) error
	Start()
	Stop()
}
