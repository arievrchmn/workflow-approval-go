package model

import (
	"encoding/json"
	"time"
)

type IdempotencyKey struct {
	Key            string          `json:"key"`
	Endpoint       string          `json:"endpoint"`
	ResponseStatus int             `json:"response_status"`
	ResponseBody   json.RawMessage `json:"response_body"`
	CreatedAt      time.Time       `json:"created_at"`
}
