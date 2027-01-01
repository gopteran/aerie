# Aerie

## Overview

Aerie is the fullstack control panel for the Gopteran project — an integrated, ready-to-use management interface combining frontend and backend functionality.

The name "Aerie" refers to the nest or dwelling of a bird of prey, typically located high on a cliff or tree, providing a commanding vantage point. This metaphor perfectly captures the panel's role as the central command hub where administrators oversee and control their infrastructure with clarity and power.

## Purpose

- Provide an all-in-one control panel solution for users who want a seamless, integrated experience  
- Combine the responsive frontend and the robust backend into a unified application  
- Enable quick deployment and easy management without the need for separate frontend/backend setups

## Philosophy

Just as an aerie offers a high, secure vantage point for birds to watch over their territory, this control panel gives users a comprehensive and elevated view of their environment. It empowers administrators to manage complex systems efficiently and confidently from a single place.

## Quick Start

### Prerequisites

- Go 1.25+ 
- Node.js 18+ (for Tailwind CSS compilation)
- PostgreSQL 13+ (or Docker)
- Mage (build tool)

### Installation

1. **Install Mage** (if not already installed):
   ```bash
   go install github.com/magefile/mage@v1.17.2
   ```

2. **Clone and setup**:
   ```bash
   git clone https://github.com/gopteran/aerie.git
   cd aerie
   mage dev:setup
   ```

3. **Start development server**:
   ```bash
   mage dev:server
   ```

### Available Mage Commands

```bash
# Build and run
mage build:binary          # Build the application
mage build:all             # Build for all platforms
mage run                   # Build and run the application
mage clean                 # Clean build artifacts

# Development
mage dev:server            # Start development server with hot reload
mage setup                 # Alias of dev:setup
mage dev:setup             # Setup development environment

# Database
mage db:migrateUp          # Run database migrations up
mage db:migrateDown        # Run database migrations down
mage db:seed               # Seed database with initial data
mage db:reset              # Reset database (down, up, seed)

# PKI Management
mage pki:generate          # Generate PKI certificates
mage pki:renew             # Renew PKI certificates

# Templates & Assets
mage templates:generate    # Generate Go code from Templ templates
mage templates:watch       # Watch templates and regenerate on changes
mage templates:buildCSS    # Build CSS with Tailwind

# Testing and Quality
mage test                  # Alias of test:all
mage test:all              # Run all tests
mage test:coverage         # Run tests with coverage
mage test:bench            # Run benchmarks
mage test:coverageHTML     # Generate HTML coverage report
mage lint                  # Lint code
mage fmt                   # Format code (rewrites files)
mage fmtCheck              # Fail if code is not formatted
mage security              # Run security scan
mage check                 # Run all quality checks

# Docker
mage docker:build          # Build Docker image
mage docker:run            # Run with Docker Compose
mage docker:stop           # Stop Docker Compose

# Tools
mage installTools          # Install development tools
```

## Development Plan

### Phase 1: Foundation & Architecture (Weeks 1-2)

**Backend Foundation**
- ✅ Set up Go web server with Gin framework
- ✅ Implement configuration management system
- ✅ Create application structure and dependency injection
- ✅ Set up Mage build system
- 🔄 Implement database layer with migrations
- 🔄 Create authentication and authorization system
- 🔄 Establish PKI/mTLS security framework
- 🔄 Implement logging and monitoring

**Template & UI Foundation**
- ✅ Set up Templ for server-side rendering
- ✅ Create responsive design system with Tailwind CSS
- ✅ Implement base layout and component templates
- 📋 Create authentication flow templates
- 📋 Set up real-time WebSocket integration

### Phase 2: Core Features (Weeks 3-6)

**API Development**
- 📋 User management endpoints
- 📋 System monitoring APIs
- 📋 Configuration management APIs
- 📋 File management system
- 📋 Real-time WebSocket connections

**Template Pages & Components**
- ✅ Dashboard with system overview
- ✅ Login page template
- 📋 User management interface
- 📋 System configuration panels
- 📋 File browser/manager
- 📋 Real-time monitoring displays

