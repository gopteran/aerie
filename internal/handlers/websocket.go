package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	wsService services.WebSocketService
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(wsService services.WebSocketService) *WebSocketHandler {
	return &WebSocketHandler{
		wsService: wsService,
	}
}

// Handle handles WebSocket connection requests
func (h *WebSocketHandler) Handle(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "WebSocket endpoint - TODO: implement",
	})
}
