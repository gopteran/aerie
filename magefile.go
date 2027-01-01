//go:build mage

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/magefile/mage/mg"
	"github.com/magefile/mage/sh"
)

const (
	binaryName   = "aerie"
	binaryPath   = "./cmd/aerie"
	templatesDir = "./templates"
	publicDir    = "./public"
	assetsDir    = "./assets"
)

// Pinned tool versions. Never use @latest: it breaks builds without a code change.
const (
	airPkg      = "github.com/air-verse/air@v1.69.0"
	golangciPkg = "github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8"
	gosecPkg    = "github.com/securego/gosec/v2/cmd/gosec@v2.29.0"
	magePkg     = "github.com/magefile/mage@v1.17.2"
	templPkg    = "github.com/a-h/templ/cmd/templ@v0.3.943"
)

// Aliases are the short names for the most used targets.
var Aliases = map[string]interface{}{
	"test":  Test.All,
	"setup": Dev.Setup,
}

// Build namespace contains build-related targets
type Build mg.Namespace

// Dev namespace contains development-related targets
type Dev mg.Namespace

// Docker namespace contains Docker-related targets
type Docker mg.Namespace

// DB namespace contains database-related targets
type DB mg.Namespace

// PKI namespace contains PKI-related targets
type PKI mg.Namespace

// Templates namespace contains template-related targets
type Templates mg.Namespace

// Test namespace contains testing-related targets
type Test mg.Namespace

// Default target - builds the application
func Default() error {
	build := Build{}
	return build.Binary()
}

// Build the application binary
func (Build) Binary() error {
	fmt.Println("Building Aerie...")

	ldflags := fmt.Sprintf("-X main.version=%s -X main.buildTime=%s",
		getVersion(), getBuildTime())

	outputName := binaryName
	if isWindows() {
		outputName = binaryName + ".exe"
	}

	args := []string{"build", "-ldflags", ldflags, "-o", outputName, binaryPath}

	return sh.Run("go", args...)
}

// Build for all platforms
func (Build) All() error {
	platforms := []struct {
		goos, goarch string
	}{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
	}

	for _, platform := range platforms {
		fmt.Printf("Building for %s/%s...\n", platform.goos, platform.goarch)

		env := map[string]string{
			"GOOS":   platform.goos,
			"GOARCH": platform.goarch,
		}

		suffix := ""
		if platform.goos == "windows" {
			suffix = ".exe"
		}

		outputName := fmt.Sprintf("%s-%s-%s%s", binaryName, platform.goos, platform.goarch, suffix)

		ldflags := fmt.Sprintf("-X main.version=%s -X main.buildTime=%s",
			getVersion(), getBuildTime())

		args := []string{"build", "-ldflags", ldflags, "-o", outputName, binaryPath}

		if err := sh.RunWith(env, "go", args...); err != nil {
			return fmt.Errorf("failed to build for %s/%s: %w", platform.goos, platform.goarch, err)
		}
	}

	return nil
}

// Run the application
func Run() error {
	mg.Deps(Build.Binary)
	fmt.Println("Running Aerie...")

	executable := binaryName
	if isWindows() {
		executable = binaryName + ".exe"
	}

	return sh.Run("./" + executable)
}

// Clean build artifacts
func Clean() error {
	fmt.Println("Cleaning build artifacts...")

	// Remove binary (handle both with and without .exe)
	if err := sh.Rm(binaryName); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := sh.Rm(binaryName + ".exe"); err != nil && !os.IsNotExist(err) {
		return err
	}

	// Remove cross-platform binaries
	matches, err := filepath.Glob(binaryName + "-*")
	if err != nil {
		return err
	}

	for _, match := range matches {
		if err := sh.Rm(match); err != nil {
			return err
		}
	}

	// Remove generated template files
	matches, err = filepath.Glob("**/*_templ.go")
	if err != nil {
		return err
	}

	for _, match := range matches {
		if err := sh.Rm(match); err != nil {
			return err
		}
	}

	// Remove built CSS
	if err := sh.Rm(filepath.Join(publicDir, "css", "output.css")); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}

