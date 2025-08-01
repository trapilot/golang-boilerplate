package database

import (
	"context"
	"fmt"
	"go-web-app/pkg/config"
	"sync"
	"time"
)

// Pool represents a connection pool interface
type Pool interface {
	AddConnection(name string, client Client) error
	GetConnection(name string) (Client, error)
	RemoveConnection(name string) error
	GetAllConnections() []string
	GetHealthStatus() map[string]*HealthStatus
	GetStats() *PoolStats
	Close() error
}

// PoolStats represents connection pool statistics
type PoolStats struct {
	TotalConnections    int           `json:"total_connections"`
	ActiveConnections   int           `json:"active_connections"`
	IdleConnections     int           `json:"idle_connections"`
	FailedConnections   int           `json:"failed_connections"`
	LastHealthCheck     time.Time     `json:"last_health_check"`
	HealthCheckInterval time.Duration `json:"health_check_interval"`
}

// Pool implements the infra.Pool interface for database connections
type pool struct {
	clients     map[string]Client
	healthCheck map[string]*HealthStatus
	mu          sync.RWMutex
	monitoring  *poolMonitoring
	config      PoolConfig
}

// PoolConfig holds connection pool configuration
type PoolConfig struct {
	HealthCheckInterval time.Duration `yaml:"health_check_interval" json:"health_check_interval"`
	MaxRetries          int           `yaml:"max_retries" json:"max_retries"`
	RetryDelay          time.Duration `yaml:"retry_delay" json:"retry_delay"`
	EnableMonitoring    bool          `yaml:"enable_monitoring" json:"enable_monitoring"`
}

// poolMonitoring tracks pool statistics
type poolMonitoring struct {
	stats   *PoolStats
	mu      sync.RWMutex
	stopCh  chan struct{}
	started bool
}

// NewPool creates a new database connection pool
func NewPool(config PoolConfig) Pool {
	if config.HealthCheckInterval == 0 {
		config.HealthCheckInterval = 30 * time.Second
	}
	if config.MaxRetries == 0 {
		config.MaxRetries = 3
	}
	if config.RetryDelay == 0 {
		config.RetryDelay = 1 * time.Second
	}

	pool := &pool{
		clients:     make(map[string]Client),
		healthCheck: make(map[string]*HealthStatus),
		config:      config,
		monitoring: &poolMonitoring{
			stats: &PoolStats{
				HealthCheckInterval: config.HealthCheckInterval,
			},
			stopCh: make(chan struct{}),
		},
	}

	if config.EnableMonitoring {
		pool.startHealthChecking()
	}

	return pool
}

// AddConnection adds a new database connection to the pool
func (p *pool) AddConnection(name string, client Client) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Connect(ctx); err != nil {
		return NewPoolError("add_connection", fmt.Errorf("failed to connect %s: %w", name, err))
	}

	p.clients[name] = client
	p.healthCheck[name] = &HealthStatus{
		Status:    "healthy",
		Component: fmt.Sprintf("database-pool-%s", name),
		Timestamp: time.Now(),
	}

	p.updateMonitoring()
	return nil
}

// AddConnectionWithConfig adds a new database connection with configuration
func (p *pool) AddConnectionWithConfig(name string, config *config.DatabaseConfig) error {
	client, err := NewClient(config)
	if err != nil {
		return NewPoolError("add_connection_with_config", fmt.Errorf("failed to create client for %s: %w", name, err))
	}

	return p.AddConnection(name, client)
}

// GetConnection retrieves a connection from the pool
func (p *pool) GetConnection(name string) (Client, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	client, exists := p.clients[name]
	if !exists {
		return nil, NewPoolError("get_connection", fmt.Errorf("connection %s not found", name))
	}

	// Check if connection is healthy
	if health, exists := p.healthCheck[name]; exists && health.Status == "unhealthy" {
		return nil, NewPoolError("get_connection", fmt.Errorf("connection %s is unhealthy: %s", name, health.Error))
	}

	return client, nil
}

