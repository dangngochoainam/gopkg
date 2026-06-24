package workflowdb

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type WorkflowStatus string

const (
	WorkflowStatusNew        WorkflowStatus = "NEW"
	WorkflowStatusProcessing WorkflowStatus = "PROCESSING"
	WorkflowStatusDone       WorkflowStatus = "DONE"
	WorkflowStatusFailed     WorkflowStatus = "FAILED"
)

var WorkflowFinalStatuses = []WorkflowStatus{WorkflowStatusDone, WorkflowStatusFailed}

type Workflow struct {
	ID             string          `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	Name           string          `gorm:"column:name;not null"`
	Service        string          `gorm:"column:service;not null"`
	CorrelationID  string          `gorm:"column:correlation_id;not null;index"`
	IsExecuted     bool            `gorm:"column:is_executed;not null;default:false"`
	IsFinished     bool            `gorm:"column:is_finished;not null;default:false"`
	Status         WorkflowStatus  `gorm:"column:status;not null;default:'NEW';index"`
	CurrentAttempt int             `gorm:"column:current_attempt;not null;default:0"`
	MaxAttempt     int             `gorm:"column:max_attempt;not null;default:0"`
	Payload        json.RawMessage `gorm:"column:payload;type:jsonb"`

	CreatedAt time.Time      `gorm:"column:created_at;type:timestamptz(3);not null;default:CURRENT_TIMESTAMP;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;type:timestamptz(3);not null;default:CURRENT_TIMESTAMP;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;type:timestamptz(3);index"`
	CreatedBy *string        `gorm:"column:created_by"`
	UpdatedBy *string        `gorm:"column:updated_by"`
}

func (Workflow) TableName() string {
	return "workflows"
}
