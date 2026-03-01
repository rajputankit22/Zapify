package main

import (
	loglib "github.com/rajputankit22/Zapify"
)

func main() {
	// Configure logger with custom fields to mask
	config := loglib.Config{
		Level:      "INFO",
		MaskChar:   "*",
		MaskLength: 4,
		OutputPaths: []string{"stdout"},
		// Add application-specific sensitive fields
		IncludeFields: []string{
			"user_id",
			"account_number",
			"transaction_id",
			"ip_address",
			"session_id",
			"device_id",
		},
		// Optionally exclude some fields from masking
		ExcludedFields: []string{
			"internal_user_id", // For internal debugging
		},
	}

	logger, err := loglib.Init(config)
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	logger.Info("req-app-start", "Application started with custom masking rules", map[string]interface{}{})

	// Example 1: E-commerce transaction (NEW: with request tracking)
	logger.Info("req-order-001", "Order created", map[string]interface{}{
		"order_id":         "ORD-12345",        // Not masked (normal field)
		"user_id":          "usr_987654321",    // Masked (in IncludeFields)
		"account_number":   "ACC-1234567890",   // Masked (in IncludeFields)
		"transaction_id":   "txn_abcdef123",    // Masked (in IncludeFields)
		"amount":           250.00,             // Not masked (normal field)
		"currency":         "USD",              // Not masked (normal field)
		"payment_method":   "credit_card",      // Not masked (normal field)
		"credit_card":      "4532-1234-5678",   // Masked (default sensitive)
		"timestamp":        "2024-01-01T10:00", // Not masked (normal field)
	})

	// Example 2: User session tracking (NEW: with request tracking)
	logger.Info("req-session-001", "User session started", map[string]interface{}{
		"username":    "ankit_rajput",          // Not masked (normal field)
		"user_id":     "usr_456789",        // Masked (in IncludeFields)
		"session_id":  "sess_xyz123abc",    // Masked (in IncludeFields)
		"ip_address":  "192.168.1.100",     // Masked (in IncludeFields)
		"device_id":   "dev_qwerty12345",   // Masked (in IncludeFields)
		"user_agent":  "Mozilla/5.0",       // Not masked (normal field)
		"login_time":  "2024-01-01T10:00",  // Not masked (normal field)
	})

	// Example 3: API request logging (NEW: perfect use case for WithRequestID!)
	logger.Info("req-api-123", "API request processed", map[string]interface{}{
		"endpoint":       "/api/v1/users",        // Not masked
		"method":         "POST",                 // Not masked
		"status":         200,                    // Not masked
		"user_id":        "usr_112233",           // Masked (in IncludeFields)
		"api_key":        "sk-1234567890abcdef",  // Masked (default sensitive)
		"response_time":  "150ms",                // Not masked
		"ip_address":     "203.0.113.42",         // Masked (in IncludeFields)
	})
	// Note: request_id is now compulsory and appears FIRST in the log output!

	// Example 4: Demonstrating ExcludedFields priority
	logger.Info("req-debug-001", "Internal debugging", map[string]interface{}{
		"user_id":          "usr_999888",     // Masked (in IncludeFields)
		"internal_user_id": "internal_12345", // NOT masked (in ExcludedFields)
		"debug_mode":       true,             // Not masked
	})

	// Example 5: Banking transaction
	logger.Info("req-bank-001", "Bank transfer", map[string]interface{}{
		"from_account":   "ACC-111222333", // Masked (in IncludeFields)
		"to_account":     "ACC-444555666", // Masked (in IncludeFields)
		"transaction_id": "txn_bank_789",  // Masked (in IncludeFields)
		"amount":         1000.00,         // Not masked
		"currency":       "USD",           // Not masked
		"bank_code":      "SWIFT123",      // Not masked
		"user_id":        "usr_bank_001",  // Masked (in IncludeFields)
	})

	// Example 6: Show that default sensitive keywords also work
	logger.Info("req-health-001", "Patient record accessed", map[string]interface{}{
		"patient_name": "John Doe",              // Not masked (normal field)
		"ssn":          "123-45-6789",           // Masked (default keyword)
		"email":        "patient@example.com",   // Masked (default keyword)
		"phone":        "+1-555-0123",           // Masked (default keyword)
		"facility":     "General Hospital",      // Not masked
		"department":   "Cardiology",            // Not masked
	})

	logger.Info("req-app-end", "Example completed - Check the logs to see masking in action!", map[string]interface{}{})
}
