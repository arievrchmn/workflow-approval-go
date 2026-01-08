package response

import (
	"approval-system/internal/model"
	"encoding/json"
	"time"
)

type WorkflowResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type WorkflowStepResponse struct {
	ID         string                 `json:"id"`
	WorkflowID string                 `json:"workflow_id"`
	Level      int                    `json:"level"`
	Actor      string                 `json:"actor"`
	Conditions map[string]interface{} `json:"conditions"`
}

type PaginatedWorkflowResponse struct {
	Items []WorkflowResponse `json:"items"`
	Meta  PaginationMeta     `json:"meta"`
}

func FromWorkflow(w *model.Workflow) *WorkflowResponse {
	return &WorkflowResponse{
		ID:        w.ID,
		Name:      w.Name,
		CreatedAt: w.CreatedAt,
	}
}

func FromWorkflows(workflows []model.Workflow) []WorkflowResponse {
	responses := make([]WorkflowResponse, len(workflows))
	for i, workflow := range workflows {
		responses[i] = *FromWorkflow(&workflow)
	}
	return responses
}

func FromWorkflowStep(step *model.WorkflowStep) *WorkflowStepResponse {
	var conditions map[string]any

	if len(step.Conditions) > 0 {
		if err := json.Unmarshal(step.Conditions, &conditions); err != nil {
			conditions = make(map[string]any)
		}
	}

	return &WorkflowStepResponse{
		ID:         step.ID,
		WorkflowID: step.WorkflowID,
		Level:      step.Level,
		Actor:      step.Actor,
		Conditions: conditions,
	}
}

func FromWorkflowSteps(steps []model.WorkflowStep) []WorkflowStepResponse {
	responses := make([]WorkflowStepResponse, len(steps))
	for i, step := range steps {
		responses[i] = *FromWorkflowStep(&step)
	}
	return responses
}
