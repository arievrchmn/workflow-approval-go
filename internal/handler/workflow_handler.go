package handler

import (
	dtoRequest "approval-system/internal/dto/request"
	dtoResponse "approval-system/internal/dto/response"
	"approval-system/internal/service"
	"approval-system/internal/validation"
	"approval-system/shared/helper"
	"approval-system/shared/response"

	"github.com/gofiber/fiber/v2"
)

type WorkflowHandler struct {
	workflowService service.WorkflowService
}

func NewWorkflowHandler(workflowService service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{workflowService: workflowService}
}

// Create godoc
// @Summary Create new workflow
// @Description Create new workflow with name
// @Tags Workflows
// @Accept json
// @Produce json
// @Param request body request.CreateWorkflowRequest true "Create workflow request"
// @Success 201 {object} response.Response{data=response.WorkflowResponse}
// @Failure 500 {object} response.Response
// @Router /workflows [post]
func (h *WorkflowHandler) Create(c *fiber.Ctx) error {
	var req dtoRequest.CreateWorkflowRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "invalid request body")
	}

	if err := validation.ValidateCreateWorkflow(&req); err != nil {
		return response.Error(c, err)
	}

	workflow, err := h.workflowService.Create(c.Context(), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, "workflow created successfully", dtoResponse.FromWorkflow(workflow))
}

// GetAll godoc
// @Summary Get all workflows
// @Description Get list of workflows with pagination and search
// @Tags Workflows
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Limit per page (default 10)"
// @Param search query string false "Search by name"
// @Success 200 {object} response.Response{data=response.PaginatedWorkflowResponse}
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /workflows [get]
func (h *WorkflowHandler) GetAll(c *fiber.Ctx) error {
	req := dtoRequest.PaginationRequest{}
	if err := c.QueryParser(&req); err != nil {
		return response.Error(c, err)
	}

	req.Normalize()
	if err := helper.ValidateStruct(req); err != "" {
		return response.ValidationError(c, err)
	}

	result, totalRows, err := h.workflowService.GetAll(c.Context(), req)
	if err != nil {
		return response.Error(c, err)
	}

	workflowResponses := dtoResponse.FromWorkflows(result)

	paginate := dtoResponse.NewPaginatedResponse(workflowResponses, totalRows, req.Page, req.Limit)

	return response.OK(c, "workflows retrieved successfully", paginate)
}

// GetByID godoc
// @Summary Get workflow by ID
// @Tags Workflows
// @Produce json
// @Param id path string true "Workflow ID (UUID)"
// @Success 200 {object} response.Response{data=response.WorkflowResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response "Workflow not found"
// @Failure 500 {object} response.Response
// @Router /workflows/{id} [get]
func (h *WorkflowHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := validation.ValidateUUID(id, "id"); err != nil {
		return response.Error(c, err)
	}

	workflow, err := h.workflowService.GetByID(c.Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, "workflow retrieved successfully", dtoResponse.FromWorkflow(workflow))
}

// CreateStep godoc
// @Summary Add step to workflow
// @Tags Workflows
// @Accept json
// @Produce json
// @Param id path string true "Workflow ID"
// @Param request body request.CreateWorkflowStepRequest true "Create step request"
// @Success 201 {object} response.Response{data=response.WorkflowStepResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response "Workflow not found"
// @Failure 500 {object} response.Response
// @Router /workflows/{id}/steps [post]
func (h *WorkflowHandler) CreateStep(c *fiber.Ctx) error {
	workflowID := c.Params("id")
	if err := validation.ValidateUUID(workflowID, "id"); err != nil {
		return response.Error(c, err)
	}

	var req dtoRequest.CreateWorkflowStepRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "invalid request body")
	}

	if err := validation.ValidateCreateWorkflowStep(&req); err != nil {
		return response.Error(c, err)
	}

	step, err := h.workflowService.CreateStep(c.Context(), workflowID, &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, "workflow step created successfully", dtoResponse.FromWorkflowStep(step))
}

// GetSteps godoc
// @Summary Get all steps of a workflow
// @Tags Workflows
// @Produce json
// @Param id path string true "Workflow ID"
// @Success 200 {object} response.Response{data=[]response.WorkflowStepResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response "Workflow not found"
// @Failure 500 {object} response.Response
// @Router /workflows/{id}/steps [get]
func (h *WorkflowHandler) GetSteps(c *fiber.Ctx) error {
	workflowID := c.Params("id")
	if err := validation.ValidateUUID(workflowID, "id"); err != nil {
		return response.Error(c, err)
	}

	steps, err := h.workflowService.GetSteps(c.Context(), workflowID)
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, "workflow steps retrieved successfully", dtoResponse.FromWorkflowSteps(steps))
}
