package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

// SystemHandler handles system management requests
type SystemHandler struct {
	systemService services.SystemService
}

// NewSystemHandler creates a new system handler
func NewSystemHandler(systemService services.SystemService) *SystemHandler {
	return &SystemHandler{
		systemService: systemService,
	}
}

// Info handles system information requests
func (h *SystemHandler) Info(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "System info endpoint - TODO: implement",
	})
}

// Stats handles system statistics requests
func (h *SystemHandler) Stats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "System stats endpoint - TODO: implement",
	})
}

// Restart handles system restart requests
func (h *SystemHandler) Restart(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "System restart endpoint - TODO: implement",
	})
}
