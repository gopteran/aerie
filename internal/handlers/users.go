package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

// UserHandler handles user management requests
type UserHandler struct {
	userService services.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// List handles user listing requests
func (h *UserHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "User list endpoint - TODO: implement",
	})
}

// Create handles user creation requests
func (h *UserHandler) Create(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "User create endpoint - TODO: implement",
	})
}

// Get handles user retrieval requests
func (h *UserHandler) Get(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "User get endpoint - TODO: implement",
		"id":      id,
	})
}

// Update handles user update requests
func (h *UserHandler) Update(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "User update endpoint - TODO: implement",
		"id":      id,
	})
}

// Delete handles user deletion requests
func (h *UserHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "User delete endpoint - TODO: implement",
		"id":      id,
	})
}
