package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gopteran/aerie/internal/app"
	"github.com/gopteran/aerie/internal/config"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	var (
		configPath  = flag.String("config", "config/config.yaml", "Path to configuration file")
		showVersion = flag.Bool("version", false, "Show version information")
	)
	flag.Parse()

	if *showVersion {
		fmt.Printf("Aerie Control Panel\n")
		fmt.Printf("Version: %s\n", version)
		fmt.Printf("Build Time: %s\n", buildTime)
		os.Exit(0)
	}

	// Handle subcommands
	if len(flag.Args()) > 0 {
		switch flag.Args()[0] {
		case "migrate":
			handleMigrate(flag.Args()[1:])
			return
		case "pki":
			handlePKI(flag.Args()[1:])
			return
		case "db":
			handleDB(flag.Args()[1:])
			return
		default:
			fmt.Printf("Unknown command: %s\n", flag.Args()[0])
			os.Exit(1)
		}
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create application
	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	// Start server
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           application.Router(),
		ReadHeaderTimeout: time.Duration(cfg.Server.ReadTimeout) * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down server...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	log.Printf("Starting Aerie Control Panel on port %d", cfg.Server.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}

	log.Println("Server stopped")
}

func handleMigrate(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: aerie migrate [up|down]")
		os.Exit(1)
	}

	switch args[0] {
	case "up":
		fmt.Println("Running migrations up...")
		// TODO: Implement migration up
	case "down":
		fmt.Println("Running migrations down...")
		// TODO: Implement migration down
	default:
		fmt.Printf("Unknown migration command: %s\n", args[0])
		os.Exit(1)
	}
}

func handlePKI(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: aerie pki [generate|renew]")
		os.Exit(1)
	}

	switch args[0] {
	case "generate":
		fmt.Println("Generating PKI certificates...")
		// TODO: Implement PKI generation
	case "renew":
		fmt.Println("Renewing PKI certificates...")
		// TODO: Implement PKI renewal
	default:
		fmt.Printf("Unknown PKI command: %s\n", args[0])
		os.Exit(1)
	}
}

func handleDB(args []string) {
	if len(args) == 0 {
		fmt.Println("Usage: aerie db [seed]")
		os.Exit(1)
	}

	switch args[0] {
	case "seed":
		fmt.Println("Seeding database...")
		// TODO: Implement database seeding
	default:
		fmt.Printf("Unknown DB command: %s\n", args[0])
		os.Exit(1)
	}
}
