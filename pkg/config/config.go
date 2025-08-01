package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"gopkg.in/yaml.v2"
)

// Config represents the application configuration
type Config struct {
	App      AppConfig      `yaml:"app"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Message  MessageConfig  `yaml:"message"`
	Cache    CacheConfig    `yaml:"cache"`
	Events   EventsConfig   `yaml:"events"`
	Auth     AuthConfig     `yaml:"auth"`
	Logger   LoggerConfig   `yaml:"logger"`
	Metrics  MetricsConfig  `yaml:"metrics"`
	Tracing  TracingConfig  `yaml:"tracing"`
}

// AppConfig contains general application settings
type AppConfig struct {
	Name        string `yaml:"name" env:"APP_NAME"`
	Version     string `yaml:"version" env:"APP_VERSION"`
	Environment string `yaml:"environment" env:"APP_ENV"`
	Debug       bool   `yaml:"debug" env:"APP_DEBUG"`
	BuildTime   string `yaml:"Bbuild_time" env:"APP_BUILD_TIME"`
	GitCommit   string `yaml:"git_commit" env:"APP_GIT_COMMIT"`
}

// ServerConfig contains HTTP server settings
type ServerConfig struct {
	Host               string        `yaml:"host" env:"SERVER_HOST"`
	Port               int           `yaml:"port" env:"SERVER_PORT"`
	ReadTimeout        time.Duration `yaml:"read_timeout" env:"SERVER_READ_TIMEOUT"`
	WriteTimeout       time.Duration `yaml:"write_timeout" env:"SERVER_WRITE_TIMEOUT"`
	IdleTimeout        time.Duration `yaml:"idle_timeout" env:"SERVER_IDLE_TIMEOUT"`
	TimestampTolerance time.Duration `yaml:"timestamp_tolerance" env:"SERVER_TIMESTAMP_TOLERANCE"`
	SignatureSecret    string        `yaml:"signature_secret" env:"SERVER_SIGNATURE_SECRET"`
	TemplatePath       string        `yaml:"template_path" env:"SERVER_TEMPLATE_PATH"`
	TLS                TLSConfig     `yaml:"tls"`
	CORS               CORSConfig    `yaml:"cors"`
}

// TLSConfig contains TLS settings
type TLSConfig struct {
	Enabled  bool   `yaml:"enabled" env:"TLS_ENABLED"`
	CertFile string `yaml:"cert_file" env:"TLS_CERT_FILE"`
	KeyFile  string `yaml:"key_file" env:"TLS_KEY_FILE"`
}

// CORSConfig contains CORS settings
type CORSConfig struct {
	Enabled          bool     `yaml:"enabled" env:"CORS_ENABLED"`
	AllowCredentials bool     `yaml:"allow_credentials" env:"CORS_ALLOW_CREDENTIALS"`
	AllowedOrigins   []string `yaml:"allowed_origins" env:"CORS_ALLOWED_ORIGINS"`
	AllowedMethods   []string `yaml:"allowed_methods" env:"CORS_ALLOWED_METHODS"`
	AllowedHeaders   []string `yaml:"allowed_headers" env:"CORS_ALLOWED_HEADERS"`
	ExposedHeaders   []string `yaml:"exposed_headers" env:"CORS_EXXPOSED_HEADERS"`
	MaxAge           int      `yaml:"max_age" env:"CORS_MAX_AGE"`
}

// DatabaseConfig contains database settings
type DatabaseConfig struct {
	Driver          string        `yaml:"driver" env:"DB_DRIVER"`
	Host            string        `yaml:"host" env:"DB_HOST"`
	Port            int           `yaml:"port" env:"DB_PORT"`
	Database        string        `yaml:"db_name" env:"DB_NAME"`
	Username        string        `yaml:"username" env:"DB_USERNAME"`
	Password        string        `yaml:"password" env:"DB_PASSWORD"`
	SSLMode         string        `yaml:"ssl_mode" env:"DB_SSL_MODE"`
	MaxOpenConns    int           `yaml:"max_open_conns" env:"DB_MAX_OPEN_CONNS"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env:"DB_MAX_IDLE_CONNS"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"DB_CONN_MAX_LIFETIME"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" env:"DB_CONN_MAX_IDLE_TIME"`
}