// Install Go dependencies
func Deps() error {
	fmt.Println("Installing Go dependencies...")
	if err := sh.Run("go", "mod", "tidy"); err != nil {
		return err
	}
	return sh.Run("go", "mod", "download")
}

// Development mode with hot reload
func (Dev) Server() error {
	fmt.Println("Starting development server with hot reload...")

	// Check if air is installed
	if err := sh.Run("air", "-v"); err != nil {
		fmt.Println("Installing air for hot reload...")
		if err := sh.Run("go", "install", airPkg); err != nil {
			return fmt.Errorf("failed to install air: %w", err)
		}
	}

	return sh.Run("air", "-c", ".air.toml")
}

// Setup development environment
func (Dev) Setup() error {
	fmt.Println("Setting up development environment...")

	// Ensure dependencies are installed
	mg.Deps(Deps)

	// Generate templates first (required for building)
	mg.Deps(Templates.Generate)

	// Build CSS
	templates := Templates{}
	if err := templates.BuildCSS(); err != nil {
		return fmt.Errorf("failed to build CSS: %w", err)
	}

	// Generate PKI certificates
	mg.Deps(PKI.Generate)

	// Run database migrations
	mg.Deps(DB.MigrateUp)

	fmt.Println("Development setup complete! Run 'mage dev:server' to start.")
	return nil
}

// Build Docker image
func (Docker) Build() error {
	fmt.Println("Building Docker image...")
	return sh.Run("docker", "build", "-t", "aerie:latest", ".")
}

// Run with Docker Compose
func (Docker) Run() error {
	fmt.Println("Starting with Docker Compose...")
	return sh.Run("docker-compose", "up", "--build")
}

// Stop Docker Compose
func (Docker) Stop() error {
	fmt.Println("Stopping Docker Compose...")
	return sh.Run("docker-compose", "down")
}

// Run database migrations up
func (DB) MigrateUp() error {
	mg.Deps(Build.Binary)
	fmt.Println("Running database migrations up...")

	executable := binaryName
	if isWindows() {
		executable = binaryName + ".exe"
	}

	return sh.Run("./"+executable, "migrate", "up")
}

// Run database migrations down
func (DB) MigrateDown() error {
	mg.Deps(Build.Binary)
	fmt.Println("Running database migrations down...")

	executable := binaryName
	if isWindows() {
		executable = binaryName + ".exe"
	}

	return sh.Run("./"+executable, "migrate", "down")
}

// Seed database with initial data
func (DB) Seed() error {
	mg.Deps(Build.Binary)
	fmt.Println("Seeding database...")

	executable := binaryName
	if isWindows() {
		executable = binaryName + ".exe"
	}

	return sh.Run("./"+executable, "db", "seed")
}

// Reset database (down, up, seed)
func (DB) Reset() error {
	fmt.Println("Resetting database...")
	mg.Deps(DB.MigrateDown)
	mg.Deps(DB.MigrateUp)
	mg.Deps(DB.Seed)
	return nil
}

// Generate PKI certificates
func (PKI) Generate() error {
	mg.Deps(Build.Binary)
	fmt.Println("Generating PKI certificates...")

	executable := binaryName
	if isWindows() {
		executable = binaryName + ".exe"
	}

	return sh.Run("./"+executable, "pki", "generate")
}

// Renew PKI certificates
func (PKI) Renew() error {
	mg.Deps(Build.Binary)
	fmt.Println("Renewing PKI certificates...")

	executable := binaryName
	if isWindows() {
		executable = binaryName + ".exe"
	}

	return sh.Run("./"+executable, "pki", "renew")
}

// Generate templates from templ files
func (Templates) Generate() error {
	fmt.Println("Generating templates...")

	// Check if templ is installed
	if err := sh.Run("templ", "version"); err != nil {
		fmt.Println("Installing templ...")
		if err := sh.Run("go", "install", templPkg); err != nil {
			return fmt.Errorf("failed to install templ: %w", err)
		}
	}

	return sh.RunV("templ", "generate")
}

