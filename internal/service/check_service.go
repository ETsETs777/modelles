package service

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"time"

	"gobot/internal/config"
	"gobot/internal/models"
	"gobot/internal/repository"
)

type CheckService struct {
	checkRepo   *repository.CheckRepository
	monitorRepo *repository.MonitorRepository
}

func NewCheckService(checkRepo *repository.CheckRepository, monitorRepo *repository.MonitorRepository) *CheckService {
	return &CheckService{
		checkRepo:   checkRepo,
		monitorRepo: monitorRepo,
	}
}

func (s *CheckService) CheckURL(monitorID int, url string) (*models.Check, error) {
	cfg := config.AppConfig.Monitoring

	start := time.Now()

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: cfg.CheckTimeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: false,
			},
		},
	}

	// Make request
	resp, err := client.Get(url)
	responseTime := int(time.Since(start).Milliseconds())

	check := &models.Check{
		MonitorID:   monitorID,
		ResponseTime: responseTime,
		CheckedAt:   time.Now(),
	}

	if err != nil {
		// Site is down
		errorMsg := err.Error()
		check.Status = string(models.CheckStatusDown)
		check.Error = &errorMsg
	} else {
		defer resp.Body.Close()
		statusCode := resp.StatusCode
		check.StatusCode = &statusCode

		// Check if status is OK
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			check.Status = string(models.CheckStatusUp)
		} else {
			check.Status = string(models.CheckStatusDown)
			errorMsg := fmt.Sprintf("HTTP %d", resp.StatusCode)
			check.Error = &errorMsg
		}
	}

	// Save check
	err = s.checkRepo.Create(check)
	if err != nil {
		return nil, err
	}

	// Get monitor to get interval
	monitor, err := s.monitorRepo.GetByID(monitorID)
	if err != nil {
		return check, err
	}

	// Update monitor status
	now := time.Now()
	nextCheck := now.Add(time.Duration(monitor.Interval) * time.Minute)
	monitor.Status = check.Status
	monitor.LastCheck = &check.CheckedAt
	monitor.NextCheck = &nextCheck
	
	err = s.monitorRepo.Update(monitor)

	return check, err
}

func (s *CheckService) CheckSSL(url string) (*models.SSLCertificate, error) {
	// Parse URL to get host
	parsedURL, err := http.ParseRequestURI(url)
	if err != nil {
		return nil, err
	}

	host := parsedURL.Host
	if parsedURL.Port() == "" {
		if parsedURL.Scheme == "https" {
			host += ":443"
		} else {
			return nil, fmt.Errorf("SSL check only for HTTPS URLs")
		}
	}

	// Connect and get certificate
	conn, err := tls.Dial("tcp", host, &tls.Config{
		InsecureSkipVerify: false,
	})
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		return nil, fmt.Errorf("no certificate found")
	}

	cert := state.PeerCertificates[0]

	sslCert := &models.SSLCertificate{
		ExpiresAt:   cert.NotAfter,
		Issuer:      cert.Issuer.String(),
		Subject:     cert.Subject.String(),
		IsValid:     time.Now().Before(cert.NotAfter),
		LastChecked: time.Now(),
	}

	daysUntilExpiry := int(time.Until(cert.NotAfter).Hours() / 24)
	sslCert.DaysUntilExpiry = daysUntilExpiry

	return sslCert, nil
}

