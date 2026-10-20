package controllers

import (
	"net/http"
	"time"

	"accounting-go/internal/database"
	"accounting-go/internal/dto"

	"github.com/gin-gonic/gin"
)

type HealthController struct {
	db *database.Database
}

func NewHealthController(db *database.Database) *HealthController {
	return &HealthController{db: db}
}

type HealthData struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Database  string    `json:"database"`
}

func (h *HealthController) HealthCheck(c *gin.Context) {
	dbStatus := "connected"
	if h.db != nil && h.db.SqlDB != nil {
		if err := h.db.SqlDB.Ping(); err != nil {
			dbStatus = "disconnected"
		}
	} else {
		dbStatus = "uninitialized"
	}

	statusCode := http.StatusOK
	if dbStatus == "disconnected" {
		statusCode = http.StatusServiceUnavailable
	}

	data := HealthData{
		Status:    "ok",
		Timestamp: time.Now(),
		Database:  dbStatus,
	}

	c.JSON(statusCode, dto.Success(data, "Service health check status"))
}
