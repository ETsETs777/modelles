package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gobot/internal/repository"
	"gobot/internal/service"
)

type CheckHandler struct {
	checkRepo   *repository.CheckRepository
	monitorService *service.MonitorService
}

func NewCheckHandler(checkRepo *repository.CheckRepository, monitorService *service.MonitorService) *CheckHandler {
	return &CheckHandler{
		checkRepo:      checkRepo,
		monitorService: monitorService,
	}
}

func (h *CheckHandler) GetHistory(c *gin.Context) {
	userID := c.GetInt("user_id")
	monitorID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid monitor id"})
		return
	}

	// Verify ownership
	_, err = h.monitorService.GetByID(monitorID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "monitor not found"})
		return
	}

	limit := 100
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 1000 {
			limit = l
		}
	}

	checks, err := h.checkRepo.GetByMonitorID(monitorID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, checks)
}

func (h *CheckHandler) GetStats(c *gin.Context) {
	userID := c.GetInt("user_id")
	monitorID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid monitor id"})
		return
	}

	// Verify ownership
	_, err = h.monitorService.GetByID(monitorID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "monitor not found"})
		return
	}

	// Default to last 30 days
	since := time.Now().AddDate(0, 0, -30)
	if sinceStr := c.Query("since"); sinceStr != "" {
		if t, err := time.Parse("2006-01-02", sinceStr); err == nil {
			since = t
		}
	}

	stats, err := h.checkRepo.GetStatsByMonitorID(monitorID, since)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

