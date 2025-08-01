package logger

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"go-web-app/pkg/config"

	"github.com/sirupsen/logrus"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Level represents log levels
type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelFatal Level = "fatal"
	LevelPanic Level = "panic"
)

// Provider represents supported logging providers
type Provider string

const (
	ProviderZap    Provider = "zap"
	ProviderLogrus Provider = "logrus"
	ProviderStd    Provider = "std"
)

// Fields represents structured logging fields
type Fields map[string]interface{}

// Logger interface defines the contract for logging operations
type Logger interface {
	// Basic logging methods
	Debug(msg string, fields ...Fields)
	Info(msg string, fields ...Fields)
	Warn(msg string, fields ...Fields)
	Error(msg string, fields ...Fields)
	Fatal(msg string, fields ...Fields)
	Panic(msg string, fields ...Fields)

	// Formatted logging methods
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
	Panicf(format string, args ...interface{})

	// Context-aware logging
	WithContext(ctx context.Context) Logger
	WithFields(fields Fields) Logger
	WithField(key string, value interface{}) Logger
	WithError(err error) Logger

	// Utility methods
	SetLevel(level Level)
	GetLevel() Level
	Close() error
}

// zapLogger implements Logger using Zap
type zapLogger struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
	level  Level
}

// logrusLogger implements Logger using Logrus
type logrusLogger struct {
	logger *logrus.Logger
	entry  *logrus.Entry
	level  Level
}

// stdLogger implements Logger using standard library
type stdLogger struct {
	level  Level
	output io.Writer
}

// NewLogger creates a new logger based on the provider
func NewLogger(cfg *config.LoggerConfig) (Logger, error) {
	provider := Provider(cfg.Provider)

	switch provider {
	case ProviderZap:
		return newZapLogger(cfg)
	case ProviderLogrus:
		return newLogrusLogger(cfg)
	case ProviderStd:
		return newStdLogger(cfg)
	default:
		return nil, fmt.Errorf("unsupported logger provider: %s", provider)
	}
}

// Zap implementation

func newZapLogger(cfg *config.LoggerConfig) (Logger, error) {
	// Configure encoder
	var encoderConfig zapcore.EncoderConfig
	if cfg.Format == "json" {
		encoderConfig = zap.NewProductionEncoderConfig()
	} else {
		encoderConfig = zap.NewDevelopmentEncoderConfig()
		encoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// Configure encoder
	var encoder zapcore.Encoder
	if cfg.Format == "json" {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}

	// Configure output
	var output zapcore.WriteSyncer
	switch cfg.Output {
	case "stdout":
		output = zapcore.AddSync(os.Stdout)
	case "stderr":
		output = zapcore.AddSync(os.Stderr)
	default:
		file, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		output = zapcore.AddSync(file)
	}

	// Configure level
	level := zapcore.InfoLevel
	switch Level(cfg.Level) {
	case LevelDebug:
		level = zapcore.DebugLevel
	case LevelInfo:
		level = zapcore.InfoLevel
	case LevelWarn:
		level = zapcore.WarnLevel
	case LevelError:
		level = zapcore.ErrorLevel
	case LevelFatal:
		level = zapcore.FatalLevel
	case LevelPanic:
		level = zapcore.PanicLevel
	}

	// Create core and logger
	core := zapcore.NewCore(encoder, output, level)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

	return &zapLogger{
		logger: logger,
		sugar:  logger.Sugar(),
		level:  Level(cfg.Level),
	}, nil
}

func (z *zapLogger) Debug(msg string, fields ...Fields) {
	z.logWithFields(z.logger.Debug, msg, fields...)
}

func (z *zapLogger) Info(msg string, fields ...Fields) {
	z.logWithFields(z.logger.Info, msg, fields...)
}

func (z *zapLogger) Warn(msg string, fields ...Fields) {
	z.logWithFields(z.logger.Warn, msg, fields...)
}

func (z *zapLogger) Error(msg string, fields ...Fields) {
	z.logWithFields(z.logger.Error, msg, fields...)
}

func (z *zapLogger) Fatal(msg string, fields ...Fields) {
	z.logWithFields(z.logger.Fatal, msg, fields...)
}

func (z *zapLogger) Panic(msg string, fields ...Fields) {
	z.logWithFields(z.logger.Panic, msg, fields...)
}

func (z *zapLogger) Debugf(format string, args ...interface{}) {
	z.sugar.Debugf(format, args...)
}

func (z *zapLogger) Infof(format string, args ...interface{}) {
	z.sugar.Infof(format, args...)
}

func (z *zapLogger) Warnf(format string, args ...interface{}) {
	z.sugar.Warnf(format, args...)
}

func (z *zapLogger) Errorf(format string, args ...interface{}) {
	z.sugar.Errorf(format, args...)
}

func (z *zapLogger) Fatalf(format string, args ...interface{}) {
	z.sugar.Fatalf(format, args...)
}

func (z *zapLogger) Panicf(format string, args ...interface{}) {
	z.sugar.Panicf(format, args...)
}

func (z *zapLogger) WithContext(ctx context.Context) Logger {
	// Extract trace ID or other context values if needed
	return z
}

func (z *zapLogger) WithFields(fields Fields) Logger {
	zapFields := make([]zap.Field, 0, len(fields))
	for key, value := range fields {
		zapFields = append(zapFields, zap.Any(key, value))
	}

	return &zapLogger{
		logger: z.logger.With(zapFields...),
		// sugar:  z.sugar.With(zapFields...), #RESEARCH
		sugar: z.sugar.With(zapFields),
		level: z.level,
	}
}

func (z *zapLogger) WithField(key string, value interface{}) Logger {
	return z.WithFields(Fields{key: value})
}

func (z *zapLogger) WithError(err error) Logger {
	return z.WithField("error", err.Error())
}

func (z *zapLogger) SetLevel(level Level) {
	z.level = level
	// Note: Zap doesn't support dynamic level changes easily
}

func (z *zapLogger) GetLevel() Level {
	return z.level
}

func (z *zapLogger) Close() error {
	return z.logger.Sync()
}

func (z *zapLogger) logWithFields(logFunc func(string, ...zap.Field), msg string, fields ...Fields) {
	if len(fields) == 0 {
		logFunc(msg)
		return
	}

	zapFields := make([]zap.Field, 0)
	for _, fieldMap := range fields {
		for key, value := range fieldMap {
			zapFields = append(zapFields, zap.Any(key, value))
		}
	}

	logFunc(msg, zapFields...)
}

// Logrus implementation

func newLogrusLogger(cfg *config.LoggerConfig) (Logger, error) {
	logger := logrus.New()

	// Configure formatter
	if cfg.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
			ForceColors:     true,
		})
	}

	// Configure output
	if cfg.Output == "stdout" {
		logger.SetOutput(os.Stdout)
	} else if cfg.Output == "stderr" {
		logger.SetOutput(os.Stderr)
	} else {
		file, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		logger.SetOutput(file)
	}

	// Configure level
	level := logrus.InfoLevel
	switch Level(cfg.Level) {
	case LevelDebug:
		level = logrus.DebugLevel
	case LevelInfo:
		level = logrus.InfoLevel
	case LevelWarn:
		level = logrus.WarnLevel
	case LevelError:
		level = logrus.ErrorLevel
	case LevelFatal:
		level = logrus.FatalLevel
	case LevelPanic:
		level = logrus.PanicLevel
	}
	logger.SetLevel(level)

	return &logrusLogger{
		logger: logger,
		entry:  logrus.NewEntry(logger),
		level:  Level(cfg.Level),
	}, nil
}