### Phase 3: Advanced Features (Weeks 7-10)

**Security & PKI**
- 📋 Certificate management interface
- 📋 mTLS client configuration
- 📋 Security audit logging
- 📋 Role-based access control

**System Integration**
- 📋 Plugin system architecture
- 📋 External service integrations
- 📋 Backup and restore functionality
- 📋 System health monitoring

### Phase 4: Polish & Deployment (Weeks 11-12)

**Production Readiness**
- ✅ Docker containerization
- 📋 CI/CD pipeline setup
- 📋 Documentation completion
- 📋 Performance optimization
- 📋 Security hardening

**Legend**: ✅ Complete | 🔄 In Progress | 📋 Planned

## Repository Structure

```
aerie/
├── cmd/
│   └── aerie/                 # Main application entry point
│       └── main.go
├── internal/                  # Private application code
│   ├── app/                   # Application setup and routing
│   ├── config/                # Configuration management
│   ├── handlers/              # HTTP handlers
│   ├── middleware/            # HTTP middleware
│   ├── models/                # Data models
│   ├── services/              # Business logic services
│   ├── database/              # Database layer
│   └── utils/                 # Utility functions
├── pki/                       # PKI and certificate management
│   ├── mtls/                  # Mutual TLS implementation
│   └── web/                   # Web certificate management
├── database/                  # Database migrations and seeds
│   ├── migrations.go
│   └── seeder.go
├── templates/                 # Templ template files
│   ├── layout/                # Layout templates
│   ├── pages/                 # Page templates
│   ├── components/            # Reusable component templates
│   └── *.templ                # Template files
├── assets/                    # Source assets
│   ├── css/                   # CSS source files
│   └── js/                    # JavaScript source files
├── public/                    # Static assets (served by web server)
│   ├── css/                   # Built CSS files
│   ├── js/                    # JavaScript files
│   └── favicon.ico
├── config/                    # Configuration files
│   ├── config.yaml            # Default configuration
│   ├── config.development.yaml
│   └── config.production.yaml
├── docs/                      # Documentation
│   ├── api/                   # API documentation
│   ├── deployment/            # Deployment guides
│   └── development/           # Development guides
├── scripts/                   # Build and deployment scripts
├── tests/                     # Integration and e2e tests
├── .github/                   # GitHub workflows and templates
│   └── workflows/
├── magefile.go                # Mage build configuration
├── tailwind.config.js         # Tailwind CSS configuration
├── package.json               # Node.js dependencies for CSS build
├── .air.toml                  # Air hot reload configuration
├── docker-compose.yml         # Docker Compose for development
├── Dockerfile                 # Production Docker image
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

## Architecture

### Backend (Go)
- **Framework**: Gin (HTTP router and middleware)
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT tokens with refresh mechanism
- **Security**: mTLS, RBAC, input validation
- **Configuration**: YAML-based with environment overrides
- **Logging**: Structured logging with configurable levels
- **Build**: Mage for task automation

### Templates & UI (Templ + Tailwind CSS)
- **Template Engine**: Templ for type-safe server-side rendering
- **Styling**: Tailwind CSS utility framework
- **JavaScript**: Vanilla JS for interactivity and WebSocket connections
- **Build**: Templ compiler + Tailwind CSS CLI
- **Real-time**: WebSocket connection for live updates

### Security Features
- **PKI Management**: Certificate generation, renewal, and revocation
- **mTLS**: Mutual TLS for secure client-server communication
- **Authentication**: JWT-based with secure refresh tokens
- **Authorization**: Role-based access control (RBAC)
- **Input Validation**: Comprehensive request validation
- **Security Headers**: CORS, CSP, and other security headers

### Deployment
- **Containerization**: Docker with multi-stage builds
- **Orchestration**: Docker Compose for development
- **Database**: PostgreSQL with automated migrations
- **Reverse Proxy**: Nginx configuration included
- **Monitoring**: Health checks and metrics endpoints

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run quality checks (`mage check`)
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

By naming this repository "Aerie," we emphasize the control panel's role as a strategic and commanding interface — a place from which users can take flight and maintain dominance over their infrastructure.