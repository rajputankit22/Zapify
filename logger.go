package loglib

import (
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	// singleton logger instance
	logger *Logger
	// once ensures logger is initialized only once
	once sync.Once
)

// Logger wraps zap.Logger with masking capabilities
type Logger struct {
	zap    *zap.Logger
	config Config
	mu     sync.RWMutex
}

// Init initializes the singleton logger with the given configuration
// This function is thread-safe and ensures only one initialization occurs
func Init(config Config) (*Logger, error) {
	var initErr error

	once.Do(func() {
		config.Validate()

		// Build zap configuration
		zapConfig := zap.Config{
			Level:            parseLevel(config.Level),
			Encoding:         "json",
			OutputPaths:      config.OutputPaths,
			ErrorOutputPaths: []string{"stderr"},
			EncoderConfig: zapcore.EncoderConfig{
				TimeKey:        "timestamp",
				LevelKey:       "level",
				NameKey:        "logger",
				CallerKey:      "caller",
				MessageKey:     "message",
				StacktraceKey:  "stacktrace",
				LineEnding:     zapcore.DefaultLineEnding,
				EncodeLevel:    zapcore.LowercaseLevelEncoder,
				EncodeTime:     zapcore.ISO8601TimeEncoder,
				EncodeDuration: zapcore.SecondsDurationEncoder,
				EncodeCaller:   zapcore.ShortCallerEncoder,
			},
		}

		zapLogger, err := zapConfig.Build(zap.AddCallerSkip(2))
		if err != nil {
			initErr = err
			return
		}

		logger = &Logger{
			zap:    zapLogger,
			config: config,
		}
	})

	return logger, initErr
}

// GetLogger returns the singleton logger instance
// If the logger hasn't been initialized, it initializes with default config
func GetLogger() *Logger {
	if logger == nil {
		_, _ = Init(DefaultConfig())
	}
	return logger
}

// parseLevel converts string level to zap AtomicLevel
func parseLevel(level string) zap.AtomicLevel {
	switch level {
	case "DEBUG":
		return zap.NewAtomicLevelAt(zapcore.DebugLevel)
	case "INFO":
		return zap.NewAtomicLevelAt(zapcore.InfoLevel)
	case "WARN":
		return zap.NewAtomicLevelAt(zapcore.WarnLevel)
	case "ERROR":
		return zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	case "FATAL":
		return zap.NewAtomicLevelAt(zapcore.FatalLevel)
	default:
		return zap.NewAtomicLevelAt(zapcore.InfoLevel)
	}
}

// Debug logs a debug message with compulsory request_id
// request_id will always appear first in the log output
func (l *Logger) Debug(requestID string, msg string, fields ...map[string]interface{}) {
	l.logWithRequestID(zapcore.DebugLevel, requestID, msg, fields...)
}

// Info logs an info message with compulsory request_id
// request_id will always appear first in the log output
func (l *Logger) Info(requestID string, msg string, fields ...map[string]interface{}) {
	l.logWithRequestID(zapcore.InfoLevel, requestID, msg, fields...)
}

// Warn logs a warning message with compulsory request_id
// request_id will always appear first in the log output
func (l *Logger) Warn(requestID string, msg string, fields ...map[string]interface{}) {
	l.logWithRequestID(zapcore.WarnLevel, requestID, msg, fields...)
}

// Error logs an error message with compulsory request_id
// request_id will always appear first in the log output
func (l *Logger) Error(requestID string, msg string, fields ...map[string]interface{}) {
	l.logWithRequestID(zapcore.ErrorLevel, requestID, msg, fields...)
}

// Fatal logs a fatal message with compulsory request_id and exits
// request_id will always appear first in the log output
func (l *Logger) Fatal(requestID string, msg string, fields ...map[string]interface{}) {
	l.logWithRequestID(zapcore.FatalLevel, requestID, msg, fields...)
}

// logWithRequestID is the internal logging method with compulsory request_id
// request_id is always added first in the log output
func (l *Logger) logWithRequestID(level zapcore.Level, requestID string, msg string, fields ...map[string]interface{}) {
	l.mu.RLock()
	config := l.config
	l.mu.RUnlock()

	var zapFields []zap.Field

	// Add request_id as the FIRST field (compulsory)
	zapFields = append(zapFields, zap.String("request_id", requestID))

	// Process and mask additional fields
	for _, fieldMap := range fields {
		masked := MaskFields(fieldMap, config)
		for key, value := range masked {
			zapFields = append(zapFields, zap.Any(key, value))
		}
	}

	// Log at the appropriate level
	switch level {
	case zapcore.DebugLevel:
		l.zap.Debug(msg, zapFields...)
	case zapcore.InfoLevel:
		l.zap.Info(msg, zapFields...)
	case zapcore.WarnLevel:
		l.zap.Warn(msg, zapFields...)
	case zapcore.ErrorLevel:
		l.zap.Error(msg, zapFields...)
	case zapcore.FatalLevel:
		l.zap.Fatal(msg, zapFields...)
	}
}

// Sync flushes any buffered log entries
func (l *Logger) Sync() error {
	return l.zap.Sync()
}

// Package-level convenience functions
// ALL functions require request_id parameter

// Debug logs a debug message with compulsory request_id using the singleton logger
func Debug(requestID string, msg string, fields ...map[string]interface{}) {
	GetLogger().Debug(requestID, msg, fields...)
}

// Info logs an info message with compulsory request_id using the singleton logger
func Info(requestID string, msg string, fields ...map[string]interface{}) {
	GetLogger().Info(requestID, msg, fields...)
}

// Warn logs a warning message with compulsory request_id using the singleton logger
func Warn(requestID string, msg string, fields ...map[string]interface{}) {
	GetLogger().Warn(requestID, msg, fields...)
}

// Error logs an error message with compulsory request_id using the singleton logger
func Error(requestID string, msg string, fields ...map[string]interface{}) {
	GetLogger().Error(requestID, msg, fields...)
}

// Fatal logs a fatal message with compulsory request_id using the singleton logger and exits
func Fatal(requestID string, msg string, fields ...map[string]interface{}) {
	GetLogger().Fatal(requestID, msg, fields...)
}
