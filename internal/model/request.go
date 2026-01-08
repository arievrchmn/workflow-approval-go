package model

import (
	"time"

	"approval-system/shared/constants"
)

type Request struct {
	ID          string    `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID  string    `json:"workflow_id" gorm:"type:uuid;not null"`
	CurrentStep int       `json:"current_step" gorm:"not null;default:1"`
	Status      string    `json:"status" gorm:"type:varchar(50);not null;default:'PENDING'"`
	Amount      int64     `json:"amount" gorm:"not null"`
	Version     int       `json:"version" gorm:"not null;default:1"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Request) TableName() string {
	return "requests"
}

// IsPending checks if request is still pending
func (r *Request) IsPending() bool {
	return r.Status == constants.StatusPending
}
