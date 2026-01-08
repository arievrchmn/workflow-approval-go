package response

import (
	"approval-system/internal/model"
	"time"
)

type ApprovalRequestResponse struct {
	ID          string    `json:"id"`
	WorkflowID  string    `json:"workflow_id"`
	CurrentStep int       `json:"current_step"`
	Status      string    `json:"status"`
	Amount      int64     `json:"amount"`
	CreatedAt   time.Time `json:"created_at"`
}

type ApprovalActionResponse struct {
	RequestID   string `json:"request_id"`
	Status      string `json:"status"`
	CurrentStep int    `json:"current_step"`
	Message     string `json:"message"`
}

type ApprovalHistoryResponse struct {
	ID        string    `json:"id"`
	StepLevel int       `json:"step_level"`
	Action    string    `json:"action"`
	ActorID   string    `json:"actor_id"`
	Comment   string    `json:"comment,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func FromApprovalRequest(r *model.Request) *ApprovalRequestResponse {
	return &ApprovalRequestResponse{
		ID:          r.ID,
		WorkflowID:  r.WorkflowID,
		CurrentStep: r.CurrentStep,
		Status:      r.Status,
		Amount:      r.Amount,
		CreatedAt:   r.CreatedAt,
	}
}
