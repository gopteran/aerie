package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/services"
)

// FileHandler handles file management requests
type FileHandler struct {
	fileService services.FileService
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileService services.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

// List handles file listing requests
func (h *FileHandler) List(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "File list endpoint - TODO: implement",
	})
}

// Upload handles file upload requests
func (h *FileHandler) Upload(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "File upload endpoint - TODO: implement",
	})
}

// Download handles file download requests
func (h *FileHandler) Download(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "File download endpoint - TODO: implement",
		"id":      id,
	})
}

// Delete handles file deletion requests
func (h *FileHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"message": "File delete endpoint - TODO: implement",
		"id":      id,
	})
}
