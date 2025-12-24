package worker

import (
	"context"
	"sync"
	"time"

	"gobot/internal/config"
	"gobot/internal/logger"
	"gobot/internal/models"
	"gobot/internal/repository"
	"gobot/internal/service"
)

type Scheduler struct {
	monitorRepo *repository.MonitorRepository
	checkService *service.CheckService
	stopChan    chan struct{}
	wg          sync.WaitGroup
}

func NewScheduler(monitorRepo *repository.MonitorRepository, checkService *service.CheckService) *Scheduler {
	return &Scheduler{
		monitorRepo:  monitorRepo,
		checkService: checkService,
		stopChan:     make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	logger.Log.Info("Starting scheduler...")

	cfg := config.AppConfig.Monitoring
	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds for monitors to check
	defer ticker.Stop()

	// Worker pool
	workerPool := make(chan struct{}, cfg.MaxWorkers)

	for {
		select {
		case <-s.stopChan:
			logger.Log.Info("Stopping scheduler...")
			return
		case <-ticker.C:
			s.checkMonitors(workerPool)
		}
	}
}

func (s *Scheduler) checkMonitors(workerPool chan struct{}) {
	monitors, err := s.monitorRepo.GetMonitorsForCheck()
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get monitors for check")
		return
	}

	logger.Log.WithField("count", len(monitors)).Info("Checking monitors")

	for _, monitor := range monitors {
		// Acquire worker
		workerPool <- struct{}{}

		s.wg.Add(1)
		go func(m *models.Monitor) {
			defer s.wg.Done()
			defer func() { <-workerPool }()

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			s.checkMonitor(ctx, m)
		}(monitor)
	}
}

func (s *Scheduler) checkMonitor(ctx context.Context, monitor *models.Monitor) {
	logger.Log.WithFields(map[string]interface{}{
		"monitor_id": monitor.ID,
		"url":        monitor.URL,
	}).Info("Checking monitor")

	check, err := s.checkService.CheckURL(monitor.ID, monitor.URL)
	if err != nil {
		logger.Log.WithError(err).WithField("monitor_id", monitor.ID).Error("Failed to check monitor")
		return
	}

	// Update monitor status
	err = s.monitorRepo.Update(&models.Monitor{
		ID:        monitor.ID,
		Status:    check.Status,
		LastCheck: &check.CheckedAt,
		NextCheck: func() *time.Time {
			next := check.CheckedAt.Add(time.Duration(monitor.Interval) * time.Minute)
			return &next
		}(),
	})

	if err != nil {
		logger.Log.WithError(err).WithField("monitor_id", monitor.ID).Error("Failed to update monitor")
	}

	logger.Log.WithFields(map[string]interface{}{
		"monitor_id":    monitor.ID,
		"status":        check.Status,
		"response_time": check.ResponseTime,
	}).Info("Monitor checked")
}

func (s *Scheduler) Stop() {
	close(s.stopChan)
	s.wg.Wait()
	logger.Log.Info("Scheduler stopped")
}

