package mtls

// Client represents a mutual TLS client configuration.
type Certificate struct {
	// Storage paths for the certificate, key, and CA.
	CertPath string
	KeyPath  string
	CAPath   string
	// The server node to connect to.
	Node     string
	// Whether to skip server certificate verification.
	// Only for first time registration.
	SkipVerify bool
	// Whether to allow insecure connections (e.g., self-signed certificates).
	AllowInsecure *bool
	Insecure      bool
}