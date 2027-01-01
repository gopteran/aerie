package handlers

import (
	"github.com/gopteran/aerie/internal/services"
)

// Handlers contains all HTTP handlers
type Handlers struct {
	Health    *HealthHandler
	Auth      *AuthHandler
	Users     *UserHandler
	System    *SystemHandler
	PKI       *PKIHandler
	Files     *FileHandler
	WebSocket *WebSocketHandler
	Templates *TemplateHandler
	Servers   *ServerHandler
}

// New creates a new handlers instance
func New(services *services.Services) *Handlers {
	return &Handlers{
		Health:    NewHealthHandler(),
		Auth:      NewAuthHandler(services.Auth),
		Users:     NewUserHandler(services.Users),
		System:    NewSystemHandler(services.System),
		PKI:       NewPKIHandler(services.PKI),
		Files:     NewFileHandler(services.Files),
		WebSocket: NewWebSocketHandler(services.WebSocket),
		Templates: NewTemplateHandler(),
		Servers:   NewServerHandler(services.Servers),
	}
}
