package repository

import (
	"approval-system/internal/dto/request"
	"approval-system/internal/model"
	"context"

	"gorm.io/gorm"
)

type WorkflowRepository interface {
	Create(ctx context.Context, workflow *model.Workflow) error
	FindByID(ctx context.Context, id string) (*model.Workflow, error)
	FindAll(ctx context.Context, req request.PaginationRequest) ([]model.Workflow, int64, error)
	CreateStep(ctx context.Context, step *model.WorkflowStep) error
	FindStepsByWorkflowID(ctx context.Context, workflowID string) ([]model.WorkflowStep, error)
	FindStepByWorkflowAndLevel(ctx context.Context, workflowID string, level int) (*model.WorkflowStep, error)
}

type workflowRepository struct {
	db *gorm.DB
}

func NewWorkflowRepository(db *gorm.DB) WorkflowRepository {
	return &workflowRepository{db: db}
}

func (r *workflowRepository) Create(ctx context.Context, workflow *model.Workflow) error {
	return r.db.WithContext(ctx).Create(workflow).Error
}

func (r *workflowRepository) FindByID(ctx context.Context, id string) (*model.Workflow, error) {
	var workflow model.Workflow

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&workflow).Error
	if err != nil {
		return nil, err
	}

	return &workflow, nil
}

func (r *workflowRepository) FindAll(ctx context.Context, req request.PaginationRequest) ([]model.Workflow, int64, error) {
	var workflows []model.Workflow
	var totalRows int64

	query := r.db.WithContext(ctx).Model(&model.Workflow{})

	if req.Search != "" {
		searchTerm := "%" + req.Search + "%"
		query = query.Where("name ILIKE ?", searchTerm)
	}

	err := query.Count(&totalRows).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (req.Page - 1) * req.Limit
	err = query.Order("created_at DESC").
		Limit(req.Limit).
		Offset(offset).
		Find(&workflows).Error

	if err != nil {
		return nil, 0, err
	}

	return workflows, totalRows, nil
}

func (r *workflowRepository) CreateStep(ctx context.Context, step *model.WorkflowStep) error {
	return r.db.WithContext(ctx).Create(step).Error
}

func (r *workflowRepository) FindStepsByWorkflowID(ctx context.Context, workflowID string) ([]model.WorkflowStep, error) {
	var steps []model.WorkflowStep

	err := r.db.WithContext(ctx).
		Where("workflow_id", workflowID).
		Order("level ASC").
		Find(&steps).Error

	if err != nil {
		return nil, err
	}

	return steps, nil
}

func (r *workflowRepository) FindStepByWorkflowAndLevel(ctx context.Context, workflowID string, level int) (*model.WorkflowStep, error) {
	var step model.WorkflowStep

	err := r.db.WithContext(ctx).
		Where("workflow_id = ? AND level = ?", workflowID, level).
		First(&step).Error

	if err != nil {
		return nil, err
	}

	return &step, nil
}
