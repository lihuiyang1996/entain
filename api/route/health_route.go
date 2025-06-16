package route

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

// NewHealthRouter HealthCheck returns the service health status
// @Summary Health Check
// @Description Returns OK if the service is running
// @Tags Health
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router /health [get]
func NewHealthRouter(group *gin.RouterGroup) {
	group.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Service is running",
			"time":    time.Now().Format(time.RFC3339),
		})
	})
}
