package repository

import (
	"approval-system/internal/model"
	"approval-system/shared/errors"
	"context"

	"gorm.io/gorm"
)

type RequestRepository interface {
	Create(ctx context.Context, request *model.Request) error
	FindByID(ctx context.Context, id string) (*model.Request, error)
	UpdateWithVersion(ctx context.Context, request *model.Request) error
	CreateHistory(ctx context.Context, history *model.ApprovalHistory) error
	FindHistoryByRequestID(ctx context.Context, requestID string) ([]model.ApprovalHistory, error)
	WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error
}

type requestRepository struct {
	db *gorm.DB
}

func NewRequestRepository(db *gorm.DB) RequestRepository {
	return &requestRepository{db: db}
}

func (r *requestRepository) Create(ctx context.Context, request *model.Request) error {
	return r.db.WithContext(ctx).Create(request).Error
}

func (r *requestRepository) FindByID(ctx context.Context, id string) (*model.Request, error) {
	var request model.Request
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&request).Error
	if err != nil {
		return nil, err
	}
	return &request, nil
}

func (r *requestRepository) UpdateWithVersion(ctx context.Context, request *model.Request) error {
	currentVersion := request.Version
	request.Version = currentVersion + 1

	result := r.db.WithContext(ctx).
		Model(&model.Request{}).
		Where("id = ? AND version = ?", request.ID, currentVersion).
		Updates(map[string]any{
			"current_step": request.CurrentStep,
			"status":       request.Status,
			"version":      request.Version,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.ErrVersionConflict
	}

	return nil
}

func (r *requestRepository) CreateHistory(ctx context.Context, history *model.ApprovalHistory) error {
	return r.db.WithContext(ctx).Create(history).Error
}

func (r *requestRepository) FindHistoryByRequestID(ctx context.Context, requestID string) ([]model.ApprovalHistory, error) {
	var history []model.ApprovalHistory
	err := r.db.WithContext(ctx).
		Where("request_id = ?", requestID).
		Order("created_at ASC").
		Find(&history).Error
	return history, err
}

func (r *requestRepository) WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return r.db.WithContext(ctx).Transaction(fn)
}
