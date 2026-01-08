package router

import (
	"approval-system/internal/handler"
	"approval-system/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

type Router struct {
	workflowHandler       *handler.WorkflowHandler
	requestHandler        *handler.RequestHandler
	idempotencyMiddleware *middleware.IdempotencyMiddleware
}

func NewRouter(
	workflowHandler *handler.WorkflowHandler,
	requestHandler *handler.RequestHandler,
	idempotencyMiddleware *middleware.IdempotencyMiddleware,
) *Router {
	return &Router{
		workflowHandler:       workflowHandler,
		requestHandler:        requestHandler,
		idempotencyMiddleware: idempotencyMiddleware,
	}
}

func (r *Router) Setup(app *fiber.App) {
	api := app.Group("/api/v1")

	r.setupWorkflowRoutes(api)
	r.setupRequestRoutes(api)
}

func (r *Router) setupWorkflowRoutes(api fiber.Router) {
	workflows := api.Group("/workflows")

	workflows.Post("/", r.workflowHandler.Create)
	workflows.Get("/", r.workflowHandler.GetAll)
	workflows.Get("/:id", r.workflowHandler.GetByID)

	workflows.Post("/:id/steps", r.workflowHandler.CreateStep)
	workflows.Get("/:id/steps", r.workflowHandler.GetSteps)
}

func (r *Router) setupRequestRoutes(api fiber.Router) {
	requests := api.Group("/requests")

	requests.Post("/", r.requestHandler.Create)
	requests.Get("/:id", r.requestHandler.GetByID)

	requests.Post("/:id/approve", r.idempotencyMiddleware.Handle(), r.requestHandler.Approve)
	requests.Post("/:id/reject", r.idempotencyMiddleware.Handle(), r.requestHandler.Reject)
}
