package models

import (
	"time"
)

type Alert struct {
	ID        int       `json:"id" db:"id"`
	MonitorID int       `json:"monitor_id" db:"monitor_id"`
	Type      string    `json:"type" db:"type"` // site_down, site_up, ssl_expiring
	Message   string    `json:"message" db:"message"`
	Sent      bool      `json:"sent" db:"sent"`
	SentAt    *time.Time `json:"sent_at" db:"sent_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type AlertType string

const (
	AlertSiteDown   AlertType = "site_down"
	AlertSiteUp     AlertType = "site_up"
	AlertSSLExpiring AlertType = "ssl_expiring"
)

