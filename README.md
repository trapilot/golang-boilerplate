# Go Web App Boilerplate

A comprehensive, production-ready Go web application boilerplate with modern architecture patterns, observability, and best practices.

## 🚀 Features

### Core Architecture
- **Clean Architecture** with separation of concerns
- **Dependency Injection** for better testability
- **Configuration Management** with YAML support
- **Graceful Shutdown** handling
- **Multiple HTTP Frameworks** support (Gin, Gorilla Mux, Standard Library)

### Database & Storage
- **Multi-Database Support** (PostgreSQL, MySQL, SQLite)
- **Connection Pooling** with configurable settings
- **Database Abstraction Layer**
- **Migration Support** (placeholder for migration tools)

### Caching
- **Redis Integration** with connection pooling
- **Cache Abstraction Layer** for easy provider switching
- **TTL Management** and batch operations
- **Placeholder for Memcached and In-Memory cache**

### Authentication & Authorization
- **JWT Token Management** (Access & Refresh tokens)
- **Role-Based Access Control (RBAC)** with permissions
- **API Key Authentication** for service-to-service communication
- **Password Hashing** utilities (placeholder for bcrypt/argon2)

### Observability
- **Structured Logging** (Zap, Logrus, Standard Library)
- **Metrics Collection** (Prometheus, Datadog)
- **Distributed Tracing** (Jaeger, Zipkin) with OpenTelemetry
- **Health Checks** for dependencies

### Messaging & Events
- **Event Bus Abstraction** supporting multiple brokers
- **Kafka Integration** with consumer groups
- **RabbitMQ Support** with exchanges and queues
- **NATS Placeholder** for lightweight messaging

### HTTP & Middleware
- **Comprehensive Middleware** (CORS, Rate Limiting, Logging, Recovery)
- **Request/Response Utilities** with standardized API responses
- **Validation Framework** with custom validators
- **Security Headers** and best practices

### Development & Operations
- **Docker Support** with multi-stage builds
- **Comprehensive Makefile** with development workflows
- **Environment-specific Configurations**
- **CI/CD Ready** with testing and security checks

## 📁 Project Structure

```
go-web-app/
├── cmd/
│   └── server/           # Application entry point
│       └── main.go
│   └── worker/           # Worker entry point
│       └── main.go
├── internal/
│   └── clients/         # Clients to call other internal services
│   └── delivery/        # HTTP handlers, middleware, and request/response models
│   └── domains/         # Contains core business logic, separated by domain
├── pkg/                 # Public packages
│   ├── auth/            # Authentication & authorization
│   ├── cache/           # Cache abstraction layer
│   ├── config/          # Configuration management
│   ├── database/        # Database abstraction layer
│   ├── errors/          # Error system
│   ├── events/          # Event/messaging system
│   ├── http/            # HTTP utilities and responses
│   ├── i18n/            # I18n translation
│   ├── logger/          # Logging abstraction
│   ├── metrics/         # Metrics collection
│   └── repository/      # Abstract base repository & cached repository
│   ├── server/          # Server initialization and routing
│   ├── tracing/         # Distributed tracing
│   └── validation/      # Input validation
├── configs/             # Configuration files
│   ├── config.yaml      # Development configuration
│   └── config.prod.yaml # Production configuration
├── build/               # Build artifacts
├── docs/                # Documentation
├── resources/           # Runtime input (templates, translations, migrations, etc.)
├── scripts/             # Build and deployment scripts
├── go.mod               # Go module definition
├── go.sum               # Go module checksums
├── Makefile             # Build automation
├── Dockerfile           # Container definition
├── docker-compose.yml   # Local development stack
└── README.md            # This file
```

## 🛠️ Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose (optional)
- PostgreSQL/MySQL/SQLite (depending on your choice)
- Redis (for caching)
- Kafka/RabbitMQ (for messaging, optional)

### Installation

1. **Clone the repository:**
   ```bash
   git clone <repository-url>
   cd go-web-app
   ```

2. **Install dependencies:**
   ```bash
   make deps
   ```

3. **Install development tools:**
   ```bash
   make install-tools
   ```

4. **Configure the application:**
   ```bash
   cp configs/config.yaml configs/config.local.yaml
   # Edit configs/config.local.yaml with your settings
   ```

5. **Run the application:**
   ```bash
   make run-dev
   ```

The application will start on `http://localhost:8080`

### Using Docker

1. **Build and run with Docker Compose:**
   ```bash
   docker-compose up --build
   ```

2. **Or build Docker image manually:**
   ```bash
   make docker-build
   make docker-run
   ```

## 🔧 Configuration

The application uses YAML configuration files. Key configuration sections:

### Application Settings
```yaml
app:
  name: "go-web-app"
  environment: "development"  # development, staging, production
  debug: true
```

### Database Configuration
```yaml
database:
  driver: "postgres"  # postgres, mysql, sqlite
  host: "localhost"
  port: 5432
  username: "postgres"
  password: "password"
  database: "go_web_app"
```

