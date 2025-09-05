package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authService services.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService services.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Login handles login requests
func (h *AuthHandler) Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Implement login logic
	c.JSON(http.StatusOK, gin.H{
		"message":  "Login endpoint - TODO: implement",
		"username": req.Username,
	})
}

// Logout handles logout requests
func (h *AuthHandler) Logout(c *gin.Context) {
	// TODO: Implement logout logic
	c.JSON(http.StatusOK, gin.H{
		"message": "Logout successful",
	})
}

// Refresh handles token refresh requests
func (h *AuthHandler) Refresh(c *gin.Context) {
	// TODO: Implement token refresh logic
	c.JSON(http.StatusOK, gin.H{
		"message": "Token refresh endpoint - TODO: implement",
	})
}

// Me returns current user information
func (h *AuthHandler) Me(c *gin.Context) {
	// TODO: Get user from context (set by auth middleware)
	c.JSON(http.StatusOK, gin.H{
		"message": "Current user endpoint - TODO: implement",
	})
}
