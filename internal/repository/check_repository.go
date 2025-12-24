package repository

import (
	"database/sql"
	"time"

	"gobot/internal/database"
	"gobot/internal/models"
)

type CheckRepository struct{}

func NewCheckRepository() *CheckRepository {
	return &CheckRepository{}
}

func (r *CheckRepository) Create(check *models.Check) error {
	query := `
		INSERT INTO checks (monitor_id, status_code, response_time, status, error)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, checked_at
	`

	err := database.DB.QueryRow(
		query, check.MonitorID, check.StatusCode, check.ResponseTime, check.Status, check.Error,
	).Scan(&check.ID, &check.CheckedAt)

	return err
}

func (r *CheckRepository) GetByMonitorID(monitorID int, limit int) ([]*models.Check, error) {
	query := `
		SELECT id, monitor_id, status_code, response_time, status, error, checked_at
		FROM checks
		WHERE monitor_id = $1
		ORDER BY checked_at DESC
		LIMIT $2
	`

	rows, err := database.DB.Query(query, monitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var checks []*models.Check
	for rows.Next() {
		check := &models.Check{}
		err := rows.Scan(
			&check.ID, &check.MonitorID, &check.StatusCode, &check.ResponseTime,
			&check.Status, &check.Error, &check.CheckedAt,
		)
		if err != nil {
			return nil, err
		}
		checks = append(checks, check)
	}

	return checks, nil
}

func (r *CheckRepository) GetStatsByMonitorID(monitorID int, since time.Time) (map[string]interface{}, error) {
	query := `
		SELECT 
			COUNT(*) as total_checks,
			COUNT(*) FILTER (WHERE status = 'up') as up_checks,
			COUNT(*) FILTER (WHERE status = 'down') as down_checks,
			AVG(response_time) as avg_response_time,
			MIN(response_time) as min_response_time,
			MAX(response_time) as max_response_time
		FROM checks
		WHERE monitor_id = $1 AND checked_at >= $2
	`

	stats := make(map[string]interface{})
	var totalChecks, upChecks, downChecks int
	var avgResponseTime, minResponseTime, maxResponseTime sql.NullFloat64

	err := database.DB.QueryRow(query, monitorID, since).Scan(
		&totalChecks, &upChecks, &downChecks,
		&avgResponseTime, &minResponseTime, &maxResponseTime,
	)

	if err != nil {
		return nil, err
	}

	stats["total_checks"] = totalChecks
	stats["up_checks"] = upChecks
	stats["down_checks"] = downChecks

	if totalChecks > 0 {
		stats["uptime_percent"] = float64(upChecks) / float64(totalChecks) * 100
	} else {
		stats["uptime_percent"] = 0
	}

	if avgResponseTime.Valid {
		stats["avg_response_time"] = int(avgResponseTime.Float64)
	} else {
		stats["avg_response_time"] = 0
	}

	if minResponseTime.Valid {
		stats["min_response_time"] = int(minResponseTime.Float64)
	} else {
		stats["min_response_time"] = 0
	}

	if maxResponseTime.Valid {
		stats["max_response_time"] = int(maxResponseTime.Float64)
	} else {
		stats["max_response_time"] = 0
	}

	return stats, nil
}