### Cache Configuration
```yaml
cache:
  provider: "redis"  # redis, memcached, memory
  host: "localhost"
  port: 6379
```

### Authentication
```yaml
auth:
  jwt_secret: "your-secret-key"
  access_token_duration: "15m"
  refresh_token_duration: "7d"
```

See `configs/config.yaml` for complete configuration options.

## 🏗️ Development

### Available Make Commands

```bash
# Development
make dev              # Run development workflow
make run-dev          # Run in development mode
make run-prod         # Run in production mode

# Building
make build            # Build the application
make build-all        # Build for all platforms
make build-linux      # Build for Linux
make build-windows    # Build for Windows
make build-mac        # Build for macOS

# Testing
make test             # Run tests
make test-coverage    # Run tests with coverage
make test-race        # Run tests with race detection

# Code Quality
make fmt              # Format code
make vet              # Run go vet
make lint             # Run golangci-lint
make security         # Run security checks

# Dependencies
make deps             # Download dependencies
make deps-update      # Update dependencies

# Docker
make docker-build     # Build Docker image
make docker-run       # Run Docker container

# Utilities
make clean            # Clean build artifacts
make help             # Show available commands
```

### Code Structure Guidelines

1. **Package Organization:**
   - `pkg/` contains reusable packages
   - Each package should have a single responsibility
   - Use interfaces for abstraction

2. **Error Handling:**
   - Use structured error handling
   - Wrap errors with context
   - Log errors at appropriate levels

3. **Testing:**
   - Write unit tests for all packages
   - Use table-driven tests where appropriate
   - Mock external dependencies

4. **Configuration:**
   - Use environment-specific config files
   - Support environment variable overrides
   - Validate configuration on startup

## 🔌 API Endpoints

### Health Checks
- `GET /health` - Application health status
- `GET /ready` - Readiness check for dependencies

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/register` - User registration
- `POST /api/v1/auth/refresh` - Refresh access token
- `POST /api/v1/auth/logout` - User logout

### User Management
- `GET /api/v1/users/profile` - Get user profile
- `PUT /api/v1/users/profile` - Update user profile

### Admin Endpoints
- `GET /api/v1/admin/users` - List all users (admin only)
- `DELETE /api/v1/admin/users/:id` - Delete user (admin only)

### Metrics
- `GET /metrics` - Prometheus metrics (if enabled)

## 🔒 Security Features

- **JWT Authentication** with secure token handling
- **RBAC Authorization** with role and permission management
- **Rate Limiting** to prevent abuse
- **Security Headers** (HSTS, CSP, etc.)
- **Input Validation** with comprehensive rules
- **CORS Configuration** for cross-origin requests
- **API Key Authentication** for service-to-service communication

## 📊 Observability

### Logging
- Structured JSON logging
- Configurable log levels
- Request/response logging
- Error tracking with stack traces

### Metrics
- HTTP request metrics (duration, status codes, etc.)
- Database query metrics
- Cache hit/miss ratios
- Custom business metrics
- System resource metrics

### Tracing
- Distributed tracing with OpenTelemetry
- HTTP request tracing
- Database query tracing
- Cache operation tracing
- Custom span creation

## 🚀 Deployment

### Environment Variables

For production deployment, set these environment variables:

```bash
# Database
DB_HOST=your-db-host
DB_USERNAME=your-db-user
DB_PASSWORD=your-db-password
DB_NAME=your-db-name

# Cache
REDIS_HOST=your-redis-host
REDIS_PASSWORD=your-redis-password

# Authentication
JWT_SECRET=your-super-secret-jwt-key

# External Services
KAFKA_BROKERS=your-kafka-brokers
JAEGER_ENDPOINT=your-jaeger-endpoint
LOG_ENDPOINT=your-log-endpoint
LOG_API_KEY=your-log-api-key
```

### Production Checklist

- [ ] Set strong JWT secret
- [ ] Configure TLS/SSL certificates
- [ ] Set up database with proper credentials
- [ ] Configure Redis with authentication
- [ ] Set up monitoring and alerting
- [ ] Configure log aggregation
- [ ] Set up backup strategies
- [ ] Review security headers
- [ ] Configure rate limiting
- [ ] Set up health checks

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go best practices and idioms
- Write tests for new features
- Update documentation as needed
- Run `make ci` before submitting PR
- Use conventional commit messages

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [Gorilla Mux](https://github.com/gorilla/mux)
- [sqlx](https://github.com/jmoiron/sqlx)
- [Redis Go Client](https://github.com/redis/go-redis)
- [Zap Logger](https://github.com/uber-go/zap)
- [OpenTelemetry](https://opentelemetry.io/)
- [Prometheus](https://prometheus.io/)

## 📞 Support

If you have any questions or need help, please:

1. Check the [documentation](docs/)
2. Search [existing issues](issues)
3. Create a [new issue](issues/new)

---

**Happy coding! 🎉**
