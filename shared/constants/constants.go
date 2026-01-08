package constants

// Request status
const (
	StatusPending  = "PENDING"
	StatusApproved = "APPROVED"
	StatusRejected = "REJECTED"
)

// Approval action
const (
	ActionApprove = "APPROVED"
	ActionReject  = "REJECTED"
)

// Idempotency
const (
	IdempotencyKeyHeader = "X-Idempotency-Key"
	IdempotencyKeyTTL    = 24 * 60 * 60
)

// Pagination
const (
	DefaultPage     = 1
	DefaultPageSize = 10
	MaxPageSize     = 100
)
