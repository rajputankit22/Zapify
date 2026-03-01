package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/yourorg/loglib"
)

func main() {
	// Advanced configuration with custom settings
	config := loglib.Config{
		Level:      "INFO",
		MaskChar:   "#",
		MaskLength: 2,
		OutputPaths: []string{
			"stdout",
			"logs/application.log",
		},
		ExcludedFields: []string{
			"admin_password", // This field won't be masked even though it contains "password"
		},
	}

	logger, err := loglib.Init(config)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	// Simulate concurrent logging from multiple goroutines
	// NEW: Uses InfoWithRequestID for compulsory request tracking
	simulateConcurrentRequests(logger)

	// Demonstrate field exclusion
	demonstrateFieldExclusion(logger)

	// Simulate microservice logging
	// NEW: Shows how to trace a request across multiple services using same request_id
	simulateMicroservice(logger)
}

func simulateConcurrentRequests(logger *loglib.Logger) {
	logger.Info("req-sim-start", "Starting concurrent request simulation", map[string]interface{}{})

	var wg sync.WaitGroup
	requests := 10

	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func(requestID int) {
			defer wg.Done()

			// NEW: Using InfoWithRequestID - request_id is compulsory and appears FIRST
			reqID := fmt.Sprintf("req-%03d", requestID)

			logger.Info(reqID, "Request received", map[string]interface{}{
				"path":   "/api/users",
				"method": "POST",
			})

			// Simulate processing
			time.Sleep(time.Millisecond * 10)

			logger.Info(reqID, "Request processed", map[string]interface{}{
				"status":       200,
				"duration_ms":  10,
				"access_token": "token_abc123", // Will be masked
			})
		}(i)
	}

	wg.Wait()
	logger.Info("req-sim-end", "Concurrent request simulation completed", map[string]interface{}{})
}

func demonstrateFieldExclusion(logger *loglib.Logger) {
	logger.Info("req-demo-start", "Demonstrating field exclusion", map[string]interface{}{})

	// This password will be masked (normal behavior)
	logger.Info("req-user-login", "User login", map[string]interface{}{
		"username": "ankit_rajput",
		"password": "regularPassword123",
	})

	// This admin_password is in excluded fields, so it won't be masked
	// Use this feature carefully and only for non-sensitive admin contexts
	logger.Info("req-admin-op", "Admin operation", map[string]interface{}{
		"admin":          "admin_ankit",
		"admin_password": "AdminPass123",
		"operation":      "system_check",
	})
}

func simulateMicroservice(logger *loglib.Logger) {
	logger.Info("req-micro-start", "Simulating microservice operations", map[string]interface{}{})

	// NEW: Simulate a request flowing through multiple microservices
	// Same request_id is used across all services for tracing
	requestID := "req-microservice-001"

	// User service
	logger.Info(requestID, "User service: Creating user", map[string]interface{}{
		"service":  "user-service",
		"action":   "create_user",
		"email":    "user@example.com", // Masked (PII)
		"phone":    "+1-555-0123",      // Masked (PII)
		"password": "userPass123",      // Masked
	})

	// Payment service (same request_id for tracing across services)
	logger.Info(requestID, "Payment service: Processing payment", map[string]interface{}{
		"service":     "payment-service",
		"action":      "process_payment",
		"amount":      99.99,
		"currency":    "USD",
		"credit_card": "4532-1234-5678-9010", // Masked
		"cvv":         "123",                  // Masked
	})

	// Auth service (same request_id)
	logger.Info(requestID, "Auth service: Token refresh", map[string]interface{}{
		"service":       "auth-service",
		"action":        "refresh_token",
		"user_id":       12345,
		"old_token":     "old_token_abc", // Masked
		"new_token":     "new_token_xyz", // Masked
		"refresh_token": "rt_refresh123", // Masked
	})

	// Error logging with request_id (helps debug which request failed)
	logger.Error(requestID, "Service error occurred", map[string]interface{}{
		"service":     "database-service",
		"error":       "connection timeout",
		"db_password": "dbPass123", // Masked even in errors
		"retry_count": 3,
	})

	// Warning with request_id
	logger.Warn(requestID, "Service warning", map[string]interface{}{
		"service": "cache-service",
		"warning": "cache miss rate high",
		"rate":    0.75,
	})

	// Now you can filter logs by: grep "req-microservice-001" logs/
	// and see the complete flow across all services!
}
