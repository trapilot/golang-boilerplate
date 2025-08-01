package http

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go-web-app/pkg/auth"
	"go-web-app/pkg/cache"
	"go-web-app/pkg/config"
	"go-web-app/pkg/database"
	"go-web-app/pkg/errors"
	"go-web-app/pkg/events"
	"go-web-app/pkg/i18n"
	"go-web-app/pkg/logger"
	"go-web-app/pkg/metrics"
	"go-web-app/pkg/state"
	"go-web-app/pkg/tracing"
	"go-web-app/pkg/validation"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Server represents the HTTP server with all dependencies
type Server struct {
	// Core dependencies
	config     *config.Config
	logger     logger.Logger
	db         database.Client
	cache      cache.Cache
	events     events.EventBus
	metrics    metrics.Metrics
	tracer     tracing.Tracer
	validator  *validation.Validator
	translator *i18n.Translator
	auth       *auth.JWTManager

	// HTTP server
	httpServer *http.Server
	router     *gin.Engine

	// Managers
	metricsManager *metrics.MetricsManager
	tracingManager *tracing.TracingManager

	// Lifecycle
	shutdownCh chan os.Signal
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	Writer io.Writer
}

// NewServer creates a new server instance, acting as a builder.
func NewServer(cfg *config.Config) *Server {
	log, err := logger.NewLogger(&cfg.Logger)
	if err != nil {
		panic(fmt.Errorf("failed to initialize logger: %w", err))
	}

	return &Server{
		config:     cfg,
		logger:     log,
		shutdownCh: make(chan os.Signal, 1),
	}
}

// --- Initialization methods (Builder pattern) ---

// InitLogger initializes the logger for the server
func (s *Server) InitLogger() *Server {
	if s.logger != nil {
		return s
	}

	log, err := logger.NewLogger(&s.config.Logger)
	if err != nil {
		panic(fmt.Errorf("failed to initialize logger: %w", err))
	}
	s.logger = log
	s.logger.WithContext(context.Background()).Info("Logger initialized successfully")
	return s
}

// InitDatabase initializes the database client and connects to it
func (s *Server) InitDatabase() *Server {
	if s.logger == nil {
		panic(errors.NewInternalError("logger must be initialized before database"))
	}

	// Create context with timeout for this specific task
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.NewClient(&s.config.Database)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("failed to initialize database: %v", err)
		panic(fmt.Errorf("failed to initialize database: %w", err))
	}

	if err = db.Connect(ctx); err != nil {
		s.logger.WithContext(ctx).Errorf("failed to connect to database: %v", err)
		panic(fmt.Errorf("failed to connect to database: %w", err))
	}

	s.db = db
	s.logger.WithContext(ctx).Info("Database initialized and connected successfully")
	return s
}

// InitCache initializes the cache client and connects to it
func (s *Server) InitCache() *Server {
	if s.logger == nil {
		panic(errors.NewInternalError("logger must be initialized before cache"))
	}

	// Create context with timeout for this specific task
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cache, err := cache.NewCache(&s.config.Cache)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("failed to initialize cache: %v", err)
		panic(fmt.Errorf("failed to initialize cache: %w", err))
	}

	if err = cache.Connect(ctx); err != nil {
		s.logger.WithContext(ctx).Errorf("failed to connect to cache: %v", err)
		panic(fmt.Errorf("failed to connect to cache: %w", err))
	}

	s.cache = cache
	s.logger.WithContext(ctx).Info("Cache initialized and connected successfully")
	return s
}

// InitEvents initializes the event bus client and connects to it
func (s *Server) InitEvents() *Server {
	if s.logger == nil {
		panic(errors.NewInternalError("logger must be initialized before event bus"))
	}

	// Create context with timeout for this specific task
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	eventBus, err := events.NewEventBus(&s.config.Events)
	if err != nil {
		s.logger.WithContext(ctx).Errorf("failed to initialize event bus: %v", err)
		panic(fmt.Errorf("failed to initialize event bus: %w", err))
	}

	if err = eventBus.Connect(ctx); err != nil {
		s.logger.WithContext(ctx).Errorf("failed to connect to event bus: %v", err)
		panic(fmt.Errorf("failed to connect to event bus: %w", err))
	}

	s.events = eventBus
	s.logger.WithContext(ctx).Info("Event bus initialized and connected successfully")
	return s
}

