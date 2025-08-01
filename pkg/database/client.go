package database

import (
	"context"
	"database/sql"
	"fmt"
	"go-web-app/pkg/config"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"           // PostgreSQL driver
	_ "github.com/mattn/go-sqlite3" // SQLite driver
)

// Driver represents supported database drivers
type Driver string

const (
	DriverPostgreSQL Driver = "postgres"
	DriverMySQL      Driver = "mysql"
	DriverSQLite     Driver = "sqlite3"
)

// Client represents a generic client interface for database operations
type Client interface {
	// Connection management
	Connect(ctx context.Context) error
	Close() error
	Ping(ctx context.Context) error
	IsConnected() bool

	// Query operations
	Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row
	Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error)

	// Structured query operations
	Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	Get(ctx context.Context, dest interface{}, query string, args ...interface{}) error
	NamedExec(ctx context.Context, query string, arg interface{}) (sql.Result, error)

	// Transaction operations
	BeginTx(ctx context.Context, opts *sql.TxOptions) (Transaction, error)

	// Utility methods
	GetStats() *ClientStats
	HealthCheck(ctx context.Context) *HealthStatus
}

// Config represents database configuration
type Config struct {
	Driver          string        `yaml:"driver" json:"driver"`
	Host            string        `yaml:"host" json:"host"`
	Port            int           `yaml:"port" json:"port"`
	Database        string        `yaml:"db_name" json:"db_name"`
	Username        string        `yaml:"username" json:"username"`
	Password        string        `yaml:"password" json:"password"`
	SSLMode         string        `yaml:"ssl_mode" json:"ssl_mode"`
	MaxOpenConns    int           `yaml:"max_open_conns" json:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns" json:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" json:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" json:"conn_max_idle_time"`
}

// client implements the infra.Client interface for database operations
type client struct {
	db     *sqlx.DB
	driver Driver
	dsn    string
	config *Config
	stats  *ClientStats
	mu     sync.RWMutex
}

// ClientStats represents database client statistics
type ClientStats struct {
	TotalQueries   int64         `json:"total_queries"`
	SuccessQueries int64         `json:"success_queries"`
	FailedQueries  int64         `json:"failed_queries"`
	AverageLatency time.Duration `json:"average_latency"`
	ActiveConns    int           `json:"active_connections"`
	IdleConns      int           `json:"idle_connections"`
	MaxOpenConns   int           `json:"max_open_connections"`
	LastQueryTime  time.Time     `json:"last_query_time"`
	LastErrorTime  time.Time     `json:"last_error_time,omitempty"`
	LastError      string        `json:"last_error,omitempty"`
}

