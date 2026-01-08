package validation_test

import (
	"approval-system/internal/dto/request"
	"approval-system/internal/validation"
	"approval-system/shared/errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateCreateWorkflow(t *testing.T) {
	tests := []struct {
		name        string
		req         *request.CreateWorkflowRequest
		expectedErr error
	}{
		{"Success", &request.CreateWorkflowRequest{Name: "Purchase Approval"}, nil},
		{"Empty Name", &request.CreateWorkflowRequest{Name: ""}, errors.ErrWorkflowNameRequired},
		{"Whitespace Name", &request.CreateWorkflowRequest{Name: "   "}, errors.ErrWorkflowNameRequired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateCreateWorkflow(tt.req)
			assert.Equal(t, tt.expectedErr, err)
		})
	}
}

func TestValidateCreateWorkflowStep(t *testing.T) {
	minAmt := func(i int64) *int64 { return &i }

	tests := []struct {
		name           string
		req            *request.CreateWorkflowStepRequest
		errContains    string
		expectedAppErr error
	}{
		{
			name: "Success",
			req:  &request.CreateWorkflowStepRequest{Level: 1, Actor: "Manager"},
		},
		{
			name: "Success With Conditions",
			req:  &request.CreateWorkflowStepRequest{Level: 1, Actor: "Manager", Conditions: &request.StepConditionsRequest{MinAmount: minAmt(1000)}},
		},
		{
			name:        "Invalid Level 0",
			req:         &request.CreateWorkflowStepRequest{Level: 0, Actor: "Manager"},
			errContains: "step level must be at least 1",
		},
		{
			name:        "Empty Actor",
			req:         &request.CreateWorkflowStepRequest{Level: 1, Actor: ""},
			errContains: "actor is required",
		},
		{
			name:        "Negative Min Amount",
			req:         &request.CreateWorkflowStepRequest{Level: 1, Actor: "Manager", Conditions: &request.StepConditionsRequest{MinAmount: minAmt(-1)}},
			errContains: "min_amount cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateCreateWorkflowStep(tt.req)
			if tt.errContains != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errContains)
			} else if tt.expectedAppErr != nil {
				assert.Equal(t, tt.expectedAppErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateCreateApprovalRequest(t *testing.T) {
	validUUID := "550e8400-e29b-41d4-a716-446655440000"

	tests := []struct {
		name        string
		req         *request.CreateApprovalRequest
		errContains string
		appErr      error
	}{
		{"Success", &request.CreateApprovalRequest{WorkflowID: validUUID, Amount: 1000}, "", nil},
		{"Empty WorkflowID", &request.CreateApprovalRequest{WorkflowID: "", Amount: 1000}, "workflow_id is required", nil},
		{"Invalid UUID", &request.CreateApprovalRequest{WorkflowID: "not-uuid", Amount: 1000}, "workflow_id must be a valid UUID", nil},
		{"Zero Amount", &request.CreateApprovalRequest{WorkflowID: validUUID, Amount: 0}, "", errors.ErrInvalidAmount},
		{"Negative Amount", &request.CreateApprovalRequest{WorkflowID: validUUID, Amount: -100}, "", errors.ErrInvalidAmount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validation.ValidateCreateApprovalRequest(tt.req)
			if tt.appErr != nil {
				assert.Equal(t, tt.appErr, err)
			} else if tt.errContains != "" {
				assert.Contains(t, err.Error(), tt.errContains)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