// Watch templates for changes and regenerate
func (Templates) Watch() error {
	fmt.Println("Watching templates for changes...")

	// Check if templ is installed
	if err := sh.Run("templ", "version"); err != nil {
		fmt.Println("Installing templ...")
		if err := sh.Run("go", "install", templPkg); err != nil {
			return fmt.Errorf("failed to install templ: %w", err)
		}
	}

	return sh.RunV("templ", "generate", "--watch")
}

// Build CSS with Tailwind (if using)
func (Templates) BuildCSS() error {
	fmt.Println("Building CSS...")

	// Tailwind 4 ships its CLI as @tailwindcss/cli. Fail loudly when it is
	// missing instead of silently producing no CSS.
	if err := sh.Run("npx", "--no-install", "tailwindcss", "--help"); err != nil {
		return fmt.Errorf("tailwindcss CLI not found (run `npm ci` first): %w", err)
	}

	out := filepath.Join(publicDir, "css", "output.css")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	_ = os.Remove(out)
	if err := sh.RunV("npx", "--no-install", "tailwindcss", "-i", "./assets/css/input.css", "-o", out, "--minify"); err != nil {
		return fmt.Errorf("tailwind build failed: %w", err)
	}

	css, err := os.ReadFile(out)
	if err != nil {
		return fmt.Errorf("CSS build produced no %s: %w", out, err)
	}
	if len(css) == 0 {
		return fmt.Errorf("CSS build produced an empty %s", out)
	}
	// Custom classes and colors must end up in the output wherever templates use them.
	sources, err := templateSources()
	if err != nil {
		return err
	}
	for _, token := range []string{"btn-primary", "card", "aerie-500"} {
		if usesToken(sources, token) && !strings.Contains(string(css), token) {
			return fmt.Errorf("CSS build output lacks %q, which the templates use", token)
		}
	}
	if !strings.Contains(string(css), "min-h-screen") && usesToken(sources, "min-h-screen") {
		return fmt.Errorf("CSS build output lacks generated utilities")
	}
	return nil
}

// Run all tests
func (Test) All() error {
	fmt.Println("Running all tests...")
	return sh.RunV("go", "test", "-v", "./...")
}

// Run tests with coverage
func (Test) Coverage() error {
	fmt.Println("Running tests with coverage...")
	return sh.RunV("go", "test", "-v", "-coverprofile=coverage.out", "./...")
}

// Run benchmarks
func (Test) Bench() error {
	fmt.Println("Running benchmarks...")
	return sh.RunV("go", "test", "-bench=.", "./...")
}

// Generate test coverage report
func (Test) CoverageHTML() error {
	mg.Deps(Test.Coverage)
	fmt.Println("Generating HTML coverage report...")
	return sh.RunV("go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html")
}

// Lint code
func Lint() error {
	fmt.Println("Linting code...")

	// Check if golangci-lint is installed
	if err := sh.Run("golangci-lint", "--version"); err != nil {
		fmt.Println("Installing golangci-lint...")
		if err := sh.Run("go", "install", golangciPkg); err != nil {
			return fmt.Errorf("failed to install golangci-lint: %w", err)
		}
	}

	return sh.RunV("golangci-lint", "run")
}

// Format code
func Fmt() error {
	fmt.Println("Formatting code...")
	return sh.RunV("go", "fmt", "./...")
}

// FmtCheck fails when a Go file is not formatted. It never changes files.
func FmtCheck() error {
	out, err := sh.Output("gofmt", "-l", ".")
	if err != nil {
		return err
	}
	if out != "" {
		return fmt.Errorf("these files are not formatted, run `mage fmt`:\n%s", out)
	}
	return nil
}

// Security scan
func Security() error {
	fmt.Println("Running security scan...")

	// Check if gosec is installed
	if err := sh.Run("gosec", "-version"); err != nil {
		fmt.Println("Installing gosec...")
		if err := sh.Run("go", "install", gosecPkg); err != nil {
			return fmt.Errorf("failed to install gosec: %w", err)
		}
	}

	return sh.RunV("gosec", "./...")
}

// Check code quality (format check + lint + security + tests). Fails on the
// first problem and never rewrites files; use `mage fmt` to fix formatting.
func Check() error {
	fmt.Println("Running code quality checks...")
	mg.SerialDeps(FmtCheck, Lint, Security, Test.All)
	return nil
}