// MessageConfig contains message settings
type MessageConfig struct {
	Path          string `yaml:"path" env:"MESSAGE_PATH"`
	DefaultLocale string `yaml:"default_locale" env:"MESSAGE_FALLBACK"`
}

// CacheConfig contains cache settings
type CacheConfig struct {
	Provider        string        `yaml:"provider" env:"CACHE_PROVIDER"`
	DefaultTTL      time.Duration `yaml:"default_ttl" env:"CACHE_DEFAULT_TTL"`
	CleanupInterval time.Duration `yaml:"cleanup_interval" env:"CACHE_CLEANUP_INTERVAL"`
	MaxSize         int           `yaml:"max_size" env:"CACHE_MAX_SIZE"`
	Redis           RedisConfig   `yaml:"redis"`
}

// RedisConfig contains Redis-specific settings
type RedisConfig struct {
	Host         string `yaml:"host" env:"REDIS_HOST"`
	Port         int    `yaml:"port" env:"REDIS_PORT"`
	Password     string `yaml:"password" env:"REDIS_PASSWORD"`
	DB           int    `yaml:"db" env:"REDIS_DB"`
	PoolSize     int    `yaml:"pool_size" env:"REDIS_POOL_SIZE"`
	MinIdleConns int    `yaml:"min_idle_conns" env:"REDIS_MIN_IDLE_CONNS"`
	MaxRetries   int    `yaml:"MaxRetries" env:"REDIS_MAX_RETRIES"`
	DialTimeout  int    `yaml:"DialTimeout" env:"REDIS_DIAL_TIMEOUT"`
	ReadTimeout  int    `yaml:"ReadTimeout" env:"REDIS_READ_TIMEOUT"`
	WriteTimeout int    `yaml:"WriteTimeout" env:"REDIS_WRITE_TIMEOUT"`
	IdleTimeout  int    `yaml:"IdleTimeout" env:"REDIS_IDLE_TIMEOUT"`
}

// EventsConfig contains event/message broker settings
type EventsConfig struct {
	Provider string       `yaml:"provider" env:"EVENTS_PROVIDER"`
	Kafka    KafkaConfig  `yaml:"kafka"`
	RabbitMQ RabbitConfig `yaml:"rabbitmq"`
	Redis    RedisConfig  `yaml:"redis"`
}

// KafkaConfig contains Kafka-specific settings
type KafkaConfig struct {
	Brokers        []string           `yaml:"brokers" env:"KAFKA_BROKERS"`
	GroupID        string             `yaml:"group_id" env:"KAFKA_GROUP_ID"`
	MinBytes       int                `yaml:"min_bytes" env:"KAFKA_MIN_BYTES"`
	MaxBytes       int                `yaml:"max_bytes" env:"KAFKA_MAX_BYTES"`
	CommitInterval time.Duration      `yaml:"commit_interval" env:"KAFKA_COMMIT_INTERVAL"`
	BatchTimeout   time.Duration      `yaml:"batch_timeout" env:"KAFKA_BATCH_TIMEOUT"`
	BatchSize      int                `yaml:"batch_size" env:"KAFKA_BATCH_SIZE"`
	RequiredAcks   kafka.RequiredAcks `yaml:"required_acks" env:"KAFKA_REQUIRED_ACKS"`
}

// RabbitConfig contains RabbitMQ-specific settings
type RabbitConfig struct {
	URL string `yaml:"url" env:"RABBITMQ_URL"`
	// Username string `yaml:"username" env:"RABBITMQ_USERNAME"`
	// Password string `yaml:"password" env:"RABBITMQ_PASSWORD"`
	// Host     string `yaml:"host" env:"RABBITMQ_HOST"`
	// Port     string `yaml:"port" env:"RABBITMQ_PORT"`
	Exchange string `yaml:"exchange" env:"RABBITMQ_EXCHANGE"`
	Queue    string `yaml:"queue" env:"RABBITMQ_QUEUE"`
}