// InitMetrics initializes the metrics manager and starts it
func (s *Server) InitMetrics() *Server {
	if s.logger == nil {
		panic(errors.NewInternalError("logger must be initialized before metrics"))
	}

	metricsManager := metrics.NewMetricsManager(&s.config.Metrics, s.logger)

	// Create context with timeout for this specific task
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := metricsManager.Start(ctx); err != nil {
		s.logger.WithContext(ctx).Errorf("failed to start metrics: %v", err)
		panic(fmt.Errorf("failed to start metrics: %w", err))
	}
	s.metrics = metricsManager.GetMetrics()
	s.metricsManager = metricsManager
	s.logger.WithContext(ctx).Info("Metrics initialized and started successfully")
	return s
}

// InitTracing initializes the tracing manager and starts it
func (s *Server) InitTracing() *Server {
	if s.logger == nil {
		panic(errors.NewInternalError("logger must be initialized before tracing"))
	}

	tracingManager, err := tracing.NewTracingManager(&tracing.Config{
		Provider:       s.config.Tracing.Provider,
		Enabled:        s.config.Tracing.Enabled,
		Endpoint:       s.config.Tracing.Endpoint,
		ServiceName:    s.config.App.Name,
		ServiceVersion: s.config.App.Version,
		Environment:    s.config.App.Environment,
		SampleRate:     s.config.Tracing.SampleRate,
	}, s.logger)
	if err != nil {
		s.logger.WithContext(context.Background()).Errorf("failed to initialize tracing: %v", err)
		panic(fmt.Errorf("failed to initialize tracing: %w", err))
	}

	// Create context with timeout for this specific task
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err = tracingManager.Start(ctx); err != nil {
		s.logger.WithContext(ctx).Errorf("failed to start tracing: %v", err)
		panic(fmt.Errorf("failed to start tracing: %w", err))
	}
	s.tracer = tracingManager.GetTracer()
	s.tracingManager = tracingManager
	s.logger.WithContext(ctx).Info("Tracing initialized and started successfully")
	return s
}

// InitValidator initializes the validation library
func (s *Server) InitValidator() *Server {
	s.validator = validation.NewValidator()
	s.logger.Info("Validator initialized")
	return s
}

// InitTranslator initializes the internationalization translator
func (s *Server) InitTranslator() *Server {
	if s.logger == nil {
		panic(errors.NewInternalError("logger must be initialized before translator"))
	}

	translator, err := i18n.NewTranslator(i18n.ConfigTranslator{
		LocalesPath:   s.config.Message.Path,
		DefaultLocale: s.config.Message.DefaultLocale,
	})
	if err != nil {
		s.logger.WithContext(context.Background()).Errorf("failed to initialize translator: %v", err)
		panic(fmt.Errorf("failed to initialize translator: %w", err))
	}

	s.translator = translator
	s.logger.Infof("Translator initialized and fallback language: %v", s.config.Message.DefaultLocale)
	return s
}

// InitAuth initializes the JWT manager
func (s *Server) InitAuth() *Server {
	s.auth = auth.NewJWTManager(&s.config.Auth)
	return s
}

// --- Getter methods to access dependencies safely ---

func (s *Server) GetLogger() (logger.Logger, error) {
	if s.logger == nil {
		return nil, errors.NewInternalError("Logger has not been initialized")
	}
	return s.logger, nil
}

func (s *Server) GetDB() (database.Client, error) {
	if s.db == nil {
		return nil, errors.NewInternalError("Database client has not been initialized")
	}
	return s.db, nil
}

func (s *Server) GetCache() (cache.Cache, error) {
	if s.cache == nil {
		return nil, errors.NewInternalError("Cache client has not been initialized")
	}
	return s.cache, nil
}

func (s *Server) GetEvents() (events.EventBus, error) {
	if s.events == nil {
		return nil, errors.NewInternalError("Event bus has not been initialized")
	}
	return s.events, nil
}

func (s *Server) GetMetrics() (metrics.Metrics, error) {
	if s.metrics == nil {
		return nil, errors.NewInternalError("Metrics have not been initialized")
	}
	return s.metrics, nil
}

func (s *Server) GetTracer() (tracing.Tracer, error) {
	if s.tracer == nil {
		return nil, errors.NewInternalError("Tracer has not been initialized")
	}
	return s.tracer, nil
}

