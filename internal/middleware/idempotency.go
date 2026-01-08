package middleware

import (
	"approval-system/internal/model"
	"approval-system/internal/repository"
	"approval-system/shared/constants"
	"approval-system/shared/response"
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
)

type IdempotencyMiddleware struct {
	repo repository.IdempotencyRepository
	ttl  time.Duration
}

func NewIdempotencyMiddleware(repo repository.IdempotencyRepository, ttl time.Duration) *IdempotencyMiddleware {
	return &IdempotencyMiddleware{
		repo: repo,
		ttl:  ttl,
	}
}

func (m *IdempotencyMiddleware) Handle() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get idempotency key from header
		key := c.Get(constants.IdempotencyKeyHeader)
		if key == "" {
			return c.Next()
		}

		ctx := c.Context()
		endpoint := c.Method() + ":" + c.Path()

		existing, err := m.repo.Get(ctx, key)
		if err != nil {
			return response.Error(c, err)
		}

		// Return cached response
		if existing != nil {
			return c.Status(existing.ResponseStatus).Send(existing.ResponseBody)
		}

		// Try to acquire lock (prevent concurrent processing)
		acquired, err := m.repo.SetNX(ctx, key+":lock", 30*time.Second)
		if err != nil {
			return response.Error(c, err)
		}

		if !acquired {
			// Another request is processing with same key
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"success": false,
				"error": fiber.Map{
					"code":    409,
					"message": "request with this idempotency key is being processed",
				},
			})
		}

		// Ensure lock is released after processing
		defer m.repo.Delete(ctx, key+":lock")

		// Capture response
		err = c.Next()

		// Store response for future duplicate requests
		responseBody := c.Response().Body()
		responseStatus := c.Response().StatusCode()

		idempotencyKey := &model.IdempotencyKey{
			Key:            key,
			Endpoint:       endpoint,
			ResponseStatus: responseStatus,
			ResponseBody:   copyBytes(responseBody),
			CreatedAt:      time.Now(),
		}

		// Save to redis
		_ = m.repo.Set(ctx, idempotencyKey, m.ttl)

		return err
	}
}

func copyBytes(b []byte) json.RawMessage {
	if b == nil {
		return nil
	}
	cp := make([]byte, len(b))
	copy(cp, b)
	return cp
}
