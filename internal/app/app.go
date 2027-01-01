package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gopteran/aerie/internal/config"
	"github.com/gopteran/aerie/internal/handlers"
	"github.com/gopteran/aerie/internal/middleware"
	"github.com/gopteran/aerie/internal/services"
)

// App represents the main application
type App struct {
	config   *config.Config
	services *services.Services
	handlers *handlers.Handlers
	router   *gin.Engine
}

// New creates a new application instance
func New(cfg *config.Config) (*App, error) {
	// Initialize services
	services, err := services.New(cfg)
	if err != nil {
		return nil, err
	}

	// Initialize handlers
	handlers := handlers.New(services)

	// Create application
	app := &App{
		config:   cfg,
		services: services,
		handlers: handlers,
	}

	// Setup router
	app.setupRouter()

	return app, nil
}

// Router returns the HTTP router
func (a *App) Router() http.Handler {
	return a.router
}

// setupRouter configures the HTTP router
func (a *App) setupRouter() {
	// Set Gin mode based on environment
	if a.config.Logging.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.Security())

	// Static files
	r.Static("/static", "./public")
	r.StaticFile("/favicon.ico", "./public/favicon.ico")

	// Health check
	r.GET("/health", a.handlers.Health.Check)

	// Template routes (public)
	r.GET("/", a.handlers.Templates.Dashboard)
	r.GET("/login", a.handlers.Templates.Login)

	// API routes
	api := r.Group("/api/v1")
	{
		// Authentication routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", a.handlers.Auth.Login)
			auth.POST("/logout", a.handlers.Auth.Logout)
			auth.POST("/refresh", a.handlers.Auth.Refresh)
			auth.GET("/me", middleware.Auth(a.services.Auth), a.handlers.Auth.Me)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.Auth(a.services.Auth))
		{
			// User management
			users := protected.Group("/users")
			{
				users.GET("", a.handlers.Users.List)
				users.POST("", a.handlers.Users.Create)
				users.GET("/:id", a.handlers.Users.Get)
				users.PUT("/:id", a.handlers.Users.Update)
				users.DELETE("/:id", a.handlers.Users.Delete)
			}

			// System management
			system := protected.Group("/system")
			{
				system.GET("/info", a.handlers.System.Info)
				system.GET("/stats", a.handlers.System.Stats)
				system.POST("/restart", a.handlers.System.Restart)
			}

			// PKI management
			pki := protected.Group("/pki")
			{
				pki.GET("/certificates", a.handlers.PKI.ListCertificates)
				pki.POST("/certificates", a.handlers.PKI.GenerateCertificate)
				pki.DELETE("/certificates/:id", a.handlers.PKI.RevokeCertificate)
				pki.POST("/certificates/:id/renew", a.handlers.PKI.RenewCertificate)
			}

			// Servers on the remora daemon
			servers := protected.Group("/servers")
			{
				servers.GET("", a.handlers.Servers.List)
				servers.POST("", a.handlers.Servers.Create)
				servers.POST("/:uuid/power", a.handlers.Servers.Power)
				servers.GET("/:uuid/logs", a.handlers.Servers.Logs)
			}

			// File management
			files := protected.Group("/files")
			{
				files.GET("", a.handlers.Files.List)
				files.POST("", a.handlers.Files.Upload)
				files.GET("/:id", a.handlers.Files.Download)
				files.DELETE("/:id", a.handlers.Files.Delete)
			}
		}
	}

	// WebSocket endpoint for real-time updates
	r.GET("/ws", middleware.Auth(a.services.Auth), a.handlers.WebSocket.Handle)

	// Catch-all for unknown routes
	r.NoRoute(func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/")
	})

	a.router = r
}

// Close gracefully shuts down the application
func (a *App) Close() error {
	return a.services.Close()
}