// AuthConfig contains authentication settings
type AuthConfig struct {
	JWTSecret     string        `yaml:"jwt_secret" env:"JWT_SECRET"`
	JWTExpiry     time.Duration `yaml:"jwt_expiry" env:"JWT_EXPIRY"`
	RefreshExpiry time.Duration `yaml:"refresh_expiry" env:"JWT_REFRESH_EXPIRY"`
	Issuer        string        `yaml:"issuer" env:"JWT_ISSUER"`
}

// LoggerConfig contains logging settings
type LoggerConfig struct {
	Provider string `yaml:"provider" env:"LOG_PROVIDER"`
	Level    string `yaml:"level" env:"LOG_LEVEL"`
	Format   string `yaml:"format" env:"LOG_FORMAT"`
	Output   string `yaml:"output" env:"LOG_OUTPUT"`
}

// MetricsConfig contains metrics settings
type MetricsConfig struct {
	Provider string `yaml:"provider" env:"METRICSPROVIDER"`
	Enabled  bool   `yaml:"enabled" env:"METRICS_ENABLED"`
	Path     string `yaml:"path" env:"METRICS_PATH"`
	Port     int    `yaml:"port" env:"METRICS_PORT"`
}

// TracingConfig contains tracing settings
type TracingConfig struct {
	Provider   string  `yaml:"provider" env:"TRACING_PROVIDER"`
	Enabled    bool    `yaml:"enabled" env:"TRACING_ENABLED"`
	Endpoint   string  `yaml:"endpoint" env:"TRACING_ENDPOINT"`
	SampleRate float64 `yaml:"sample_rate" env:"TRACING_SAMPLE_RATE"`
}

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	config := &Config{}

	// Load from file if provided
	if configPath != "" {
		if err := loadFromFile(config, configPath); err != nil {
			return nil, fmt.Errorf("failed to load config from file: %w", err)
		}
	}

	// Override with environment variables
	if err := loadFromEnv(config); err != nil {
		return nil, fmt.Errorf("failed to load config from environment: %w", err)
	}

	// Set defaults
	setDefaults(config)

	// Validate configuration
	if err := validate(config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

// loadFromFile loads configuration from YAML file
func loadFromFile(config *Config, path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(data, config)
}

// loadFromEnv loads configuration from environment variables
func loadFromEnv(config *Config) error {
	// App config
	if val := os.Getenv("APP_NAME"); val != "" {
		config.App.Name = val
	}
	if val := os.Getenv("APP_VERSION"); val != "" {
		config.App.Version = val
	}
	if val := os.Getenv("APP_ENV"); val != "" {
		config.App.Environment = val
	}
	if val := os.Getenv("APP_DEBUG"); val != "" {
		config.App.Debug = val == "true"
	}

	// Server config
	if val := os.Getenv("SERVER_HOST"); val != "" {
		config.Server.Host = val
	}
	if val := os.Getenv("SERVER_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			config.Server.Port = port
		}
	}
	if val := os.Getenv("SERVER_READ_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			config.Server.ReadTimeout = duration
		}
	}
	if val := os.Getenv("SERVER_WRITE_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			config.Server.WriteTimeout = duration
		}
	}
	if val := os.Getenv("SERVER_IDLE_TIMEOUT"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			config.Server.IdleTimeout = duration
		}
	}

	// Database config
	if val := os.Getenv("DB_DRIVER"); val != "" {
		config.Database.Driver = val
	}
	if val := os.Getenv("DB_HOST"); val != "" {
		config.Database.Host = val
	}
	if val := os.Getenv("DB_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			config.Database.Port = port
		}
	}
	if val := os.Getenv("DB_NAME"); val != "" {
		config.Database.Database = val
	}
	if val := os.Getenv("DB_USER"); val != "" {
		config.Database.Username = val
	}
	if val := os.Getenv("DB_PASSWORD"); val != "" {
		config.Database.Password = val
	}

	// Cache config
	if val := os.Getenv("CACHE_DRIVER"); val != "" {
		// config.Cache.Driver = val #RESEACH
		config.Cache.Provider = val
	}
	if val := os.Getenv("REDIS_HOST"); val != "" {
		config.Cache.Redis.Host = val
	}
	if val := os.Getenv("REDIS_PORT"); val != "" {
		if port, err := strconv.Atoi(val); err == nil {
			config.Cache.Redis.Port = port
		}
	}

	// Events config
	if val := os.Getenv("EVENTS_PROVIDER"); val != "" {
		config.Events.Provider = val
	}
	if val := os.Getenv("KAFKA_BROKERS"); val != "" {
		config.Events.Kafka.Brokers = strings.Split(val, ",")
	}

	// Auth config
	if val := os.Getenv("JWT_SECRET"); val != "" {
		config.Auth.JWTSecret = val
	}
	if val := os.Getenv("JWT_EXPIRY"); val != "" {
		if duration, err := time.ParseDuration(val); err == nil {
			config.Auth.JWTExpiry = duration
		}
	}

	return nil
}

