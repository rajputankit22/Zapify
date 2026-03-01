description: 'Specification and review guide for a Go logging library using zap with masking and singleton initialization.'

# Go Logging Library Specification

This document outlines the design, requirements, and review notes for a Go logging library intended for microservices. The library will use **zap** for structured logging and support masking of sensitive data.

## Overall Assessment
- **Risk Level**: Medium
- **Review Status**: Approved (pending implementation)

## Library Goals
- Provide a reusable logging library for Go microservices.
- Integrate **zap** for fast and structured logging.
- Support **masking of sensitive information** in logs.
- Ensure **singleton initialization**, so the logger is initialized only once across multiple goroutines.
- Allow **custom configuration** for:
  - Masking character (`*` by default) and visible character count.
  - Log levels (INFO, DEBUG, ERROR, etc.).
  - Output destinations (console, file, or both).

## Code Quality

### Strengths ✨
- Uses **zap** for high-performance logging.
- Singleton pattern ensures one-time initialization.
- Masking improves security for sensitive information.

### Areas for Improvement 🔧
- Ensure masking logic is flexible and configurable.
- Verify thread-safety for logger initialization.
- Add comprehensive tests for multi-goroutine logging scenarios.

## Technical Review

1. **Architecture & Design**
   - Use **sync.Once** for thread-safe singleton initialization.
   - Logger configuration should be fully customizable by the library user.
    - User able to set log level like debug or info etc.
   - Masking logic must allow:
     - Custom mask character.
     - Configurable number of visible characters.
     - Optionally skip masking for certain fields.

2. **Performance**
   - Masking should avoid heavy string allocations.
   - Logger should handle high concurrency without performance degradation.

3. **Security**
   - Sensitive fields like passwords, tokens, and PII must be masked.
   - Masking should avoid revealing exact lengths of sensitive data unnecessarily.

4. **Testing**
   - Unit tests for:
     - Singleton logger initialization.
     - Masking behavior with different lengths.
     - Multi-goroutine safety.
   - Integration tests in sample microservices.

## API & Usage

### Initialization
```go
logger := loglib.NewLogger(
    loglib.Config{
        Level:       "INFO",
        MaskChar:    "*",
        MaskLength:  4,
        OutputPaths: []string{"stdout", "app.log"},
    },
)