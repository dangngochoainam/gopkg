package workflowhelper

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/dangngochoainam/gopkg/copyhelper"
	"github.com/dangngochoainam/gopkg/gormhelper"
	"github.com/dangngochoainam/gopkg/workflowhelper/workflowdb"
	"gorm.io/gorm"
)

type WorkflowOutput struct {
	ID             string
	Name           string
	Service        string
	CorrelationID  string
	IsExecuted     bool
	IsFinished     bool
	Status         workflowdb.WorkflowStatus
	CurrentAttempt int
	MaxAttempt     int
	Payload        json.RawMessage
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type CreateWorkflowInput struct {
	Name          string
	Service       string
	CorrelationID string
	MaxAttempt    int
	Payload       json.RawMessage
}

type UpdateWorkflowStatusInput struct {
	ID     string
	Status workflowdb.WorkflowStatus
}

type WorkflowRepository interface {
	gormhelper.Repository[WorkflowRepository]
	CreateWorkflow(ctx context.Context, input *CreateWorkflowInput) (*WorkflowOutput, error)
	FindPendingByName(ctx context.Context, name string) ([]*WorkflowOutput, error)
	FindByID(ctx context.Context, id string) (*WorkflowOutput, error)
	UpdateStatus(ctx context.Context, input *UpdateWorkflowStatusInput) (int64, error)
	UpdateFirstTimeExecute(ctx context.Context, id string) (int64, error)
	IncreaseAttempt(ctx context.Context, id string) (int64, error)
}

type workflowRepository struct {
	db        *gorm.DB
	converter copyhelper.ModelConverter
}

func NewWorkflowRepository(db *gorm.DB, converter copyhelper.ModelConverter) WorkflowRepository {
	return &workflowRepository{db: db, converter: converter}
}

func (r *workflowRepository) WithTx(tx *gorm.DB) WorkflowRepository {
	return &workflowRepository{db: tx, converter: r.converter}
}

func (r *workflowRepository) CreateWorkflow(ctx context.Context, input *CreateWorkflowInput) (*WorkflowOutput, error) {
	record := &workflowdb.Workflow{Status: workflowdb.WorkflowStatusNew}
	r.converter.ToModel(record, input)
	if err := r.db.WithContext(ctx).Create(record).Error; err != nil {
		return nil, err
	}
	out := &WorkflowOutput{}
	r.converter.FromModel(out, record)
	return out, nil
}

func (r *workflowRepository) FindPendingByName(ctx context.Context, name string) ([]*WorkflowOutput, error) {
	var records []workflowdb.Workflow
	if err := r.db.WithContext(ctx).
		Where(&workflowdb.Workflow{Name: name, IsFinished: false}).
		Not(map[string]any{"status": workflowdb.WorkflowFinalStatuses}).
		Find(&records).Error; err != nil {
		return nil, err
	}
	outputs := make([]*WorkflowOutput, len(records))
	for i := range records {
		out := &WorkflowOutput{}
		r.converter.FromModel(out, &records[i])
		outputs[i] = out
	}
	return outputs, nil
}

func (r *workflowRepository) FindByID(ctx context.Context, id string) (*WorkflowOutput, error) {
	var record workflowdb.Workflow
	err := r.db.WithContext(ctx).
		Where(&workflowdb.Workflow{ID: id}).
		First(&record).Error
	if err != nil {
		return nil, err
	}
	out := &WorkflowOutput{}
	r.converter.FromModel(out, &record)
	return out, nil
}

func (r *workflowRepository) UpdateStatus(ctx context.Context, input *UpdateWorkflowStatusInput) (int64, error) {
	updates := map[string]any{
		"status": input.Status,
	}
	if slices.Contains(workflowdb.WorkflowFinalStatuses, input.Status) {
		updates["is_finished"] = true
	}
	result := r.db.WithContext(ctx).
		Model(&workflowdb.Workflow{}).
		Where("id = ?", input.ID).
		Updates(updates)
	return result.RowsAffected, result.Error
}

func (r *workflowRepository) UpdateFirstTimeExecute(ctx context.Context, id string) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&workflowdb.Workflow{}).
		Where("id = ?", id).
		Updates(map[string]any{"is_executed": true, "status": workflowdb.WorkflowStatusProcessing})
	return result.RowsAffected, result.Error
}

func (r *workflowRepository) IncreaseAttempt(ctx context.Context, id string) (int64, error) {
	result := r.db.WithContext(ctx).
		Model(&workflowdb.Workflow{}).
		Where("id = ?", id).
		UpdateColumn("current_attempt", gorm.Expr("current_attempt + 1"))
	return result.RowsAffected, result.Error
}