func (s *Server) GetValidator() (*validation.Validator, error) {
	if s.validator == nil {
		return nil, errors.NewInternalError("Validator has not been initialized")
	}
	return s.validator, nil
}

func (s *Server) GetTranslator() (*i18n.Translator, error) {
	if s.translator == nil {
		return nil, errors.NewInternalError("Translator has not been initialized")
	}
	return s.translator, nil
}

func (s *Server) GetAuth() (*auth.JWTManager, error) {
	if s.auth == nil {
		return nil, errors.NewInternalError("Auth manager has not been initialized")
	}
	return s.auth, nil
}

// --- Middleware and Lifecycle methods ---

func (s *Server) SetupRoutes(fn func(router *gin.Engine) *gin.Engine) *Server {
	if s.config.App.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.LoadHTMLGlob(fmt.Sprintf("%s/*", s.config.Server.TemplatePath))
	router.NoRoute(func(c *gin.Context) {
		c.HTML(404, "404.html", gin.H{
			"message": "not found",
		})
	})

	router.Use(s.StateMiddleware())
	router.Use(s.LoggerMiddleware())
	router.Use(s.RecoveryMiddleware())
	router.Use(s.CORSMiddleware())
	router.Use(s.NonceMiddleware())
	router.Use(s.ValidateSignature())
	// router.Use(s.CompressMiddleware())
	router.Use(s.RateLimitMiddleware())
	router.Use(s.MetricsMiddleware())
	router.Use(s.TracingMiddleware())

	router.GET("/health", s.healthCheck)
	router.GET("/ready", s.readinessCheck)
	if s.metrics != nil {
		router.GET("/metrics", s.metrics.GetHandler())
	}

	s.router = fn(router)

	return s
}

func (s *Server) Start(ctx context.Context) error {
	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.config.Server.Port),
		Handler:      s.router,
		ReadTimeout:  s.config.Server.ReadTimeout,
		WriteTimeout: s.config.Server.WriteTimeout,
		IdleTimeout:  s.config.Server.IdleTimeout,
	}

	signal.Notify(s.shutdownCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		s.logger.WithContext(ctx).Infof("Starting HTTP server on port %d", s.config.Server.Port)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.WithContext(ctx).Errorf("HTTP server error: %v", err)
		}
	}()

	<-s.shutdownCh
	s.logger.WithContext(ctx).Info("Received shutdown signal, gracefully shutting down...")

	return s.Shutdown(ctx)
}

func (s *Server) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if s.httpServer != nil {
		if err := s.httpServer.Shutdown(shutdownCtx); err != nil {
			s.logger.WithContext(ctx).Errorf("HTTP server shutdown error: %v", err)
		}
	}

	if s.tracingManager != nil {
		if err := s.tracingManager.Stop(shutdownCtx); err != nil {
			s.logger.WithContext(ctx).Errorf("Tracing shutdown error: %v", err)
		}
	}

	if s.metricsManager != nil {
		if err := s.metricsManager.Stop(shutdownCtx); err != nil {
			s.logger.WithContext(ctx).Errorf("Metrics shutdown error: %v", err)
		}
	}

	if s.events != nil {
		if err := s.events.Close(); err != nil {
			s.logger.WithContext(ctx).Errorf("Event bus shutdown error: %v", err)
		}
	}

	if s.cache != nil {
		if err := s.cache.Close(); err != nil {
			s.logger.WithContext(ctx).Errorf("Cache shutdown error: %v", err)
		}
	}

	if s.db != nil {
		if err := s.db.Close(); err != nil {
			s.logger.WithContext(ctx).Errorf("Database shutdown error: %v", err)
		}
	}

	s.logger.WithContext(ctx).Info("Server shutdown completed")
	return nil
}

// --- Handler methods ---

func (s *Server) healthCheck(c *gin.Context) {
	log, _ := s.GetLogger()
	validator, _ := s.GetValidator()
	translator, _ := s.GetTranslator()
	handler := NewHandler(log, validator, translator)

	// req := state.GetRequestInfo()
	health := map[string]interface{}{
		"status":  "healthy",
		"version": s.config.App.Version,
		"service": s.config.App.Name,
	}

	handler.SendData(c, health)
}

