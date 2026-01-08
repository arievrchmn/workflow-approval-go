package handler

import (
	"approval-system/internal/dto/request"
	dtoRequest "approval-system/internal/dto/request"
	dtoResponse "approval-system/internal/dto/response"
	"approval-system/internal/service"
	"approval-system/internal/validation"
	"approval-system/shared/response"

	"github.com/gofiber/fiber/v2"
)

type RequestHandler struct {
	approvalService service.ApprovalService
}

func NewRequestHandler(approvalService service.ApprovalService) *RequestHandler {
	return &RequestHandler{approvalService: approvalService}
}

// Create godoc
// @Summary Create new approval request
// @Description Create new request that will go through the workflow approval process
// @Tags Requests
// @Accept json
// @Produce json
// @Param request body request.CreateApprovalRequest true "Create approval request"
// @Success 201 {object} response.Response{data=response.ApprovalRequestResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response "Workflow not found"
// @Failure 500 {object} response.Response
// @Router /requests [post]
func (h *RequestHandler) Create(c *fiber.Ctx) error {
	var req dtoRequest.CreateApprovalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "invalid request body")
	}

	if err := validation.ValidateCreateApprovalRequest(&req); err != nil {
		return response.Error(c, err)
	}

	approvalReq, err := h.approvalService.Create(c.Context(), &req)
	if err != nil {
		return response.Error(c, err)
	}

	return response.Created(c, "request created successfully", dtoResponse.FromApprovalRequest(approvalReq))
}

// GetByID godoc
// @Summary Get request by ID
// @Description Get approval request details including current status
// @Tags Requests
// @Produce json
// @Param id path string true "Request ID"
// @Success 200 {object} response.Response{data=response.ApprovalRequestResponse}
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /requests/{id} [get]
func (h *RequestHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := validation.ValidateUUID(id, "id"); err != nil {
		return response.Error(c, err)
	}

	approvalReq, err := h.approvalService.GetByID(c.Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	return response.OK(c, "request retrieved successfully", dtoResponse.FromApprovalRequest(approvalReq))
}

// Approve godoc
// @Summary Approve a request
// @Tags Requests
// @Accept json
// @Produce json
// @Param id path string true "Request ID"
// @Param X-Idempotency-Key header string true "Idempotency Key (UUID)"
// @Param request body request.ApprovalActionRequest true "Approval action"
// @Success 200 {object} response.Response{data=response.ApprovalActionResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response
// @Failure 422 {object} response.Response
// @Router /requests/{id}/approve [post]
func (h *RequestHandler) Approve(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := validation.ValidateUUID(id, "id"); err != nil {
		return response.Error(c, err)
	}

	var req request.ApprovalActionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "invalid request body")
	}

	if err := validation.ValidateApprovalAction(&req); err != nil {
		return response.Error(c, err)
	}

	approvalReq, err := h.approvalService.Approve(c.Context(), id, &req)
	if err != nil {
		return response.Error(c, err)
	}

	actionResponse := &dtoResponse.ApprovalActionResponse{
		RequestID:   approvalReq.ID,
		Status:      approvalReq.Status,
		CurrentStep: approvalReq.CurrentStep,
		Message:     "request approved successfully",
	}

	return response.OK(c, "request approved successfully", actionResponse)
}

// Reject godoc
// @Summary Reject a request
// @Tags Requests
// @Accept json
// @Produce json
// @Param id path string true "Request ID"
// @Param X-Idempotency-Key header string true "Idempotency Key (UUID)"
// @Param request body request.ApprovalActionRequest true "Rejection action"
// @Success 200 {object} response.Response{data=response.ApprovalActionResponse}
// @Failure 400 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 409 {object} response.Response "Conflict - already processed"
// @Failure 422 {object} response.Response
// @Router /requests/{id}/reject [post]
func (h *RequestHandler) Reject(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := validation.ValidateUUID(id, "id"); err != nil {
		return response.Error(c, err)
	}

	var req request.ApprovalActionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ValidationError(c, "invalid request body")
	}

	if err := validation.ValidateApprovalAction(&req); err != nil {
		return response.Error(c, err)
	}

	approvalReq, err := h.approvalService.Reject(c.Context(), id, &req)
	if err != nil {
		return response.Error(c, err)
	}

	actionResponse := &dtoResponse.ApprovalActionResponse{
		RequestID:   approvalReq.ID,
		Status:      approvalReq.Status,
		CurrentStep: approvalReq.CurrentStep,
		Message:     "request rejected successfully",
	}

	return response.OK(c, "request rejected successfully", actionResponse)
}