// Install development tools
func InstallTools() error {
	fmt.Println("Installing development tools...")

	tools := []string{
		airPkg,
		golangciPkg,
		gosecPkg,
		magePkg,
		templPkg,
	}

	for _, tool := range tools {
		fmt.Printf("Installing %s...\n", tool)
		if err := sh.Run("go", "install", tool); err != nil {
			return fmt.Errorf("failed to install %s: %w", tool, err)
		}
	}

	return nil
}

// Install all project dependencies and tools
func Install() error {
	fmt.Println("Installing all project dependencies and tools...")

	// First, install essential Go tools needed for template generation
	fmt.Println("Installing essential Go tools...")
	essentialTools := []string{
		templPkg,
	}

	for _, tool := range essentialTools {
		fmt.Printf("Installing %s...\n", tool)
		if err := sh.Run("go", "install", tool); err != nil {
			fmt.Printf("Warning: failed to install %s: %v\n", tool, err)
		}
	}

	// Generate templates first (required before go mod tidy)
	fmt.Println("Generating templates...")
	templates := Templates{}
	if err := templates.Generate(); err != nil {
		fmt.Printf("Warning: failed to generate templates: %v\n", err)
	}

	// Now install Go dependencies (after templates are generated)
	fmt.Println("Installing Go dependencies...")
	if err := sh.Run("go", "mod", "tidy"); err != nil {
		return fmt.Errorf("failed to tidy Go modules: %w", err)
	}
	if err := sh.Run("go", "mod", "download"); err != nil {
		return fmt.Errorf("failed to download Go modules: %w", err)
	}

	// Install Node.js dependencies
	fmt.Println("Installing Node.js dependencies...")
	if err := sh.Run("npm", "install"); err != nil {
		return fmt.Errorf("failed to install npm dependencies: %w", err)
	}

	// Install remaining Go development tools
	fmt.Println("Installing remaining Go development tools...")
	tools := []string{
		airPkg,
		golangciPkg,
		gosecPkg,
		magePkg,
	}

	for _, tool := range tools {
		fmt.Printf("Installing %s...\n", tool)
		if err := sh.Run("go", "install", tool); err != nil {
			fmt.Printf("Warning: failed to install %s: %v\n", tool, err)
			// Continue with other tools instead of failing completely
		}
	}

	// Build CSS
	fmt.Println("Building CSS...")
	if err := templates.BuildCSS(); err != nil {
		return fmt.Errorf("failed to build CSS: %w", err)
	}

	fmt.Println("Installation complete! You can now run 'mage dev:setup' to set up the development environment.")
	return nil
}

// Helper functions
func getVersion() string {
	version, _ := sh.Output("git", "describe", "--tags", "--always", "--dirty")
	if version == "" {
		return "dev"
	}
	return version
}

func getBuildTime() string {
	if isWindows() {
		// Use PowerShell Get-Date for Windows with proper escaping
		buildTime, _ := sh.Output("powershell", "-NoProfile", "-Command", "Get-Date -Format 'yyyy-MM-ddTHH:mm:sszzz'")
		if buildTime != "" {
			return buildTime
		}
	} else {
		// Use Unix date command for other platforms
		buildTime, _ := sh.Output("date", "+%Y-%m-%dT%H:%M:%S%z")
		if buildTime != "" {
			return buildTime
		}
	}

	// Fallback to Go's time package
	return time.Now().Format("2006-01-02T15:04:05-07:00")
}

func isWindows() bool {
	return runtime.GOOS == "windows"
}

// templateSources returns the contents of the files Tailwind scans for classes.
func templateSources() ([]string, error) {
	var out []string
	for _, root := range []string{"templates", "assets/js"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if ext := filepath.Ext(path); ext != ".templ" && ext != ".js" {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			out = append(out, string(b))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

// usesToken reports whether token appears in any source.
func usesToken(sources []string, token string) bool {
	for _, s := range sources {
		if strings.Contains(s, token) {
			return true
		}
	}
	return false
}
