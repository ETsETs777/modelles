package repository

import (
	"database/sql"
	"errors"
	"time"

	"gobot/internal/database"
	"gobot/internal/models"
)

type MonitorRepository struct{}

func NewMonitorRepository() *MonitorRepository {
	return &MonitorRepository{}
}

func (r *MonitorRepository) Create(monitor *models.Monitor) error {
	query := `
		INSERT INTO monitors (user_id, url, name, interval, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := database.DB.QueryRow(
		query, monitor.UserID, monitor.URL, monitor.Name, monitor.Interval, monitor.Status,
	).Scan(&monitor.ID, &monitor.CreatedAt, &monitor.UpdatedAt)

	return err
}

func (r *MonitorRepository) GetByID(id int) (*models.Monitor, error) {
	query := `
		SELECT id, user_id, url, name, interval, status, last_check, next_check, created_at, updated_at
		FROM monitors
		WHERE id = $1
	`

	monitor := &models.Monitor{}
	err := database.DB.QueryRow(query, id).Scan(
		&monitor.ID, &monitor.UserID, &monitor.URL, &monitor.Name,
		&monitor.Interval, &monitor.Status, &monitor.LastCheck, &monitor.NextCheck,
		&monitor.CreatedAt, &monitor.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("monitor not found")
		}
		return nil, err
	}

	return monitor, nil
}

func (r *MonitorRepository) GetByUserID(userID int) ([]*models.Monitor, error) {
	query := `
		SELECT id, user_id, url, name, interval, status, last_check, next_check, created_at, updated_at
		FROM monitors
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := database.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var monitors []*models.Monitor
	for rows.Next() {
		monitor := &models.Monitor{}
		err := rows.Scan(
			&monitor.ID, &monitor.UserID, &monitor.URL, &monitor.Name,
			&monitor.Interval, &monitor.Status, &monitor.LastCheck, &monitor.NextCheck,
			&monitor.CreatedAt, &monitor.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		monitors = append(monitors, monitor)
	}

	return monitors, nil
}

func (r *MonitorRepository) Update(monitor *models.Monitor) error {
	query := `
		UPDATE monitors
		SET url = $1, name = $2, interval = $3, status = $4, 
		    last_check = $5, next_check = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
	`

	_, err := database.DB.Exec(
		query, monitor.URL, monitor.Name, monitor.Interval, monitor.Status,
		monitor.LastCheck, monitor.NextCheck, monitor.ID,
	)
	return err
}

func (r *MonitorRepository) Delete(id int) error {
	query := `DELETE FROM monitors WHERE id = $1`
	_, err := database.DB.Exec(query, id)
	return err
}

func (r *MonitorRepository) CountByUserID(userID int) (int, error) {
	query := `SELECT COUNT(*) FROM monitors WHERE user_id = $1`
	var count int
	err := database.DB.QueryRow(query, userID).Scan(&count)
	return count, err
}

func (r *MonitorRepository) GetMonitorsForCheck() ([]*models.Monitor, error) {
	query := `
		SELECT id, user_id, url, name, interval, status, last_check, next_check, created_at, updated_at
		FROM monitors
		WHERE next_check IS NULL OR next_check <= $1
		ORDER BY next_check ASC NULLS FIRST
	`

	now := time.Now()
	rows, err := database.DB.Query(query, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var monitors []*models.Monitor
	for rows.Next() {
		monitor := &models.Monitor{}
		err := rows.Scan(
			&monitor.ID, &monitor.UserID, &monitor.URL, &monitor.Name,
			&monitor.Interval, &monitor.Status, &monitor.LastCheck, &monitor.NextCheck,
			&monitor.CreatedAt, &monitor.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		monitors = append(monitors, monitor)
	}

	return monitors, nil
}

