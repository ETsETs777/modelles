package models

import (
	"time"
)

type Check struct {
	ID          int       `json:"id" db:"id"`
	MonitorID   int       `json:"monitor_id" db:"monitor_id"`
	StatusCode  *int      `json:"status_code" db:"status_code"`
	ResponseTime int       `json:"response_time" db:"response_time"` // в миллисекундах
	Status      string    `json:"status" db:"status"`                 // up, down
	Error       *string   `json:"error,omitempty" db:"error"`
	CheckedAt   time.Time `json:"checked_at" db:"checked_at"`
}

type CheckStatus string

const (
	CheckStatusUp   CheckStatus = "up"
	CheckStatusDown CheckStatus = "down"
)

