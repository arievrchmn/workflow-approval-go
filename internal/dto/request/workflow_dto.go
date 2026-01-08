package request

type CreateWorkflowRequest struct {
	Name string `json:"name"`
}

type CreateWorkflowStepRequest struct {
	Level      int                    `json:"level"`
	Actor      string                 `json:"actor"`
	Conditions *StepConditionsRequest `json:"conditions"`
}

type StepConditionsRequest struct {
	MinAmount *int64 `json:"min_amount,omitempty"`
}