// setDefaults sets default values for configuration
func setDefaults(config *Config) {
	// App defaults
	if config.App.Environment == "" {
		config.App.Environment = "development"
	}

	// Server defaults
	if config.Server.Host == "" {
		config.Server.Host = "0.0.0.0"
	}
	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}
	if config.Server.ReadTimeout == 0 {
		config.Server.ReadTimeout = 10 * time.Second
	}
	if config.Server.WriteTimeout == 0 {
		config.Server.WriteTimeout = 10 * time.Second
	}
	if config.Server.IdleTimeout == 0 {
		config.Server.IdleTimeout = 60 * time.Second
	}

	// Database defaults
	if config.Database.Driver == "" {
		config.Database.Driver = "postgres"
	}
	if config.Database.Host == "" {
		config.Database.Host = "localhost"
	}
	if config.Database.Port == 0 {
		switch config.Database.Driver {
		case "postgres":
			config.Database.Port = 5432
		case "mysql":
			config.Database.Port = 3306
		}
	}
	if config.Database.MaxOpenConns == 0 {
		config.Database.MaxOpenConns = 25
	}
	if config.Database.MaxIdleConns == 0 {
		config.Database.MaxIdleConns = 5
	}
	if config.Database.ConnMaxLifetime == 0 {
		config.Database.ConnMaxLifetime = 5 * time.Minute
	}

	// Cache defaults
	if config.Cache.Provider == "" {
		config.Cache.Provider = "memory"
	}
	if config.Cache.DefaultTTL == 0 {
		config.Cache.DefaultTTL = time.Hour
	}
	if config.Cache.CleanupInterval == 0 {
		config.Cache.CleanupInterval = 10 * time.Minute
	}
	if config.Cache.MaxSize == 0 {
		config.Cache.MaxSize = 1000
	}

	// Auth defaults
	if config.Auth.JWTExpiry == 0 {
		config.Auth.JWTExpiry = 24 * time.Hour
	}
	if config.Auth.RefreshExpiry == 0 {
		config.Auth.RefreshExpiry = 7 * 24 * time.Hour
	}

	// Logger defaults
	if config.Logger.Level == "" {
		config.Logger.Level = "info"
	}
	if config.Logger.Format == "" {
		config.Logger.Format = "json"
	}

	// Metrics defaults
	if config.Metrics.Path == "" {
		config.Metrics.Path = "/metrics"
	}
	if config.Metrics.Port == 0 {
		config.Metrics.Port = 9090
	}
}

// validate validates the configuration
func validate(config *Config) error {
	if config.App.Name == "" {
		return fmt.Errorf("app name is required")
	}

	if config.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}

	if config.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT secret is required")
	}

	return nil
}

// IsProduction returns true if the environment is production
func (c *AppConfig) IsProduction() bool {
	return c.Environment == "production"
}

// IsDevelopment returns true if the environment is development
func (c *AppConfig) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsTest returns true if the environment is test
func (c *AppConfig) IsTest() bool {
	return c.Environment == "test"
}
