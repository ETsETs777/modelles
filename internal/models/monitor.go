package models

import (
	"time"
)

type Monitor struct {
	ID          int       `json:"id" db:"id"`
	UserID      int       `json:"user_id" db:"user_id"`
	URL         string    `json:"url" db:"url"`
	Name        string    `json:"name" db:"name"`
	Interval    int       `json:"interval" db:"interval"` // интервал в минутах
	Status      string    `json:"status" db:"status"`     // up, down, unknown
	LastCheck   *time.Time `json:"last_check" db:"last_check"`
	NextCheck   *time.Time `json:"next_check" db:"next_check"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type MonitorStatus string

const (
	StatusUp      MonitorStatus = "up"
	StatusDown    MonitorStatus = "down"
	StatusUnknown MonitorStatus = "unknown"
)

