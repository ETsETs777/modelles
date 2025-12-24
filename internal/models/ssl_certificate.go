package models

import (
	"time"
)

type SSLCertificate struct {
	ID          int       `json:"id" db:"id"`
	MonitorID   int       `json:"monitor_id" db:"monitor_id"`
	ExpiresAt   time.Time `json:"expires_at" db:"expires_at"`
	Issuer      string    `json:"issuer" db:"issuer"`
	Subject     string    `json:"subject" db:"subject"`
	IsValid     bool      `json:"is_valid" db:"is_valid"`
	DaysUntilExpiry int   `json:"days_until_expiry" db:"-"`
	LastChecked time.Time `json:"last_checked" db:"last_checked"`
}

