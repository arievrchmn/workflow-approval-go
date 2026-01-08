package response

import (
	"approval-system/shared/errors"

	"github.com/gofiber/fiber/v2"
)

// Response represents API response structure
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

// ErrorInfo represents error details in response
type ErrorInfo struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Created(c *fiber.Ctx, message string, data interface{}) error {
	return Success(c, fiber.StatusCreated, message, data)
}

func OK(c *fiber.Ctx, message string, data interface{}) error {
	return Success(c, fiber.StatusOK, message, data)
}

func Error(c *fiber.Ctx, err error) error {
	if appError, ok := err.(*errors.AppError); ok {
		return c.Status(appError.Code).JSON(Response{
			Success: false,
			Error: &ErrorInfo{
				Code:    appError.Code,
				Message: appError.Message,
			},
		})
	}

	return c.Status(fiber.StatusInternalServerError).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    500,
			Message: "internal server error",
		},
	})
}

func ValidationError(c *fiber.Ctx, message string) error {
	return c.Status(fiber.StatusBadRequest).JSON(Response{
		Success: false,
		Error: &ErrorInfo{
			Code:    400,
			Message: message,
		},
	})
}