func (s *Server) readinessCheck(c *gin.Context) {
	log, _ := s.GetLogger()
	validator, _ := s.GetValidator()
	translator, _ := s.GetTranslator()
	handler := NewHandler(log, validator, translator)

	checks := map[string]bool{
		"database": s.checkDatabase(),
		"cache":    s.checkCache(),
		"events":   s.checkEvents(),
	}

	allReady := true
	for _, ready := range checks {
		if !ready {
			allReady = false
			break
		}
	}

	status := "ready"
	if !allReady {
		status = "not ready"
	}

	response := map[string]interface{}{
		"status": status,
		"checks": checks,
	}

	if allReady {
		handler.SendData(c, response)
	} else {
		handler.SendError(c, errors.NewInternalError("Service not ready"))
	}
}

// --- Middleware and helper methods ---

func (s *Server) CORSMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		allowedOrigins := s.config.Server.CORS.AllowedOrigins
		allowed := false

		for _, allowedOrigin := range allowedOrigins {
			if allowedOrigin == "*" || allowedOrigin == origin {
				allowed = true
				break
			}
		}

		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		allowedMethods := s.config.Server.CORS.AllowedMethods
		allowedHeaders := s.config.Server.CORS.AllowedHeaders
		allowCredentials := s.config.Server.CORS.AllowCredentials
		maxAge := s.config.Server.CORS.MaxAge

		c.Header("Access-Control-Allow-Methods", strings.Join(allowedMethods, ", "))
		c.Header("Access-Control-Allow-Headers", strings.Join(allowedHeaders, ", "))
		c.Header("Access-Control-Allow-Credentials", strconv.FormatBool(allowCredentials))
		c.Header("Access-Control-Max-Age", strconv.Itoa(maxAge))

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})
}

// NonceMiddleware checks for an X-Nonce header to prevent replay attacks.
// A nonce is a "number used once". The server must store used nonces for a period
// (e.g., their validity window) and reject any request with an already-used nonce.
// This typically requires a fast, persistent store like Redis.
func (s *Server) NonceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.config.App.IsDevelopment() {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		nonce := c.GetHeader("X-Nonce")

		log, _ := s.GetLogger()
		validator, _ := s.GetValidator()
		translator, _ := s.GetTranslator()
		handler := NewHandler(log, validator, translator)

		if nonce == "" {
			s.logger.WithContext(ctx).Warnf("NonceMiddleware: X-Nonce header missing for %s %s", c.Request.Method, c.Request.URL.Path)
			handler.SendBadRequest(c, "X-Nonce header missing")
			c.Abort()
			return
		}

		// Use a short context for Redis operations to prevent blocking the main request
		redisCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
		defer cancel()

		// Check if nonce exists in Redis
		exists, err := s.cache.Get(redisCtx, "nonce:"+nonce)
		if err == nil && exists != "" {
			s.logger.WithContext(ctx).Warnf("NonceMiddleware: Replayed X-Nonce detected for %s %s: %s", c.Request.Method, c.Request.URL.Path, nonce)
			handler.SendUnauthorized(c, "Replayed nonce detected")
			c.Abort()
			return
		}
		if err != nil { // Handle actual Redis errors
			s.logger.WithContext(ctx).Errorf("NonceMiddleware: Redis error checking nonce %s: %v", nonce, err)
			handler.SendBadRequest(c, "Internal server error during nonce check")
			c.Abort()
			return
		}

		// Store nonce in Redis with an expiration time (using TimestampTolerance for nonce validity)
		// Assuming TimestampTolerance is also the desired validity for nonces
		err = s.cache.Set(redisCtx, "nonce:"+nonce, "1", 5*time.Minute)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("NonceMiddleware: Redis error storing nonce %s: %v", nonce, err)
			handler.SendBadRequest(c, "Internal server error storing nonce")
			c.Abort()
			return
		}

		c.Next()
	}
}

