package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/templates/components"
	"github.com/gopteran/aerie/templates/pages"
)

// TemplateHandler handles template rendering
type TemplateHandler struct{}

// NewTemplateHandler creates a new template handler
func NewTemplateHandler() *TemplateHandler {
	return &TemplateHandler{}
}

// Dashboard renders the dashboard page
func (h *TemplateHandler) Dashboard(c *gin.Context) {
	// TODO: Get user from context
	user := &components.User{
		ID:       "1",
		Username: "admin",
		Email:    "admin@example.com",
		Role:     "administrator",
	}

	// TODO: Get real system stats
	stats := &pages.SystemStats{
		CPUUsage:    45.2,
		MemoryUsage: 67.8,
		DiskUsage:   23.1,
		Connections: 42,
	}

	component := pages.Dashboard(user, stats)
	if err := component.Render(c.Request.Context(), c.Writer); err != nil {
		_ = c.Error(err)
	}
}

// Login renders the login page
func (h *TemplateHandler) Login(c *gin.Context) {
	errorMsg := c.Query("error")
	component := pages.Login(errorMsg)
	if err := component.Render(c.Request.Context(), c.Writer); err != nil {
		_ = c.Error(err)
	}
}
