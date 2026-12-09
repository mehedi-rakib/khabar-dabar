package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/khabar-dabar/mill-api/internal/models"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db        *gorm.DB
	startTime time.Time
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{
		db:        db,
		startTime: time.Now(),
	}
}

// Health godoc
// @Summary Health check
// @Description Check API and database health
// @Tags Health
// @Produce json
// @Success 200 {object} models.HealthCheckResponse
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	status := "ok"
	dbStatus := "connected"

	// Check database connection
	sqlDB, err := h.db.DB()
	if err != nil {
		dbStatus = "disconnected"
		status = "degraded"
	} else {
		if err := sqlDB.Ping(); err != nil {
			dbStatus = "disconnected"
			status = "degraded"
		}
	}

	// Calculate uptime from server start
	uptime := int64(time.Since(h.startTime).Seconds())

	c.JSON(http.StatusOK, models.HealthCheckResponse{
		Status:   status,
		Version:  "1.0.0",
		Database: dbStatus,
		Uptime:   uptime,
	})
}
