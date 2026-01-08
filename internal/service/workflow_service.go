package service

import (
	"approval-system/internal/dto/request"
	"approval-system/internal/model"
	"approval-system/internal/repository"
	"approval-system/shared/errors"
	"approval-system/shared/helper"
	"context"
	"encoding/json"

	"gorm.io/gorm"
)

type WorkflowService interface {
	Create(ctx context.Context, req *request.CreateWorkflowRequest) (*model.Workflow, error)
	GetByID(ctx context.Context, id string) (*model.Workflow, error)
	GetAll(ctx context.Context, req request.PaginationRequest) ([]model.Workflow, int64, error)
	CreateStep(ctx context.Context, workflowID string, req *request.CreateWorkflowStepRequest) (*model.WorkflowStep, error)
	GetSteps(ctx context.Context, workflowID string) ([]model.WorkflowStep, error)
}

type workflowService struct {
	workflowRepo repository.WorkflowRepository
}

func NewWorkflowService(workflowRepo repository.WorkflowRepository) WorkflowService {
	return &workflowService{workflowRepo: workflowRepo}
}

func (s *workflowService) Create(ctx context.Context, req *request.CreateWorkflowRequest) (*model.Workflow, error) {
	workflow := &model.Workflow{
		ID:   helper.GetUUIDV7(),
		Name: req.Name,
	}

	if err := s.workflowRepo.Create(ctx, workflow); err != nil {
		return nil, errors.NewInternal(err)
	}

	return workflow, nil
}

func (s *workflowService) GetByID(ctx context.Context, id string) (*model.Workflow, error) {
	workflow, err := s.workflowRepo.FindByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrWorkflowNotFound
		}
		return nil, errors.NewInternal(err)
	}

	return workflow, nil
}

func (s *workflowService) GetAll(ctx context.Context, req request.PaginationRequest) ([]model.Workflow, int64, error) {
	workflows, totalRows, err := s.workflowRepo.FindAll(ctx, req)

	if err != nil {
		return nil, totalRows, errors.NewInternal(err)
	}

	return workflows, totalRows, nil
}

func (s *workflowService) CreateStep(ctx context.Context, workflowID string, req *request.CreateWorkflowStepRequest) (*model.WorkflowStep, error) {
	// Check workflow exists
	_, err := s.workflowRepo.FindByID(ctx, workflowID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrWorkflowNotFound
		}
		return nil, errors.NewInternal(err)
	}

	// Business validation: Step level must be unique for each workflow
	existingStep, err := s.workflowRepo.FindStepByWorkflowAndLevel(ctx, workflowID, req.Level)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, errors.NewInternal(err)
	}

	if existingStep != nil {
		return nil, errors.ErrDuplicateStepLevel
	}

	var conditions json.RawMessage
	if req.Conditions != nil {
		conBytes, err := json.Marshal(req.Conditions)
		if err != nil {
			return nil, errors.NewInternal(err)
		}
		conditions = conBytes
	}

	if conditions == nil {
		return nil, errors.NewBadRequest("conditions is required")
	}

	step := &model.WorkflowStep{
		ID:         helper.GetUUIDV7(),
		WorkflowID: workflowID,
		Level:      req.Level,
		Actor:      req.Actor,
		Conditions: conditions,
	}

	if err := s.workflowRepo.CreateStep(ctx, step); err != nil {
		return nil, errors.NewInternal(err)
	}

	return step, nil
}

func (s *workflowService) GetSteps(ctx context.Context, workflowID string) ([]model.WorkflowStep, error) {
	// Check workflow exists
	_, err := s.workflowRepo.FindByID(ctx, workflowID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrWorkflowNotFound
		}
		return nil, errors.NewInternal(err)
	}

	steps, err := s.workflowRepo.FindStepsByWorkflowID(ctx, workflowID)
	if err != nil {
		return nil, errors.NewInternal(err)
	}

	return steps, nil
}