// ValidateSignature creates a middleware that validates X-Signature and X-Timestamp headers.
// This helps prevent tampering and replay attacks.
func (s *Server) ValidateSignature() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip for favicon.ico requests which are often automatic browser requests.
		if c.Request.URL.Path == "/favicon.ico" {
			c.Next()
			return
		}

		if s.config.App.IsDevelopment() {
			c.Next()
			return
		}

		ctx := c.Request.Context()

		requestMethod := c.Request.Method
		requestPath := c.Request.URL.Path

		requestTimestamp := c.GetHeader("X-Timestamp")
		if requestTimestamp == "" {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)

			s.logger.WithContext(ctx).Errorf("Security: X-Timestamp header missing for %s %s", requestMethod, requestPath)
			handler.SendUnauthorized(c, "X-Timestamp header missing")
			c.Abort()
			return
		}

		timestamp, err := strconv.ParseInt(requestTimestamp, 10, 64)
		if err != nil {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)

			s.logger.WithContext(ctx).Errorf("Security: Invalid X-Timestamp format for %s %s: %v", requestMethod, requestPath, err)
			handler.SendBadRequest(c, "Invalid X-Timestamp format")
			c.Abort()
			return
		}

		reqTime := time.Unix(timestamp, 0)
		nowTime := time.Now()

		timeSince := time.Since(reqTime)
		if timeSince > s.config.Server.TimestampTolerance || timeSince < -s.config.Server.TimestampTolerance {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)

			s.logger.WithContext(ctx).Errorf("Security: X-Timestamp out of tolerance for %s %s. Request time: %s, Current time: %s",
				requestMethod, requestPath, reqTime.Format(time.RFC3339), nowTime.Format(time.RFC3339))
			handler.SendUnauthorized(c, "Request timestamp out of tolerance")
			c.Abort()
			return
		}

		expectedSignature := c.GetHeader("X-Signature")
		if expectedSignature == "" {
			s.logger.WithContext(ctx).Errorf("Security: X-Signature header missing for %s %s", requestMethod, requestPath)
			// handler.SendUnauthorized(c, "X-Signature header missing", nil)
			c.Abort()
			return
		}

		// Reread the request body to calculate the signature.
		// Important: The body can only be read once. It needs to be copied so that the next handler can read it.
		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			s.logger.WithContext(ctx).Errorf("Security: Failed to read request body for signature validation: %v", err)
			// interceptors.SendBadRequest(c, "Failed to read request body", nil)
			c.Abort()
			return
		}
		// Reassign the body to the request so that subsequent handlers can read it.
		c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		// String to sign: METHOD + PATH + TIMESTAMP + BODY_HASH + SECRET
		// Or a signed and ordered JSON/form data structure.
		// For simplicity, we will use METHOD + PATH + TIMESTAMP + BodyBytes
		// In practice, you should standardize the order of the fields and the way the body is represented.
		dataToSign := fmt.Sprintf("%s%s%s%s", requestMethod, requestPath, requestTimestamp, string(bodyBytes))

		h := hmac.New(sha256.New, []byte(s.config.Server.SignatureSecret))
		h.Write([]byte(dataToSign))
		calculatedSignature := hex.EncodeToString(h.Sum(nil))

		if calculatedSignature != expectedSignature {
			s.logger.WithContext(ctx).Errorf("Security: Invalid X-Signature for %s %s. Expected: %s, Got: %s",
				requestMethod, requestPath, calculatedSignature, expectedSignature)
			// interceptors.SendUnauthorized(c, "Invalid signature", nil)
			c.Abort()
			return
		}

		c.Next()
	}
}

// // Creates a Gin middleware that validates an API Key provided in the X-API-Key header.
// // This is intended for internal service-to-service communication using a hardcoded key.
// func ValidateInternalAPIKey() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		ctx := c.Request.Context()
// 		apiKey := c.GetHeader("X-API-Key")

// 		if apiKey == "" {
// 			appLogger.Warning(ctx, "ValidateInternalAPIKey: X-API-Key header missing for %s %s", c.Request.Method, c.Request.URL.Path)
// 			interceptors.SendUnauthorized(c, "API Key missing", nil)
// 			c.Abort()
// 			return
// 		}

// 		// Compare the provided API Key with the configured internal API Key
// 		if apiKey != cfg.APIKey {
// 			appLogger.Warning(ctx, "ValidateInternalAPIKey: Invalid API Key provided for %s %s", c.Request.Method, c.Request.URL.Path)
// 			interceptors.SendUnauthorized(c, "Invalid API Key", nil)
// 			c.Abort()
// 			return
// 		}

// 		c.Next()
// 	}
// }

// // ValidateExternalAPIKey creates a Gin middleware that validates an API Key
// // by checking its existence in Redis (or a database). This is for external clients.
// func ValidateExternalAPIKey(redisClient redisclient.Client, appLogger logger.Logger) gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		ctx := c.Request.Context()
// 		apiKey := c.GetHeader("X-API-Key")

