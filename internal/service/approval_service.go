package service

import (
	"approval-system/internal/dto/request"
	"approval-system/internal/model"
	"approval-system/internal/repository"
	"approval-system/shared/constants"
	"approval-system/shared/errors"
	"approval-system/shared/helper"
	"context"
	"encoding/json"

	"gorm.io/gorm"
)

type ApprovalService interface {
	Create(ctx context.Context, req *request.CreateApprovalRequest) (*model.Request, error)
	GetByID(ctx context.Context, id string) (*model.Request, error)
	Approve(ctx context.Context, requestID string, req *request.ApprovalActionRequest) (*model.Request, error)
	Reject(ctx context.Context, requestID string, req *request.ApprovalActionRequest) (*model.Request, error)
}

type approvalService struct {
	requestRepo  repository.RequestRepository
	workflowRepo repository.WorkflowRepository
}

func NewApprovalService(
	requestRepo repository.RequestRepository,
	workflowRepo repository.WorkflowRepository,
) ApprovalService {
	return &approvalService{
		requestRepo:  requestRepo,
		workflowRepo: workflowRepo,
	}
}

func (s *approvalService) Create(ctx context.Context, req *request.CreateApprovalRequest) (*model.Request, error) {
	_, err := s.workflowRepo.FindByID(ctx, req.WorkflowID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrWorkflowNotFound
		}
		return nil, errors.NewInternal(err)
	}

	// Check if workflow has steps
	steps, err := s.workflowRepo.FindStepsByWorkflowID(ctx, req.WorkflowID)
	if err != nil {
		return nil, errors.NewInternal(err)
	}
	if len(steps) == 0 {
		return nil, errors.ErrNoWorkflowSteps
	}

	approvalRequest := &model.Request{
		ID:          helper.GetUUIDV7(),
		WorkflowID:  req.WorkflowID,
		CurrentStep: 1,
		Status:      constants.StatusPending,
		Amount:      req.Amount,
		Version:     1,
	}

	if err := s.requestRepo.Create(ctx, approvalRequest); err != nil {
		return nil, errors.NewInternal(err)
	}

	return approvalRequest, nil
}

func (s *approvalService) GetByID(ctx context.Context, id string) (*model.Request, error) {
	req, err := s.requestRepo.FindByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrRequestNotFound
		}
		return nil, errors.NewInternal(err)
	}

	return req, nil
}

func (s *approvalService) Approve(ctx context.Context, requestID string, req *request.ApprovalActionRequest) (*model.Request, error) {
	var result *model.Request

	err := s.requestRepo.WithTransaction(ctx, func(tx *gorm.DB) error {
		// Check request exists
		approvalReq, err := s.requestRepo.FindByID(ctx, requestID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return errors.ErrRequestNotFound
			}
			return errors.NewInternal(err)
		}

		// Business validation: must be pending
		if !approvalReq.IsPending() {
			return errors.ErrRequestAlreadyProcessed
		}

		// Get current step
		currentStep, err := s.workflowRepo.FindStepByWorkflowAndLevel(ctx, approvalReq.WorkflowID, approvalReq.CurrentStep)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return errors.ErrWorkflowStepNotFound
			}
			return errors.NewInternal(err)
		}

		// Check conditions
		meetsCondition, err := s.checkStepConditions(currentStep, approvalReq.Amount)
		if err != nil {
			return errors.NewInternal(err)
		}

		if meetsCondition {
			nextStep, err := s.workflowRepo.FindStepByWorkflowAndLevel(ctx, approvalReq.WorkflowID, approvalReq.CurrentStep+1)
			if err != nil && err != gorm.ErrRecordNotFound {
				return errors.NewInternal(err)
			}

			if nextStep != nil {
				// Move to next step
				approvalReq.CurrentStep = nextStep.Level
			} else {
				// No more steps, mark as approved
				approvalReq.Status = constants.StatusApproved
			}
		} else {
			// Condition not met, mark as approved at current level
			approvalReq.Status = constants.StatusApproved
		}

		if err := s.requestRepo.UpdateWithVersion(ctx, approvalReq); err != nil {
			return err
		}

		// Create approval history
		history := &model.ApprovalHistory{
			ID:        helper.GetUUIDV7(),
			RequestID: requestID,
			StepLevel: currentStep.Level,
			Action:    constants.ActionApprove,
			ActorID:   req.ActorID,
			Comment:   req.Comment,
		}

		if err := s.requestRepo.CreateHistory(ctx, history); err != nil {
			return errors.NewInternal(err)
		}

		result = approvalReq

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *approvalService) Reject(ctx context.Context, requestID string, req *request.ApprovalActionRequest) (*model.Request, error) {
	var result *model.Request

	err := s.requestRepo.WithTransaction(ctx, func(tx *gorm.DB) error {
		// Check request exists
		approvalReq, err := s.requestRepo.FindByID(ctx, requestID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return errors.ErrRequestNotFound
			}
			return errors.NewInternal(err)
		}

		// Business validation: must be pending
		if !approvalReq.IsPending() {
			return errors.ErrRequestAlreadyProcessed
		}

		// Get current step
		currentStep, err := s.workflowRepo.FindStepByWorkflowAndLevel(ctx, approvalReq.WorkflowID, approvalReq.CurrentStep)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return errors.ErrWorkflowStepNotFound
			}
			return errors.NewInternal(err)
		}

		// Mark as rejected
		approvalReq.Status = constants.StatusRejected

		if err := s.requestRepo.UpdateWithVersion(ctx, approvalReq); err != nil {
			return err
		}

		// Create approval history
		history := &model.ApprovalHistory{
			ID:        helper.GetUUIDV7(),
			RequestID: requestID,
			StepLevel: currentStep.Level,
			Action:    constants.ActionReject,
			ActorID:   req.ActorID,
			Comment:   req.Comment,
		}

		if err := s.requestRepo.CreateHistory(ctx, history); err != nil {
			return errors.NewInternal(err)
		}

		result = approvalReq
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (s *approvalService) checkStepConditions(step *model.WorkflowStep, amount int64) (bool, error) {
	if len(step.Conditions) == 0 {
		return true, nil
	}

	var conditions model.StepConditions
	if err := json.Unmarshal(step.Conditions, &conditions); err != nil {
		return false, err
	}

	if conditions.MinAmount == nil {
		return true, nil
	}

	return amount >= *conditions.MinAmount, nil
}