func (l *logrusLogger) Debug(msg string, fields ...Fields) {
	l.logWithFields(l.entry.Debug, msg, fields...)
}

func (l *logrusLogger) Info(msg string, fields ...Fields) {
	l.logWithFields(l.entry.Info, msg, fields...)
}

func (l *logrusLogger) Warn(msg string, fields ...Fields) {
	l.logWithFields(l.entry.Warn, msg, fields...)
}

func (l *logrusLogger) Error(msg string, fields ...Fields) {
	l.logWithFields(l.entry.Error, msg, fields...)
}

func (l *logrusLogger) Fatal(msg string, fields ...Fields) {
	l.logWithFields(l.entry.Fatal, msg, fields...)
}

func (l *logrusLogger) Panic(msg string, fields ...Fields) {
	l.logWithFields(l.entry.Panic, msg, fields...)
}

func (l *logrusLogger) Debugf(format string, args ...interface{}) {
	l.entry.Debugf(format, args...)
}

func (l *logrusLogger) Infof(format string, args ...interface{}) {
	l.entry.Infof(format, args...)
}

func (l *logrusLogger) Warnf(format string, args ...interface{}) {
	l.entry.Warnf(format, args...)
}

func (l *logrusLogger) Errorf(format string, args ...interface{}) {
	l.entry.Errorf(format, args...)
}

func (l *logrusLogger) Fatalf(format string, args ...interface{}) {
	l.entry.Fatalf(format, args...)
}

func (l *logrusLogger) Panicf(format string, args ...interface{}) {
	l.entry.Panicf(format, args...)
}

func (l *logrusLogger) WithContext(ctx context.Context) Logger {
	return &logrusLogger{
		logger: l.logger,
		entry:  l.entry.WithContext(ctx),
		level:  l.level,
	}
}

func (l *logrusLogger) WithFields(fields Fields) Logger {
	logrusFields := make(logrus.Fields)
	// for _, fieldMap := range fields { #RESEARCH
	// 	for key, value := range fieldMap {
	// 		logrusFields[key] = value
	// 	}
	// }
	for key, value := range fields {
		logrusFields[key] = value
	}

	return &logrusLogger{
		logger: l.logger,
		entry:  l.entry.WithFields(logrusFields),
		level:  l.level,
	}
}

func (l *logrusLogger) WithField(key string, value interface{}) Logger {
	return &logrusLogger{
		logger: l.logger,
		entry:  l.entry.WithField(key, value),
		level:  l.level,
	}
}

