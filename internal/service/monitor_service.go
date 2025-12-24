package service

import (
	"errors"
	"time"

	"gobot/internal/config"
	"gobot/internal/models"
	"gobot/internal/repository"
	"gobot/internal/utils"
)

type MonitorService struct {
	monitorRepo *repository.MonitorRepository
	userRepo    *repository.UserRepository
}

func NewMonitorService(monitorRepo *repository.MonitorRepository, userRepo *repository.UserRepository) *MonitorService {
	return &MonitorService{
		monitorRepo: monitorRepo,
		userRepo:    userRepo,
	}
}

func (s *MonitorService) Create(userID int, url, name string, interval int) (*models.Monitor, error) {
	// Validate URL
	normalizedURL := utils.NormalizeURL(url)
	if err := utils.ValidateURL(normalizedURL); err != nil {
		return nil, errors.New("invalid URL")
	}

	// Check subscription limits
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	count, err := s.monitorRepo.CountByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Get plan limits
	cfg := config.AppConfig.Subscription
	var maxMonitors int
	switch user.Plan {
	case "free":
		maxMonitors = cfg.Free.Monitors
	case "basic":
		maxMonitors = cfg.Basic.Monitors
	case "pro":
		maxMonitors = cfg.Pro.Monitors
	default:
		maxMonitors = cfg.Free.Monitors
	}

	if count >= maxMonitors {
		return nil, errors.New("monitor limit reached for your plan")
	}

	// Create monitor
	monitor := &models.Monitor{
		UserID:   userID,
		URL:      normalizedURL,
		Name:     name,
		Interval: interval,
		Status:   string(models.StatusUnknown),
	}

	err = s.monitorRepo.Create(monitor)
	if err != nil {
		return nil, err
	}

	return monitor, nil
}

func (s *MonitorService) GetByID(monitorID, userID int) (*models.Monitor, error) {
	monitor, err := s.monitorRepo.GetByID(monitorID)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if monitor.UserID != userID {
		return nil, errors.New("monitor not found")
	}

	return monitor, nil
}

func (s *MonitorService) GetByUserID(userID int) ([]*models.Monitor, error) {
	return s.monitorRepo.GetByUserID(userID)
}

func (s *MonitorService) Update(monitorID, userID int, url, name string, interval int) (*models.Monitor, error) {
	monitor, err := s.monitorRepo.GetByID(monitorID)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if monitor.UserID != userID {
		return nil, errors.New("monitor not found")
	}

	// Validate URL if changed
	if url != "" {
		normalizedURL := utils.NormalizeURL(url)
		if err := utils.ValidateURL(normalizedURL); err != nil {
			return nil, errors.New("invalid URL")
		}
		monitor.URL = normalizedURL
	}

	if name != "" {
		monitor.Name = name
	}

	if interval > 0 {
		monitor.Interval = interval
	}

	err = s.monitorRepo.Update(monitor)
	if err != nil {
		return nil, err
	}

	return monitor, nil
}

func (s *MonitorService) Delete(monitorID, userID int) error {
	monitor, err := s.monitorRepo.GetByID(monitorID)
	if err != nil {
		return err
	}

	// Check ownership
	if monitor.UserID != userID {
		return errors.New("monitor not found")
	}

	return s.monitorRepo.Delete(monitorID)
}

func (s *MonitorService) UpdateStatus(monitorID int, status string, responseTime int) error {
	monitor, err := s.monitorRepo.GetByID(monitorID)
	if err != nil {
		return err
	}

	now := time.Now()
	monitor.Status = status
	monitor.LastCheck = &now

	// Calculate next check
	nextCheck := now.Add(time.Duration(monitor.Interval) * time.Minute)
	monitor.NextCheck = &nextCheck

	return s.monitorRepo.Update(monitor)
}