// 		if apiKey == "" {
// 			appLogger.Warning(ctx, "ValidateExternalAPIKey: X-API-Key header missing for %s %s", c.Request.Method, c.Request.URL.Path)
// 			interceptors.SendUnauthorized(c, "API Key missing", nil)
// 			c.Abort()
// 			return
// 		}

// 		// Use a short context for Redis operations to prevent blocking the main request
// 		redisCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
// 		defer cancel()

// 		// Check if the API Key exists in Redis
// 		// Key format example: "external_api_key:<your_api_key_value>"
// 		// The value could be user ID, client ID, or just "1" to indicate existence.
// 		keyExists, err := redisClient.Get(redisCtx, "external_api_key:"+apiKey).Result()
// 		if err == redis.Nil {
// 			appLogger.Warning(ctx, "ValidateExternalAPIKey: API Key not found in Redis for %s %s", c.Request.Method, c.Request.URL.Path)
// 			interceptors.SendUnauthorized(c, "Invalid API Key", nil)
// 			c.Abort()
// 			return
// 		}
// 		if err != nil {
// 			appLogger.Error(ctx, "ValidateExternalAPIKey: Redis error checking API Key %s: %v", apiKey, err)
// 			interceptors.SendBadRequest(c, "Internal server error during API Key validation", nil)
// 			c.Abort()
// 			return
// 		}

// 		// Optionally, if keyExists contains a user/client ID, you can set it in context
// 		// ctx = state.SetUserID(ctx, keyExists) // Assuming keyExists holds the user ID
// 		// c.Request = c.Request.WithContext(ctx)

// 		appLogger.Debug(ctx, "ValidateExternalAPIKey: API Key validated successfully from Redis for %s %s. Key value: %s", c.Request.Method, c.Request.URL.Path, keyExists)
// 		c.Next()
// 	}
// }

func (s *Server) LoggerMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()

		if raw != "" {
			path = path + "?" + raw
		}

		fields := logger.Fields{
			"method":      method,
			"path":        path,
			"status_code": statusCode,
			"latency":     latency.String(),
			"client_ip":   clientIP,
			"body_size":   bodySize,
		}

		if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
			fields["request_id"] = requestID
		}

		if s.logger != nil {
			s.logger.WithFields(fields).Info("HTTP request processed")
		}
	})
}

func (s *Server) StateMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Create initial RequestInfo with general information
		requestID := c.GetHeader("X-Request-ID")
		requestKey := c.GetHeader("X-Api-Key")
		requestLang := c.GetHeader("X-Language")
		requestVersion := c.GetHeader("X-Version")
		requestTimezone := c.GetHeader("X-Timezone")
		requestTimestamp := time.Now().Unix()

		if requestID == "" {
			requestID = uuid.New().String()
		}
		if requestLang == "" {
			requestLang = s.config.Message.DefaultLocale
		} else {
			requestLang = strings.Split(strings.Split(requestLang, ",")[0], "-")[0] // Use "en" from "en-US"
		}
		if requestVersion == "" {
			requestVersion = s.config.App.Version
		}
		if requestTimezone == "" {
			requestTimezone = time.Now().Location().String()
		}

		c.Header("X-Request-ID", requestID)
		c.Header("X-Api-ID", requestKey)
		c.Header("X-Language", requestLang)
		c.Header("X-Version", requestVersion)
		c.Header("X-Timezone", requestTimezone)
		c.Header("X-Timestamp", strconv.FormatInt(requestTimestamp, 10))

		info := &state.RequestInfo{
			RequestID:   requestID,
			RequestPath: c.FullPath(),
			Language:    requestLang,
			Timezone:    requestTimezone,
			Timestamp:   requestTimestamp,
			Version:     requestVersion,
			ServiceName: s.config.App.Name,
		}

		// Create a new context and save RequestInfo into it
		ctx := state.NewContext(c.Request.Context(), info)

		// Replace the request context with the new context
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	})
}

func (s *Server) RecoveryMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if s.config.App.Environment == "development" {
			c.Next()
			return
		}

		defer func() {
			if err := recover(); err != nil {
				if s.logger != nil {
					s.logger.WithField("panic", err).Error("Panic recovered")
				}

				response := Response{
					Success: false,
					Error: &ErrorInfo{
						Code:    "INTERNAL_ERROR",
						Message: "An internal error occurred",
					},
				}

				c.JSON(http.StatusBadRequest, response)
				c.Abort()
			}
		}()
		c.Next()
	})
}