func (l *logrusLogger) WithError(err error) Logger {
	return &logrusLogger{
		logger: l.logger,
		entry:  l.entry.WithError(err),
		level:  l.level,
	}
}

func (l *logrusLogger) SetLevel(level Level) {
	l.level = level
	logrusLevel := logrus.InfoLevel
	switch level {
	case LevelDebug:
		logrusLevel = logrus.DebugLevel
	case LevelInfo:
		logrusLevel = logrus.InfoLevel
	case LevelWarn:
		logrusLevel = logrus.WarnLevel
	case LevelError:
		logrusLevel = logrus.ErrorLevel
	case LevelFatal:
		logrusLevel = logrus.FatalLevel
	case LevelPanic:
		logrusLevel = logrus.PanicLevel
	}
	l.logger.SetLevel(logrusLevel)
}

func (l *logrusLogger) GetLevel() Level {
	return l.level
}

func (l *logrusLogger) Close() error {
	return nil // Logrus doesn't require explicit closing
}

func (l *logrusLogger) logWithFields(logFunc func(...interface{}), msg string, fields ...Fields) {
	if len(fields) == 0 {
		logFunc(msg)
		return
	}

	entry := l.entry
	for _, fieldMap := range fields {
		logrusFields := make(logrus.Fields)
		for key, value := range fieldMap {
			logrusFields[key] = value
		}
		entry = entry.WithFields(logrusFields)
	}

	logFunc(msg)
}

// Standard library implementation

func newStdLogger(cfg *config.LoggerConfig) (Logger, error) {
	var output io.Writer
	if cfg.Output == "stdout" {
		output = os.Stdout
	} else if cfg.Output == "stderr" {
		output = os.Stderr
	} else {
		file, err := os.OpenFile(cfg.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}
		output = file
	}

	return &stdLogger{
		level:  Level(cfg.Level),
		output: output,
	}, nil
}

func (s *stdLogger) Debug(msg string, fields ...Fields) {
	if s.shouldLog(LevelDebug) {
		s.log("DEBUG", msg, fields...)
	}
}

func (s *stdLogger) Info(msg string, fields ...Fields) {
	if s.shouldLog(LevelInfo) {
		s.log("INFO", msg, fields...)
	}
}

func (s *stdLogger) Warn(msg string, fields ...Fields) {
	if s.shouldLog(LevelWarn) {
		s.log("WARN", msg, fields...)
	}
}

func (s *stdLogger) Error(msg string, fields ...Fields) {
	if s.shouldLog(LevelError) {
		s.log("ERROR", msg, fields...)
	}
}

func (s *stdLogger) Fatal(msg string, fields ...Fields) {
	s.log("FATAL", msg, fields...)
	os.Exit(1)
}

func (s *stdLogger) Panic(msg string, fields ...Fields) {
	s.log("PANIC", msg, fields...)
	panic(msg)
}

func (s *stdLogger) Debugf(format string, args ...interface{}) {
	s.Debug(fmt.Sprintf(format, args...))
}

func (s *stdLogger) Infof(format string, args ...interface{}) {
	s.Info(fmt.Sprintf(format, args...))
}

func (s *stdLogger) Warnf(format string, args ...interface{}) {
	s.Warn(fmt.Sprintf(format, args...))
}

func (s *stdLogger) Errorf(format string, args ...interface{}) {
	s.Error(fmt.Sprintf(format, args...))
}

func (s *stdLogger) Fatalf(format string, args ...interface{}) {
	s.Fatal(fmt.Sprintf(format, args...))
}

func (s *stdLogger) Panicf(format string, args ...interface{}) {
	s.Panic(fmt.Sprintf(format, args...))
}

func (s *stdLogger) WithContext(ctx context.Context) Logger {
	return s // Standard logger doesn't support context
}

func (s *stdLogger) WithFields(fields Fields) Logger {
	return s // Standard logger doesn't support structured fields
}

func (s *stdLogger) WithField(key string, value interface{}) Logger {
	return s // Standard logger doesn't support structured fields
}

func (s *stdLogger) WithError(err error) Logger {
	return s // Standard logger doesn't support structured fields
}

func (s *stdLogger) SetLevel(level Level) {
	s.level = level
}

func (s *stdLogger) GetLevel() Level {
	return s.level
}

func (s *stdLogger) Close() error {
	if closer, ok := s.output.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

func (s *stdLogger) shouldLog(level Level) bool {
	levels := map[Level]int{
		LevelDebug: 0,
		LevelInfo:  1,
		LevelWarn:  2,
		LevelError: 3,
		LevelFatal: 4,
		LevelPanic: 5,
	}

	return levels[level] >= levels[s.level]
}

func (s *stdLogger) log(level, msg string, fields ...Fields) {
	timestamp := time.Now().Format(time.RFC3339)
	logMsg := fmt.Sprintf("[%s] %s: %s", timestamp, level, msg)

	// Add fields if any
	for _, fieldMap := range fields {
		for key, value := range fieldMap {
			logMsg += fmt.Sprintf(" %s=%v", key, value)
		}
	}

	fmt.Fprintln(s.output, logMsg)
}
