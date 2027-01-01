package services

import (
	"time"

	"github.com/gopteran/aerie/internal/config"
)

// Services contains all application services
type Services struct {
	Auth      AuthService
	Users     UserService
	System    SystemService
	PKI       PKIService
	Files     FileService
	WebSocket WebSocketService
	// Servers is nil when no remora daemon is configured.
	Servers ServerService
}

// New creates a new services instance
func New(cfg *config.Config) (*Services, error) {
	// TODO: Initialize database connection
	// TODO: Initialize Redis connection
	// TODO: Initialize other dependencies

	services := &Services{
		// TODO: Initialize services with dependencies
	}

	if cfg.Remora.BaseURL != "" {
		client, err := NewRemoraClient(cfg.Remora.BaseURL, cfg.Remora.Token, time.Duration(cfg.Remora.Timeout)*time.Second)
		if err != nil {
			return nil, err
		}
		services.Servers = client
	}

	return services, nil
}

// Close gracefully shuts down all services
func (s *Services) Close() error {
	// TODO: Close database connections
	// TODO: Close Redis connections
	// TODO: Close other resources
	return nil
}

// Service interfaces (to be implemented)

type AuthService interface {
	Login(username, password string) (string, error)
	ValidateToken(token string) (*User, error)
	RefreshToken(token string) (string, error)
}

type UserService interface {
	GetByID(id string) (*User, error)
	GetByUsername(username string) (*User, error)
	Create(user *User) error
	Update(user *User) error
	Delete(id string) error
	List(limit, offset int) ([]*User, error)
}

type SystemService interface {
	GetInfo() (*SystemInfo, error)
	GetStats() (*SystemStats, error)
	Restart() error
}

type PKIService interface {
	GenerateCertificate(req *CertificateRequest) (*Certificate, error)
	RevokeCertificate(id string) error
	RenewCertificate(id string) (*Certificate, error)
	ListCertificates() ([]*Certificate, error)
}

type FileService interface {
	Upload(filename string, data []byte) (*File, error)
	Download(id string) (*File, error)
	Delete(id string) error
	List(path string) ([]*File, error)
}

type WebSocketService interface {
	Broadcast(message []byte) error
	SendToUser(userID string, message []byte) error
}

// Data models (to be moved to models package)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Active   bool   `json:"active"`
}

type SystemInfo struct {
	Version   string `json:"version"`
	Uptime    int64  `json:"uptime"`
	GoVersion string `json:"go_version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
}

type SystemStats struct {
	CPUUsage    float64 `json:"cpu_usage"`
	MemoryUsage float64 `json:"memory_usage"`
	DiskUsage   float64 `json:"disk_usage"`
	Connections int     `json:"connections"`
}

type Certificate struct {
	ID        string `json:"id"`
	Subject   string `json:"subject"`
	Issuer    string `json:"issuer"`
	NotBefore string `json:"not_before"`
	NotAfter  string `json:"not_after"`
	Status    string `json:"status"`
}

type CertificateRequest struct {
	Subject     string   `json:"subject"`
	DNSNames    []string `json:"dns_names"`
	IPAddresses []string `json:"ip_addresses"`
	ValidDays   int      `json:"valid_days"`
}

type File struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	MimeType string `json:"mime_type"`
	Data     []byte `json:"-"`
}