func (s *Server) MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		if s.metrics != nil {
			duration := time.Since(start)
			s.metrics.RecordHTTPRequest(c.Request.Method, c.FullPath(), c.Writer.Status(), duration)
		}
	}
}

func (s *Server) TracingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if s.tracer == nil {
			c.Next()
			return
		}

		ctx, _ := s.tracer.Extract(c.Request.Context(), c.Request.Header)

		ctx, span := s.tracer.StartSpan(ctx, fmt.Sprintf("%s %s", c.Request.Method, c.FullPath()),
			tracing.WithSpanKind(tracing.SpanKindServer),
		)
		defer span.End()

		c.Request = c.Request.WithContext(ctx)

		c.Next()

		span.SetAttribute("http.status_code", c.Writer.Status())
		if c.Writer.Status() >= 400 {
			span.SetStatus(tracing.StatusCodeError, fmt.Sprintf("HTTP %d", c.Writer.Status()))
		} else {
			span.SetStatus(tracing.StatusCodeOK, "")
		}
	}
}

func (s *Server) checkDatabase() bool {
	if s.db == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.db.Ping(ctx) == nil
}

func (s *Server) checkCache() bool {
	if s.cache == nil {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.cache.Ping(ctx) == nil
}

func (s *Server) checkEvents() bool {
	return s.events != nil
}

func (s *Server) CompressMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !strings.Contains(c.Request.Header.Get("Accept-Encoding"), "gzip") {
			c.Next()
			return
		}

		gz := gzip.NewWriter(c.Writer)
		defer gz.Close()

		gzw := &gzipResponseWriter{
			ResponseWriter: c.Writer,
			Writer:         gz,
		}

		c.Header("Content-Encoding", "gzip")

		c.Writer = gzw

		c.Next()
	}
}

func (s *Server) TimeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		finished := make(chan struct{})

		go func() {
			c.Next()
			finished <- struct{}{}
		}()

		select {
		case <-finished:
		case <-ctx.Done():
			response := Response{
				Success: false,
				Error: &ErrorInfo{
					Code:    "TIMEOUT_ERROR",
					Message: "Request timeout",
				},
			}

			c.JSON(http.StatusRequestTimeout, response)
			c.Abort()
		}
	})
}

func (s *Server) RateLimitMiddleware() gin.HandlerFunc {
	clients := make(map[string][]time.Time)
	return gin.HandlerFunc(func(c *gin.Context) {
		clientIP := c.ClientIP()
		now := time.Now()

		if requests, exists := clients[clientIP]; exists {
			var validRequests []time.Time
			for _, requestTime := range requests {
				if now.Sub(requestTime) < time.Minute {
					validRequests = append(validRequests, requestTime)
				}
			}
			clients[clientIP] = validRequests
		}

		if len(clients[clientIP]) >= 200 {
			response := Response{
				Success: false,
				Error: &ErrorInfo{
					Code:    "RATE_LIMIT_EXCEEDED",
					Message: "Rate limit exceeded",
				},
			}

			c.JSON(http.StatusTooManyRequests, response)
			c.Abort()
			return
		}

		clients[clientIP] = append(clients[clientIP], now)
		c.Next()
	})
}

func (s *Server) AuthenticateJWTMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)
			handler.SendError(c, errors.NewUnauthorizedError("Authorization header required"))

			c.Abort()
			return
		}

		claims, err := s.auth.GetTokenClaims(authHeader)
		if err != nil {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)
			handler.SendError(c, errors.NewUnauthorizedError("Invalid token"))

			c.Abort()
			return
		}

		// Get the RequestInfo object from the request context
		reqInfo := state.GetRequestInfo(c.Request.Context())

		// Use setter functions to update user information
		// You can chain setter functions together
		reqInfo.
			SetUserID(claims.UserID).
			SetUserType(claims.UserType).
			SetSessionID(claims.SessionID)

		c.Next()
	}
}

func (s *Server) AuthorizeRoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)
			handler.SendError(c, errors.NewForbiddenError("Role information not found"))

			c.Abort()
			return
		}
		if userRole != requiredRole && userRole != "admin" {
			log, _ := s.GetLogger()
			validator, _ := s.GetValidator()
			translator, _ := s.GetTranslator()

			handler := NewHandler(log, validator, translator)
			handler.SendError(c, errors.NewForbiddenError("Insufficient permissions"))

			c.Abort()
			return
		}

		c.Next()
	}
}
