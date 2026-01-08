package model

import "encoding/json"

type WorkflowStep struct {
	ID         string          `json:"id" gorm:"type:uuid;primaryKey"`
	WorkflowID string          `json:"workflow_id" gorm:"type:uuid;not null"`
	Level      int             `json:"level" gorm:"not null"`
	Actor      string          `json:"actor" gorm:"type:varchar(100);not null"`
	Conditions json.RawMessage `json:"conditions,omitempty" gorm:"type:jsonb;default:'{}'"`
}

type StepConditions struct {
	MinAmount *int64 `json:"min_amount,omitempty"`
}

func (WorkflowStep) TableName() string {
	return "workflow_steps"
}
