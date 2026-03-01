package loglib

import (
	"strings"
)

// sensitiveKeywords are field names that should be automatically masked
var sensitiveKeywords = []string{
	"password",
	"passwd",
	"pwd",
	"secret",
	"token",
	"api_key",
	"apikey",
	"api-key",
	"access_token",
	"refresh_token",
	"auth",
	"authorization",
	"bearer",
	"credential",
	"private_key",
	"privatekey",
	"ssn",
	"social_security",
	"credit_card",
	"creditcard",
	"cvv",
	"pin",
	"email",
	"phone",
	"address",
}

// isSensitiveField checks if a field name contains sensitive keywords
func isSensitiveField(fieldName string, excludedFields []string, includeFields []string) bool {
	// Check if field is in exclusion list (highest priority)
	for _, excluded := range excludedFields {
		if strings.EqualFold(fieldName, excluded) {
			return false
		}
	}

	// Check if field is in include list (second priority)
	for _, included := range includeFields {
		if strings.EqualFold(fieldName, included) {
			return true
		}
	}

	// Check against default sensitive keywords
	lowerFieldName := strings.ToLower(fieldName)
	for _, keyword := range sensitiveKeywords {
		if strings.Contains(lowerFieldName, keyword) {
			return true
		}
	}
	return false
}

// maskValue masks a sensitive value based on the configuration
// Performance-optimized to minimize allocations
func maskValue(value string, maskChar string, maskLength int) string {
	if value == "" {
		return ""
	}

	valueLen := len(value)

	// For very short values, mask everything to avoid leaking length
	if valueLen <= maskLength {
		// Always mask at least 8 characters to avoid revealing exact length
		return strings.Repeat(maskChar, 8)
	}

	// For longer values, show first N characters and mask the rest with fixed length
	// This prevents leaking the exact length of the original value
	var builder strings.Builder
	builder.Grow(maskLength + 8) // Pre-allocate to avoid reallocations

	// Show first N characters
	if maskLength > 0 {
		builder.WriteString(value[:maskLength])
	}

	// Always use fixed mask length (8) to avoid revealing data length
	builder.WriteString(strings.Repeat(maskChar, 8))

	return builder.String()
}

// MaskFields processes a map of fields and masks sensitive ones
func MaskFields(fields map[string]interface{}, config Config) map[string]interface{} {
	if len(fields) == 0 {
		return fields
	}

	masked := make(map[string]interface{}, len(fields))

	for key, value := range fields {
		if isSensitiveField(key, config.ExcludedFields, config.IncludeFields) {
			// Mask string values
			if strValue, ok := value.(string); ok {
				masked[key] = maskValue(strValue, config.MaskChar, config.MaskLength)
			} else {
				// For non-string values, mask the string representation
				masked[key] = maskValue(toString(value), config.MaskChar, config.MaskLength)
			}
		} else {
			masked[key] = value
		}
	}

	return masked
}

// toString converts interface{} to string for masking purposes
func toString(value interface{}) string {
	if value == nil {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	// Use fmt.Sprintf would add dependency, using simple conversion
	return "***"
}
