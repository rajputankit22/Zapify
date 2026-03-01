package main

import (
	loglib "github.com/rajputankit22/Zapify"
)

func main() {
	// Initialize logger with default configuration
	config := loglib.DefaultConfig()
	config.Level = "DEBUG"
	config.OutputPaths = []string{"stdout", "app.log"}

	logger, err := loglib.Init(config)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	// ALL logs now use WithRequestID - request_id is COMPULSORY and appears FIRST

	// Application startup
	logger.Info("req-app-001", "Application started", map[string]interface{}{})

	// User login
	logger.Info("req-user-001", "User logged in", map[string]interface{}{
		"username": "ankit_rajput",
		"user_id":  12345,
	})

	// Sensitive data is automatically masked
	logger.Info("req-auth-001", "Authentication attempt", map[string]interface{}{
		"username": "ankit_rajput",
		"password": "mySecretPassword123", // This will be masked
		"ip":       "192.168.1.1",
	})

	// API key masking
	logger.Debug("req-api-001", "API call", map[string]interface{}{
		"endpoint": "/api/v1/users",
		"api_key":  "sk-1234567890abcdef", // This will be masked
		"method":   "GET",
	})

	// Token masking
	logger.Info("req-token-001", "Token generated", map[string]interface{}{
		"user_id":       12345,
		"access_token":  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...", // Masked
		"refresh_token": "rt_abc123def456",                        // Masked
		"expires_in":    3600,
	})

	// Package-level convenience functions (uses singleton) - WITH REQUEST ID
	loglib.Info("req-pkg-001", "Using package-level function", map[string]interface{}{})
	loglib.Debug("req-pkg-002", "Debug information", map[string]interface{}{
		"detail": "some debug info",
	})

	// API request with tracking
	logger.Info("req-api-002", "API request with tracking", map[string]interface{}{
		"endpoint": "/api/login",
		"method":   "POST",
	})

	// Package-level function with request ID
	loglib.Info("req-pkg-003", "Package-level with request ID", map[string]interface{}{
		"action": "logout",
	})

	// Application shutdown
	logger.Info("req-app-002", "Application shutdown", map[string]interface{}{})
}
