package validation

import (
	"approval-system/internal/dto/request"
	"approval-system/shared/errors"
	"strings"

	"github.com/google/uuid"
)

func ValidateCreateWorkflow(req *request.CreateWorkflowRequest) error {
	if strings.TrimSpace(req.Name) == "" {
		return errors.ErrWorkflowNameRequired
	}
	return nil
}

func ValidateCreateWorkflowStep(req *request.CreateWorkflowStepRequest) error {
	if req.Level < 1 {
		return errors.NewBadRequest("step level must be at least 1")
	}

	if strings.TrimSpace(req.Actor) == "" {
		return errors.NewBadRequest("actor is required")
	}

	if req.Conditions != nil && req.Conditions.MinAmount != nil {
		if *req.Conditions.MinAmount < 0 {
			return errors.NewBadRequest("min_amount cannot be negative")
		}
	}

	return nil
}

func ValidateCreateApprovalRequest(req *request.CreateApprovalRequest) error {
	if strings.TrimSpace(req.WorkflowID) == "" {
		return errors.NewBadRequest("workflow_id is required")
	}

	if !isValidUUID(req.WorkflowID) {
		return errors.NewBadRequest("workflow_id must be a valid UUID")
	}

	if req.Amount <= 0 {
		return errors.ErrInvalidAmount
	}

	return nil
}

func ValidateApprovalAction(req *request.ApprovalActionRequest) error {
	if strings.TrimSpace(req.ActorID) == "" {
		return errors.NewBadRequest("actor_id is required")
	}

	if !isValidUUID(req.ActorID) {
		return errors.NewBadRequest("actor_id must be a valid UUID")
	}

	return nil
}

func ValidateUUID(id string, fieldName string) error {
	if strings.TrimSpace(id) == "" {
		return errors.NewBadRequest(fieldName + " is required")
	}

	if !isValidUUID(id) {
		return errors.NewBadRequest(fieldName + " must be a valid UUID")
	}

	return nil
}

func isValidUUID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}
