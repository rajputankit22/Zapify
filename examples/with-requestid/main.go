package main

import (
	"fmt"
	"sync"

	"github.com/yourorg/loglib"
)

func main() {
	// Initialize logger with default configuration
	config := loglib.DefaultConfig()
	config.Level = "INFO"
	config.OutputPaths = []string{"stdout"}
	config.IncludeFields = []string{"user_id", "session_id"}

	logger, err := loglib.Init(config)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	fmt.Println("=== Example 1: Basic Usage with Request ID ===")

	// NEW: InfoWithRequestID - request_id is COMPULSORY and appears FIRST
	logger.Info("req-001", "User login successful", map[string]interface{}{
		"username": "ankit_rajput",
		"user_id":  "usr_12345", // Will be masked (in IncludeFields)
	})

	// request_id will always appear first, then message, then other fields
	logger.Info("req-002", "Processing payment", map[string]interface{}{
		"amount":      100.50,
		"credit_card": "4532-1234-5678", // Will be masked (default sensitive)
		"user_id":     "usr_67890",      // Will be masked (in IncludeFields)
	})

	fmt.Println("\n=== Example 2: Different Log Levels with Request ID ===")

	// Debug with request ID
	logger.Debug("req-003", "Debug information", map[string]interface{}{
		"detail": "some debug data",
	})

	// Warn with request ID
	logger.Warn("req-004", "High memory usage", map[string]interface{}{
		"memory_percent": 85.5,
	})

	// Error with request ID
	logger.Error("req-005", "Database connection failed", map[string]interface{}{
		"db_host":     "localhost:5432",
		"db_password": "secret123", // Will be masked
		"retry_count": 3,
	})

	fmt.Println("\n=== Example 3: API Request Simulation ===")

	simulateAPIRequests(logger)

	fmt.Println("\n=== Example 4: Package-Level Functions with Request ID ===")

	// Package-level convenience functions
	loglib.Info("req-010", "Using package-level function", map[string]interface{}{
		"feature": "package-level logging",
	})

	loglib.Error("req-011", "Package-level error", map[string]interface{}{
		"error": "something went wrong",
		"token": "abc123def456", // Will be masked
	})

	fmt.Println("\n=== Example 5: Comparison - With vs Without Request ID ===")

	// Old way (no request_id enforcement)
	logger.Info("Old style log", map[string]interface{}{
		"request_id": "req-012", // request_id is just another field
		"action":     "test",
	})

	// New way (request_id is COMPULSORY and FIRST)
	logger.Info("req-012", "New style log", map[string]interface{}{
		"action": "test",
	})

	fmt.Println("\n✅ All examples completed!")
}

func simulateAPIRequests(logger *loglib.Logger) {
	var wg sync.WaitGroup

	// Simulate 5 concurrent API requests
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(reqNum int) {
			defer wg.Done()

			requestID := fmt.Sprintf("req-api-%03d", reqNum)

			// Log request received
			logger.Info(requestID, "API request received", map[string]interface{}{
				"method":   "POST",
				"endpoint": "/api/v1/users",
			})

			// Log processing
			logger.Info(requestID, "Processing request", map[string]interface{}{
				"user_id":      fmt.Sprintf("usr_%d", reqNum*1000), // Masked
				"session_id":   fmt.Sprintf("sess_%d", reqNum*100), // Masked
				"access_token": "token_abc123",                     // Masked
			})

			// Log completion
			logger.Info(requestID, "Request completed", map[string]interface{}{
				"status":       200,
				"duration_ms":  15,
			})
		}(i)
	}

	wg.Wait()
}