// HealthStatus represents the health status of a component
type HealthStatus struct {
	Status    string                 `json:"status"`    // healthy, unhealthy, degraded
	Component string                 `json:"component"` // component name
	Latency   time.Duration          `json:"latency"`   // response latency
	Message   string                 `json:"message,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// NewClient creates a new database client
func NewClient(cfg *config.DatabaseConfig) (Client, error) {
	config := Config{
		Driver:          cfg.Driver,
		Host:            cfg.Host,
		Port:            cfg.Port,
		Database:        cfg.Database,
		Username:        cfg.Username,
		Password:        cfg.Password,
		SSLMode:         cfg.SSLMode,
		MaxOpenConns:    cfg.MaxOpenConns,
		MaxIdleConns:    cfg.MaxIdleConns,
		ConnMaxLifetime: cfg.ConnMaxIdleTime,
		ConnMaxIdleTime: cfg.ConnMaxLifetime,
	}

	driver := Driver(config.Driver)
	if !isValidDriver(driver) {
		return nil, NewValidationError("new_client", ErrUnsupportedDriver)
	}

	dsn := buildDSN(&config)

	return &client{
		driver: driver,
		dsn:    dsn,
		config: &config,
		stats: &ClientStats{
			MaxOpenConns: cfg.MaxOpenConns,
		},
	}, nil
}

// Connect establishes a database connection
func (c *client) Connect(ctx context.Context) error {
	db, err := sqlx.ConnectContext(ctx, string(c.driver), c.dsn)
	if err != nil {
		return NewConnectionError("connect", err)
	}

	// Configure connection pool
	if c.config.MaxOpenConns > 0 {
		db.SetMaxOpenConns(c.config.MaxOpenConns)
	}
	if c.config.MaxIdleConns > 0 {
		db.SetMaxIdleConns(c.config.MaxIdleConns)
	}
	if c.config.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(c.config.ConnMaxLifetime) * time.Second)
	}
	if c.config.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(time.Duration(c.config.ConnMaxIdleTime) * time.Second)
	}

	c.mu.Lock()
	c.db = db
	c.mu.Unlock()

	// Test the connection
	if err := c.Ping(ctx); err != nil {
		c.Close()
		return err
	}

	return nil
}

// Close closes the database connection
func (c *client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.db != nil {
		err := c.db.Close()
		c.db = nil
		return err
	}
	return nil
}

// Ping tests the database connection
func (c *client) Ping(ctx context.Context) error {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return NewConnectionError("ping", ErrNotConnected)
	}

	start := time.Now()
	err := db.PingContext(ctx)
	latency := time.Since(start)

	c.mu.Lock()
	if err != nil {
		c.stats.FailedQueries++
		c.stats.LastError = err.Error()
		c.stats.LastErrorTime = time.Now()
	} else {
		c.stats.SuccessQueries++
		c.updateAverageLatency(latency)
	}
	c.stats.TotalQueries++
	c.stats.LastQueryTime = time.Now()
	c.mu.Unlock()

	if err != nil {
		return NewConnectionError("ping", err)
	}

	return nil
}

// IsConnected checks if the client is connected
func (c *client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.db != nil
}

// Query executes a query that returns rows
func (c *client) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return nil, NewConnectionError("query", ErrNotConnected)
	}

	start := time.Now()
	rows, err := db.QueryContext(ctx, query, args...)
	latency := time.Since(start)

	c.updateStats(err, latency)

	if err != nil {
		return nil, NewDatabaseError("query", err)
	}

	return rows, nil
}

// QueryRow executes a query that returns a single row
func (c *client) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		// Return a row that will return an error when scanned
		return &sql.Row{}
	}

	start := time.Now()
	row := db.QueryRowContext(ctx, query, args...)
	latency := time.Since(start)

	c.updateStats(nil, latency) // QueryRow doesn't return an error directly

	return row
}

// Exec executes a query that doesn't return rows
func (c *client) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return nil, NewConnectionError("exec", ErrNotConnected)
	}

	start := time.Now()
	result, err := db.ExecContext(ctx, query, args...)
	latency := time.Since(start)

	c.updateStats(err, latency)

	if err != nil {
		return nil, NewDatabaseError("exec", err)
	}

	return result, nil
}

// Select executes a query and scans the results into dest
func (c *client) Select(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return NewConnectionError("select", ErrNotConnected)
	}

	start := time.Now()
	err := db.SelectContext(ctx, dest, query, args...)
	latency := time.Since(start)

	c.updateStats(err, latency)

	if err != nil {
		return NewDatabaseError("select", err)
	}

	return nil
}

// Get executes a query and scans a single result into dest
func (c *client) Get(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return NewConnectionError("get", ErrNotConnected)
	}

	start := time.Now()
	err := db.GetContext(ctx, dest, query, args...)
	latency := time.Since(start)

	c.updateStats(err, latency)

	if err != nil {
		if err == sql.ErrNoRows {
			return NewDatabaseError("get", ErrNotFound)
		}
		return NewDatabaseError("get", err)
	}

	return nil
}

// NamedExec executes a named query that doesn't return rows
func (c *client) NamedExec(ctx context.Context, query string, arg interface{}) (sql.Result, error) {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return nil, NewConnectionError("named_exec", ErrNotConnected)
	}

	start := time.Now()
	result, err := db.NamedExecContext(ctx, query, arg)
	latency := time.Since(start)

	c.updateStats(err, latency)

	if err != nil {
		return nil, NewDatabaseError("named_exec", err)
	}

	return result, nil
}

// BeginTx starts a new transaction
func (c *client) BeginTx(ctx context.Context, opts *sql.TxOptions) (Transaction, error) {
	c.mu.RLock()
	db := c.db
	c.mu.RUnlock()

	if db == nil {
		return nil, NewConnectionError("begin_tx", ErrNotConnected)
	}

	tx, err := db.BeginTxx(ctx, opts)
	if err != nil {
		return nil, NewTransactionError("begin", err)
	}

	return &transaction{tx: tx}, nil
}

// GetStats returns client statistics
func (c *client) GetStats() *ClientStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Get current connection stats
	if c.db != nil {
		stats := c.db.Stats()
		c.stats.ActiveConns = stats.OpenConnections
		c.stats.IdleConns = stats.Idle
	}

	// Return a copy to avoid race conditions
	return &ClientStats{
		TotalQueries:   c.stats.TotalQueries,
		SuccessQueries: c.stats.SuccessQueries,
		FailedQueries:  c.stats.FailedQueries,
		AverageLatency: c.stats.AverageLatency,
		ActiveConns:    c.stats.ActiveConns,
		IdleConns:      c.stats.IdleConns,
		MaxOpenConns:   c.stats.MaxOpenConns,
		LastQueryTime:  c.stats.LastQueryTime,
		LastErrorTime:  c.stats.LastErrorTime,
		LastError:      c.stats.LastError,
	}
}

// HealthCheck performs a health check on the database
func (c *client) HealthCheck(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Component: fmt.Sprintf("database-%s", c.driver),
		Timestamp: time.Now(),
		Metadata:  make(map[string]interface{}),
	}

	start := time.Now()
	err := c.Ping(ctx)
	latency := time.Since(start)

	status.Latency = latency

	if err != nil {
		status.Status = "unhealthy"
		status.Error = err.Error()
		status.Message = "Database connection failed"
	} else {
		status.Status = "healthy"
		status.Message = "Database connection is healthy"
	}

	// Add metadata
	stats := c.GetStats()
	status.Metadata["active_connections"] = stats.ActiveConns
	status.Metadata["idle_connections"] = stats.IdleConns
	status.Metadata["total_queries"] = stats.TotalQueries
	status.Metadata["success_rate"] = float64(stats.SuccessQueries) / float64(stats.TotalQueries)

	return status
}

// Helper methods

func (c *client) updateStats(err error, latency time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.stats.TotalQueries++
	c.stats.LastQueryTime = time.Now()

	if err != nil {
		c.stats.FailedQueries++
		c.stats.LastError = err.Error()
		c.stats.LastErrorTime = time.Now()
	} else {
		c.stats.SuccessQueries++
	}

	c.updateAverageLatency(latency)
}

func (c *client) updateAverageLatency(latency time.Duration) {
	// Simple moving average calculation
	if c.stats.AverageLatency == 0 {
		c.stats.AverageLatency = latency
	} else {
		c.stats.AverageLatency = (c.stats.AverageLatency + latency) / 2
	}
}

// Utility functions

func isValidDriver(driver Driver) bool {
	switch driver {
	case DriverPostgreSQL, DriverMySQL, DriverSQLite:
		return true
	default:
		return false
	}
}

func buildDSN(cfg *Config) string {
	switch Driver(cfg.Driver) {
	case DriverPostgreSQL:
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode)
	case DriverMySQL:
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
	case DriverSQLite:
		return cfg.Database
	default:
		return ""
	}
}
