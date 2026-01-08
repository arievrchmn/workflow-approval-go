package service_test

import (
	"approval-system/internal/dto/request"
	"approval-system/internal/model"
	"context"

	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockRequestRepository struct {
	mock.Mock
}

func (m *MockRequestRepository) Create(ctx context.Context, req *model.Request) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockRequestRepository) FindByID(ctx context.Context, id string) (*model.Request, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Request), args.Error(1)
}

func (m *MockRequestRepository) UpdateWithVersion(ctx context.Context, req *model.Request) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockRequestRepository) CreateHistory(ctx context.Context, history *model.ApprovalHistory) error {
	args := m.Called(ctx, history)
	return args.Error(0)
}

func (m *MockRequestRepository) FindHistoryByRequestID(ctx context.Context, requestID string) ([]model.ApprovalHistory, error) {
	args := m.Called(ctx, requestID)
	return args.Get(0).([]model.ApprovalHistory), args.Error(1)
}

func (m *MockRequestRepository) WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	args := m.Called(ctx, mock.AnythingOfType("func(*gorm.DB) error"))
	if fn != nil {
		return fn(nil)
	}
	return args.Error(0)
}

type MockWorkflowRepository struct {
	mock.Mock
}

func (m *MockWorkflowRepository) Create(ctx context.Context, workflow *model.Workflow) error {
	args := m.Called(ctx, workflow)
	return args.Error(0)
}

func (m *MockWorkflowRepository) FindByID(ctx context.Context, id string) (*model.Workflow, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Workflow), args.Error(1)
}

func (m *MockWorkflowRepository) FindAll(ctx context.Context, req request.PaginationRequest) ([]model.Workflow, int64, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.Workflow), 0, args.Error(1)
}

func (m *MockWorkflowRepository) CreateStep(ctx context.Context, step *model.WorkflowStep) error {
	args := m.Called(ctx, step)
	return args.Error(0)
}

func (m *MockWorkflowRepository) FindStepsByWorkflowID(ctx context.Context, workflowID string) ([]model.WorkflowStep, error) {
	args := m.Called(ctx, workflowID)
	return args.Get(0).([]model.WorkflowStep), args.Error(1)
}

func (m *MockWorkflowRepository) FindStepByWorkflowAndLevel(ctx context.Context, workflowID string, level int) (*model.WorkflowStep, error) {
	args := m.Called(ctx, workflowID, level)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.WorkflowStep), args.Error(1)
}