// RemoveConnection removes a connection from the pool
func (p *pool) RemoveConnection(name string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	client, exists := p.clients[name]
	if !exists {
		return NewPoolError("remove_connection", fmt.Errorf("connection %s not found", name))
	}

	if err := client.Close(); err != nil {
		return NewPoolError("remove_connection", fmt.Errorf("failed to close connection %s: %w", name, err))
	}

	delete(p.clients, name)
	delete(p.healthCheck, name)

	p.updateMonitoring()
	return nil
}

// GetAllConnections returns all connection names
func (p *pool) GetAllConnections() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()

	names := make([]string, 0, len(p.clients))
	for name := range p.clients {
		names = append(names, name)
	}
	return names
}

// GetHealthStatus returns health status for all connections
func (p *pool) GetHealthStatus() map[string]*HealthStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()

	status := make(map[string]*HealthStatus)
	for name, health := range p.healthCheck {
		// Create a copy to avoid race conditions
		status[name] = &HealthStatus{
			Status:    health.Status,
			Component: health.Component,
			Latency:   health.Latency,
			Message:   health.Message,
			Error:     health.Error,
			Timestamp: health.Timestamp,
			Metadata:  copyMetadata(health.Metadata),
		}
	}
	return status
}

// GetStats returns pool statistics
func (p *pool) GetStats() *PoolStats {
	p.monitoring.mu.RLock()
	defer p.monitoring.mu.RUnlock()

	return &PoolStats{
		TotalConnections:    p.monitoring.stats.TotalConnections,
		ActiveConnections:   p.monitoring.stats.ActiveConnections,
		IdleConnections:     p.monitoring.stats.IdleConnections,
		FailedConnections:   p.monitoring.stats.FailedConnections,
		LastHealthCheck:     p.monitoring.stats.LastHealthCheck,
		HealthCheckInterval: p.monitoring.stats.HealthCheckInterval,
	}
}

// Close closes all connections in the pool
func (p *pool) Close() error {
	// Stop health checking
	if p.monitoring.started {
		close(p.monitoring.stopCh)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	var errors []error
	for name, client := range p.clients {
		if err := client.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close %s: %w", name, err))
		}
	}

	p.clients = make(map[string]Client)
	p.healthCheck = make(map[string]*HealthStatus)

	if len(errors) > 0 {
		return NewPoolError("close", fmt.Errorf("multiple errors occurred: %v", errors))
	}

	return nil
}

// Private methods

func (p *pool) startHealthChecking() {
	p.monitoring.mu.Lock()
	if p.monitoring.started {
		p.monitoring.mu.Unlock()
		return
	}
	p.monitoring.started = true
	p.monitoring.mu.Unlock()

	go func() {
		ticker := time.NewTicker(p.config.HealthCheckInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				p.performHealthCheck()
			case <-p.monitoring.stopCh:
				return
			}
		}
	}()
}

func (p *pool) performHealthCheck() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	p.mu.RLock()
	clients := make(map[string]Client)
	for name, client := range p.clients {
		clients[name] = client
	}
	p.mu.RUnlock()

	for name, client := range clients {
		health := client.HealthCheck(ctx)

		p.mu.Lock()
		p.healthCheck[name] = health
		p.mu.Unlock()
	}

	p.monitoring.mu.Lock()
	p.monitoring.stats.LastHealthCheck = time.Now()
	p.monitoring.mu.Unlock()

	p.updateMonitoring()
}

func (p *pool) updateMonitoring() {
	p.monitoring.mu.Lock()
	defer p.monitoring.mu.Unlock()

	totalConns := len(p.clients)
	activeConns := 0
	idleConns := 0
	failedConns := 0

	for _, health := range p.healthCheck {
		switch health.Status {
		case "healthy":
			activeConns++
		case "unhealthy":
			failedConns++
		default:
			idleConns++
		}
	}

	p.monitoring.stats.TotalConnections = totalConns
	p.monitoring.stats.ActiveConnections = activeConns
	p.monitoring.stats.IdleConnections = idleConns
	p.monitoring.stats.FailedConnections = failedConns
}

func copyMetadata(metadata map[string]interface{}) map[string]interface{} {
	if metadata == nil {
		return nil
	}

	copy := make(map[string]interface{})
	for k, v := range metadata {
		copy[k] = v
	}
	return copy
}
