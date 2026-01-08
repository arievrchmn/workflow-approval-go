package model

import "time"

type ApprovalHistory struct {
	ID        string    `json:"id" gorm:"type:uuid;primaryKey"`
	RequestID string    `json:"request_id" gorm:"type:uuid;not null"`
	StepLevel int       `json:"step_level" gorm:"not null"`
	Action    string    `json:"action" gorm:"type:varchar(50);not null"`
	ActorID   string    `json:"actor_id" gorm:"type:uuid;not null"`
	Comment   string    `json:"comment,omitempty" gorm:"type:text"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (ApprovalHistory) TableName() string {
	return "approval_history"
}
