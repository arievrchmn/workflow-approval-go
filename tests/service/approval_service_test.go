package service_test

import (
	"approval-system/internal/dto/request"
	"approval-system/internal/model"
	"approval-system/internal/service"
	"approval-system/shared/constants"
	"approval-system/shared/errors"
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

func TestApprovalService_Approve(t *testing.T) {
	ctx := context.Background()

	type testCase struct {
		name           string
		requestID      string
		setupMocks     func(mReq *MockRequestRepository, mWF *MockWorkflowRepository)
		expectedStatus string
		expectedStep   int
		expectedErr    error
	}

	testCases := []testCase{
		{
			name:      "Success - Move to Next Step",
			requestID: "req-1",
			setupMocks: func(mReq *MockRequestRepository, mWF *MockWorkflowRepository) {
				reqData := &model.Request{ID: "req-1", WorkflowID: "wf-1", CurrentStep: 1, Status: constants.StatusPending, Version: 1}
				step1 := &model.WorkflowStep{ID: "s1", Level: 1}
				step2 := &model.WorkflowStep{ID: "s2", Level: 2}

				mReq.On("WithTransaction", ctx, mock.Anything).Return(nil)
				mReq.On("FindByID", ctx, "req-1").Return(reqData, nil)
				mWF.On("FindStepByWorkflowAndLevel", ctx, "wf-1", 1).Return(step1, nil)
				mWF.On("FindStepByWorkflowAndLevel", ctx, "wf-1", 2).Return(step2, nil)
				mReq.On("UpdateWithVersion", ctx, mock.Anything).Return(nil)
				mReq.On("CreateHistory", ctx, mock.Anything).Return(nil)
			},
			expectedStatus: constants.StatusPending,
			expectedStep:   2,
			expectedErr:    nil,
		},
		{
			name:      "Success - Final Approval",
			requestID: "req-final",
			setupMocks: func(mReq *MockRequestRepository, mWF *MockWorkflowRepository) {
				reqData := &model.Request{ID: "req-final", WorkflowID: "wf-1", CurrentStep: 2, Status: constants.StatusPending}
				mReq.On("WithTransaction", ctx, mock.Anything).Return(nil)
				mReq.On("FindByID", ctx, "req-final").Return(reqData, nil)
				mWF.On("FindStepByWorkflowAndLevel", ctx, "wf-1", 2).Return(&model.WorkflowStep{Level: 2}, nil)
				mWF.On("FindStepByWorkflowAndLevel", ctx, "wf-1", 3).Return(nil, gorm.ErrRecordNotFound)
				mReq.On("UpdateWithVersion", ctx, mock.Anything).Return(nil)
				mReq.On("CreateHistory", ctx, mock.Anything).Return(nil)
			},
			expectedStatus: constants.StatusApproved,
			expectedStep:   2,
			expectedErr:    nil,
		},
		{
			name:      "Error - Already Processed",
			requestID: "req-done",
			setupMocks: func(mReq *MockRequestRepository, mWF *MockWorkflowRepository) {
				reqData := &model.Request{ID: "req-done", Status: constants.StatusApproved}
				mReq.On("WithTransaction", ctx, mock.Anything).Return(nil)
				mReq.On("FindByID", ctx, "req-done").Return(reqData, nil)
			},
			expectedErr: errors.ErrRequestAlreadyProcessed,
		},
		{
			name:      "Error - Version Conflict",
			requestID: "req-conflict",
			setupMocks: func(mReq *MockRequestRepository, mWF *MockWorkflowRepository) {
				reqData := &model.Request{ID: "req-conflict", WorkflowID: "wf-1", CurrentStep: 1, Status: constants.StatusPending}
				mReq.On("WithTransaction", ctx, mock.Anything).Return(nil)
				mReq.On("FindByID", ctx, "req-conflict").Return(reqData, nil)
				mWF.On("FindStepByWorkflowAndLevel", ctx, "wf-1", 1).Return(&model.WorkflowStep{Level: 1}, nil)
				mWF.On("FindStepByWorkflowAndLevel", ctx, "wf-1", 2).Return(nil, gorm.ErrRecordNotFound)
				mReq.On("UpdateWithVersion", ctx, mock.Anything).Return(errors.ErrVersionConflict)
			},
			expectedErr: errors.ErrVersionConflict,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Initialize
			mReq := new(MockRequestRepository)
			mWF := new(MockWorkflowRepository)
			svc := service.NewApprovalService(mReq, mWF)

			tc.setupMocks(mReq, mWF)

			actionReq := &request.ApprovalActionRequest{ActorID: "actor-1", Comment: "Test"}
			result, err := svc.Approve(ctx, tc.requestID, actionReq)

			// Assertions
			if tc.expectedErr != nil {
				assert.ErrorIs(t, err, tc.expectedErr)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tc.expectedStatus, result.Status)
				assert.Equal(t, tc.expectedStep, result.CurrentStep)
			}

			mReq.AssertExpectations(t)
			mWF.AssertExpectations(t)
		})
	}
}
