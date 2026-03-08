package handlers

import (
	"net/http"
	"order-processing-system/internal/models"
	"time"

	"github.com/gin-gonic/gin"
)

func HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.SuccessResponse{
		Data: map[string]interface{}{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		},
		Message: "Service is healthy",
		Code:    http.StatusOK,
		Time:    getCurrentTime(),
	})
}

func getCurrentTime() time.Time {
	return time.Now()
}