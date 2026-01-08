package request

type CreateApprovalRequest struct {
	WorkflowID string `json:"workflow_id"`
	Amount     int64  `json:"amount"`
}

type ApprovalActionRequest struct {
	ActorID string `json:"actor_id"`
	Comment string `json:"comment,omitempty"`
}
