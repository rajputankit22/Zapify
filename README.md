# Go Logging Library

A high-performance, thread-safe logging library for Go microservices built on top of [uber-go/zap](https://github.com/uber-go/zap). This library provides automatic masking of sensitive data, structured logging, and singleton pattern for consistent logging across your application.

## Features

- **Thread-Safe Singleton Pattern**: Logger initialization uses `sync.Once` for safe concurrent access
- **Automatic Sensitive Data Masking**: Automatically masks passwords, tokens, API keys, and PII
- **High Performance**: Built on zap's high-performance structured logging
- **Configurable**: Flexible configuration for log levels, output paths, and masking behavior
- **Security-First**: Prevents leaking exact data lengths through fixed-length masking
- **Concurrent Logging**: Designed for high-concurrency microservice workloads

## Installation

```bash
go get github.com/rajputankit22/Zapify
```

## Quick Start

```go
package main

import (
    "github.com/rajputankit22/Zapify"
)

func main() {
    // Initialize with default configuration
    logger, err := loglib.Init(loglib.DefaultConfig())
    if err != nil {
        panic(err)
    }
    defer logger.Sync()

    // Simple logging - request_id is REQUIRED and appears FIRST
    logger.Info("req-001", "Application started", map[string]interface{}{})

    // Logging with fields - request_id is always the first parameter
    logger.Info("req-002", "User logged in", map[string]interface{}{
        "username": "ankit_rajput",
        "password": "secretPass123", // Automatically masked
    })
}
```

## Configuration

### Default Configuration

```go
config := loglib.DefaultConfig()
// Level: "INFO"
// MaskChar: "*"
// MaskLength: 4
// OutputPaths: ["stdout"]
// ExcludedFields: []
// IncludeFields: []
```

### Custom Configuration

```go
config := loglib.Config{
    Level:      "DEBUG",           // Log level: DEBUG, INFO, WARN, ERROR, FATAL
    MaskChar:   "#",              // Character used for masking
    MaskLength: 2,                // Number of visible characters before masking
    OutputPaths: []string{
        "stdout",
        "app.log",
    },
    ExcludedFields: []string{     // Fields to exclude from masking
        "admin_password",         // even if they match sensitive keywords
    },
    IncludeFields: []string{      // Additional fields to mask
        "user_id",                // even if they don't match keywords
        "account_number",
        "transaction_id",
    },
}

logger, err := loglib.Init(config)
if err != nil {
    panic(err)
}
```

## Usage Examples

### Basic Logging with Request ID

All logging methods require **request_id** as the first parameter. The request_id is **compulsory** and always appears **first** in log output:

```go
logger.Debug("req-001", "Debug message", map[string]interface{}{"detail": "info"})
logger.Info("req-002", "Info message", map[string]interface{}{"user_id": 123})
logger.Warn("req-003", "Warning message", map[string]interface{}{"warning": "high memory"})
logger.Error("req-004", "Error message", map[string]interface{}{"error": "failed"})
```

### Request ID Tracking

For API servers and microservices, request tracking is essential. All logging methods ensure that **request_id** is always logged **first** and is **compulsory**:

```go
// request_id is compulsory and appears FIRST in log output
logger.Info("req-12345", "User login successful", map[string]interface{}{
    "username": "ankit_rajput",
    "user_id":  "usr_67890",
})

// Output format: request_id → message → other fields
// {"level":"info","request_id":"req-12345","message":"User login successful","username":"ankit_rajput","user_id":"usr_67890"}
```

**Available methods:**
- `logger.Debug(requestID, message, fields...)`
- `logger.Info(requestID, message, fields...)`
- `logger.Warn(requestID, message, fields...)`
- `logger.Error(requestID, message, fields...)`
- `logger.Fatal(requestID, message, fields...)`

**Package-level functions:**
```go
loglib.Info("req-001", "Package-level with request ID", map[string]interface{}{
    "action": "test",
})
```

**Benefits:**
- ✅ **Enforces** request tracking - can't forget to add request_id
- ✅ **Consistent ordering** - request_id always appears first
- ✅ **Easy request tracing** - filter logs by request_id
- ✅ **Better debugging** - track a request across microservices

### Automatic Sensitive Data Masking

The library automatically masks fields containing sensitive keywords:

```go
logger.Info("req-auth-001", "User authentication", map[string]interface{}{
    "username":     "ankit_rajput",           // Not masked
    "password":     "mySecret123",        // Masked: "mySe********"
    "api_key":      "sk-1234567890",      // Masked: "sk-1********"
    "access_token": "eyJhbGc...",         // Masked: "eyJh********"
    "email":        "user@example.com",   // Masked (PII)
    "credit_card":  "4532-1234-5678",     // Masked
})
```

### Masked Keywords

The following field names are automatically masked:
- `password`, `passwd`, `pwd`
- `secret`, `token`, `api_key`, `apikey`
- `access_token`, `refresh_token`
- `auth`, `authorization`, `bearer`, `credential`
- `private_key`, `privatekey`
- `ssn`, `social_security`
- `credit_card`, `creditcard`, `cvv`, `pin`
- `email`, `phone`, `address`

### Custom Sensitive Fields with IncludeFields

Use `IncludeFields` to mask application-specific fields that aren't in the default keyword list:

```go
config := loglib.Config{
    Level:      "INFO",
    IncludeFields: []string{
        "user_id",           // Mask user IDs
        "account_number",    // Mask account numbers
        "transaction_id",    // Mask transaction IDs
        "ip_address",        // Mask IP addresses
    },
}

logger, _ := loglib.Init(config)

logger.Info("req-txn-001", "User transaction", map[string]interface{}{
    "username":       "ankit",              // Not masked (normal field)
    "user_id":        "usr_12345",         // Masked (in IncludeFields)
    "account_number": "ACC-9876543210",    // Masked (in IncludeFields)
    "amount":         100.50,              // Not masked (normal field)
})
```

**Output:**
```json
{
    "level": "info",
    "request_id": "req-txn-001",
    "message": "User transaction",
    "username": "ankit",
    "user_id": "usr_********",          // ← Masked
    "account_number": "ACC-********",   // ← Masked
    "amount": 100.50
}
```

---

### Real-World IncludeFields Examples

#### E-Commerce Application
```go
config := loglib.Config{
    Level: "INFO",
    IncludeFields: []string{
        "user_id",
        "order_id",
        "cart_id",
        "customer_id",
        "session_id",
        "tracking_number",
    },
}

logger, _ := loglib.Init(config)

logger.Info("req-order-001", "Order placed", map[string]interface{}{
    "user_id":     "usr_12345",      // Masked
    "order_id":    "ORD-987654",     // Masked
    "amount":      299.99,           // Not masked
    "status":      "pending",        // Not masked
    "credit_card": "4532-1234-5678", // Masked (default keyword)
})
```

#### Banking/Financial Application
```go
config := loglib.Config{
    Level: "INFO",
    IncludeFields: []string{
        "account_number",
        "routing_number",
        "transaction_id",
        "customer_id",
        "account_balance",
        "iban",
        "swift_code",
    },
}

logger, _ := loglib.Init(config)

logger.Info("req-bank-001", "Bank transfer", map[string]interface{}{
    "transaction_id":  "TXN-20240225-001",   // Masked
    "account_number":  "ACC-1234567890",     // Masked
    "account_balance": 50000.00,             // Masked
    "currency":        "USD",                // Not masked
    "status":          "completed",          // Not masked
})
```

#### Healthcare Application
```go
config := loglib.Config{
    Level: "INFO",
    IncludeFields: []string{
        "patient_id",
        "medical_record_number",
        "insurance_id",
        "diagnosis_code",
        "prescription_id",
    },
}

logger, _ := loglib.Init(config)

logger.Info("req-health-001", "Patient record accessed", map[string]interface{}{
    "patient_id":     "PAT-98765",    // Masked
    "insurance_id":   "INS-123456",   // Masked
    "doctor_name":    "Dr. Smith",    // Not masked
    "department":     "Cardiology",   // Not masked
    "ssn":            "123-45-6789",  // Masked (default keyword)
})
```

---

### Priority System

The masking engine follows a strict priority order:

**Priority Order:**
1. **ExcludedFields** (highest) - Never masks these fields, even if they match keywords or are in IncludeFields
2. **IncludeFields** - Always masks these fields, regardless of field name
3. **Default sensitive keywords** - Masks if field name contains sensitive keywords

#### Example: ExcludedFields Override
```go
config := loglib.Config{
    IncludeFields:  []string{"special_id", "debug_token"},
    ExcludedFields: []string{"debug_token"},  // Takes priority
}

logger, _ := loglib.Init(config)

logger.Info("req-001", "Debug info", map[string]interface{}{
    "special_id":  "ID-12345",      // Masked (in IncludeFields)
    "debug_token": "DEBUG-abc123",  // NOT masked (in ExcludedFields)
    "password":    "secret",        // Masked (default keyword)
})
```

**Output:**
```json
{
    "request_id": "req-001",
    "message": "Debug info",
    "special_id": "ID-********",    // ← Masked
    "debug_token": "DEBUG-abc123",  // ← NOT masked (excluded)
    "password": "secr********"      // ← Masked
}
```

#### Example: Combined Configuration
```go
config := loglib.Config{
    Level: "INFO",

    // Fields to ALWAYS mask
    IncludeFields: []string{
        "user_id",
        "order_id",
        "ip_address",
    },

    // Fields to NEVER mask (even if they match keywords)
    ExcludedFields: []string{
        "internal_user_id",  // For debugging
        "test_password",     // For test logs
    },
}

logger, _ := loglib.Init(config)

logger.Info("req-001", "User action", map[string]interface{}{
    "user_id":          "usr_12345",      // Masked (IncludeFields)
    "internal_user_id": "INT-999",        // NOT masked (ExcludedFields)
    "password":         "secret123",      // Masked (default keyword)
    "test_password":    "test123",        // NOT masked (ExcludedFields)
    "action":           "login",          // NOT masked (normal field)
})
```

**Output:**
```json
{
    "request_id": "req-001",
    "message": "User action",
    "user_id": "usr_********",          // ← Masked
    "internal_user_id": "INT-999",      // ← NOT masked
    "password": "secr********",         // ← Masked
    "test_password": "test123",         // ← NOT masked
    "action": "login"
}
```

### Package-Level Functions

For convenience, you can use package-level functions that use the singleton logger:

```go
loglib.Init(loglib.DefaultConfig())

loglib.Info("req-001", "Using package function", map[string]interface{}{})
loglib.Debug("req-002", "Debug info", map[string]interface{}{"key": "value"})
loglib.Error("req-003", "Error occurred", map[string]interface{}{"error": "details"})
```

### Concurrent Logging

The library is designed for high-concurrency scenarios:

```go
var wg sync.WaitGroup

for i := 0; i < 100; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        reqID := fmt.Sprintf("req-concurrent-%d", id)
        logger.Info(reqID, "Concurrent log", map[string]interface{}{
            "goroutine": id,
            "password":  "secret", // Safely masked even in concurrent access
        })
    }(i)
}

wg.Wait()
```

## Security Features

### Length Obfuscation

The library uses fixed-length masking to prevent revealing the exact length of sensitive data:

```go
// Short password (3 chars): "abc" -> "********"
// Medium password (10 chars): "password12" -> "pass********"
// Long password (20 chars): "myLongPassword123456" -> "myLo********"
```

All masked values show the same suffix length regardless of the original data length.

### Field Exclusion

In some cases, you might want to log certain fields without masking:

```go
config := loglib.Config{
    ExcludedFields: []string{"internal_password", "test_token"},
}
```

Use this feature carefully and only for non-sensitive contexts.

## Testing

### Run Tests

```bash
go test ./...
```

### Run with Race Detection

Critical for verifying thread-safety:

```bash
go test -race ./...
```

### Run Benchmarks

```bash
go test -bench=. ./...
```

### Check Coverage

```bash
go test -cover ./...
```

## Performance

The library is optimized for high-performance scenarios:

- Built on zap's zero-allocation structured logging
- Minimal string allocations in masking engine
- Pre-allocated string builders for masking operations
- Lock-free reads with `sync.RWMutex` for configuration access

## Examples

See the [examples](examples/) directory for complete working examples:

- [Basic Example](examples/basic/main.go): Simple usage with default configuration
- [Advanced Example](examples/advanced/main.go): Concurrent logging, field exclusion, and microservice patterns

## Architecture

### Components

1. **Logger**: Thread-safe singleton logger with masking capabilities
2. **Config**: Configuration structure for logger behavior
3. **Masking Engine**: High-performance sensitive data masking with security features
4. **Singleton Pattern**: `sync.Once` ensures single initialization

### Design Principles

- **Performance First**: Minimize allocations and use efficient data structures
- **Security by Default**: Automatic masking without configuration
- **Thread-Safe**: Safe for concurrent use across goroutines
- **Simple API**: Easy to use with sensible defaults

## Contributing

Contributions are welcome! Please ensure:

1. All tests pass: `go test ./...`
2. Race detection passes: `go test -race ./...`
3. Code is formatted: `go fmt ./...`
4. Benchmarks show no significant performance regression

## License

MIT License

## Credits

Built on top of [uber-go/zap](https://github.com/uber-go/zap) - Blazing fast, structured, leveled logging in Go.
