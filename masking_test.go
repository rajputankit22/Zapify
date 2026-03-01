package loglib

import (
	"strings"
	"testing"
)

func TestIsSensitiveField(t *testing.T) {
	tests := []struct {
		name           string
		fieldName      string
		excludedFields []string
		includeFields  []string
		want           bool
	}{
		{"password field", "password", []string{}, []string{}, true},
		{"token field", "auth_token", []string{}, []string{}, true},
		{"api key field", "api-key", []string{}, []string{}, true},
		{"normal field", "username", []string{}, []string{}, false},
		{"excluded password", "password", []string{"password"}, []string{}, false},
		{"case insensitive", "PASSWORD", []string{}, []string{}, true},
		{"partial match", "user_password", []string{}, []string{}, true},
		{"email field", "user_email", []string{}, []string{}, true},
		{"phone field", "phone_number", []string{}, []string{}, true},
		{"included custom field", "user_id", []string{}, []string{"user_id"}, true},
		{"included custom field case insensitive", "USER_ID", []string{}, []string{"user_id"}, true},
		{"included overrides normal", "username", []string{}, []string{"username"}, true},
		{"excluded overrides included", "username", []string{"username"}, []string{"username"}, false},
		{"multiple includes", "custom_field", []string{}, []string{"other_field", "custom_field"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSensitiveField(tt.fieldName, tt.excludedFields, tt.includeFields)
			if got != tt.want {
				t.Errorf("isSensitiveField(%q, excluded=%v, included=%v) = %v, want %v",
					tt.fieldName, tt.excludedFields, tt.includeFields, got, tt.want)
			}
		})
	}
}

func TestMaskValue(t *testing.T) {
	tests := []struct {
		name       string
		value      string
		maskChar   string
		maskLength int
		wantPrefix string
		wantSuffix string
	}{
		{
			name:       "normal password",
			value:      "mySecretPassword123",
			maskChar:   "*",
			maskLength: 4,
			wantPrefix: "mySe",
			wantSuffix: "********",
		},
		{
			name:       "short value",
			value:      "abc",
			maskChar:   "*",
			maskLength: 4,
			wantPrefix: "",
			wantSuffix: "********", // Should mask completely with fixed length
		},
		{
			name:       "empty value",
			value:      "",
			maskChar:   "*",
			maskLength: 4,
			wantPrefix: "",
			wantSuffix: "",
		},
		{
			name:       "custom mask char",
			value:      "secretToken",
			maskChar:   "#",
			maskLength: 2,
			wantPrefix: "se",
			wantSuffix: "########",
		},
		{
			name:       "zero mask length",
			value:      "password",
			maskChar:   "*",
			maskLength: 0,
			wantPrefix: "",
			wantSuffix: "********",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maskValue(tt.value, tt.maskChar, tt.maskLength)

			if tt.value == "" {
				if got != "" {
					t.Errorf("maskValue() for empty string = %q, want empty", got)
				}
				return
			}

			if len(tt.value) <= tt.maskLength {
				// Should be all mask chars (8 of them)
				if got != tt.wantSuffix {
					t.Errorf("maskValue() for short value = %q, want %q", got, tt.wantSuffix)
				}
			} else {
				// Should have prefix + mask
				if !strings.HasPrefix(got, tt.wantPrefix) {
					t.Errorf("maskValue() prefix = %q, want prefix %q", got, tt.wantPrefix)
				}
				if !strings.HasSuffix(got, tt.wantSuffix) {
					t.Errorf("maskValue() suffix = %q, want suffix %q", got, tt.wantSuffix)
				}
			}

			// Important: masked value should NOT reveal exact original length
			if len(tt.value) > tt.maskLength && got == tt.value {
				t.Error("maskValue() did not mask the value")
			}
		})
	}
}

func TestMaskFields(t *testing.T) {
	config := Config{
		MaskChar:       "*",
		MaskLength:     4,
		ExcludedFields: []string{"allowed_password"},
	}

	tests := []struct {
		name   string
		fields map[string]interface{}
		check  func(t *testing.T, result map[string]interface{})
	}{
		{
			name: "mask password field",
			fields: map[string]interface{}{
				"username": "ankit",
				"password": "secretPassword123",
			},
			check: func(t *testing.T, result map[string]interface{}) {
				if result["username"] != "ankit" {
					t.Error("username should not be masked")
				}
				masked := result["password"].(string)
				if !strings.HasPrefix(masked, "secr") {
					t.Errorf("password should start with 'secr', got %q", masked)
				}
				if !strings.Contains(masked, "****") {
					t.Error("password should contain mask characters")
				}
			},
		},
		{
			name: "excluded field not masked",
			fields: map[string]interface{}{
				"password":         "shouldBeMasked",
				"allowed_password": "shouldNotBeMasked",
			},
			check: func(t *testing.T, result map[string]interface{}) {
				if result["allowed_password"] != "shouldNotBeMasked" {
					t.Error("excluded field should not be masked")
				}
				masked := result["password"].(string)
				if masked == "shouldBeMasked" {
					t.Error("non-excluded password should be masked")
				}
			},
		},
		{
			name:   "empty fields",
			fields: map[string]interface{}{},
			check: func(t *testing.T, result map[string]interface{}) {
				if len(result) != 0 {
					t.Error("empty fields should return empty result")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskFields(tt.fields, config)
			tt.check(t, result)
		})
	}
}

func TestMaskFieldsWithInclude(t *testing.T) {
	config := Config{
		MaskChar:       "*",
		MaskLength:     4,
		IncludeFields:  []string{"user_id", "account_number"},
		ExcludedFields: []string{},
	}

	tests := []struct {
		name   string
		fields map[string]interface{}
		check  func(t *testing.T, result map[string]interface{})
	}{
		{
			name: "included custom field is masked",
			fields: map[string]interface{}{
				"username":   "ankit",
				"user_id":    "12345678",
				"created_at": "2024-01-01",
			},
			check: func(t *testing.T, result map[string]interface{}) {
				if result["username"] != "ankit" {
					t.Error("username should not be masked")
				}
				if result["created_at"] != "2024-01-01" {
					t.Error("created_at should not be masked")
				}
				masked := result["user_id"].(string)
				if masked == "12345678" {
					t.Error("user_id should be masked")
				}
				if !strings.HasPrefix(masked, "1234") {
					t.Errorf("user_id should start with '1234', got %q", masked)
				}
			},
		},
		{
			name: "multiple included fields",
			fields: map[string]interface{}{
				"username":       "ankit",
				"user_id":        "12345678",
				"account_number": "ACC-9876543210",
			},
			check: func(t *testing.T, result map[string]interface{}) {
				if result["username"] != "ankit" {
					t.Error("username should not be masked")
				}
				userID := result["user_id"].(string)
				if userID == "12345678" {
					t.Error("user_id should be masked")
				}
				accountNum := result["account_number"].(string)
				if accountNum == "ACC-9876543210" {
					t.Error("account_number should be masked")
				}
			},
		},
		{
			name: "included and default sensitive fields",
			fields: map[string]interface{}{
				"user_id":  "12345678",
				"password": "secretPass123",
				"username": "ankit",
			},
			check: func(t *testing.T, result map[string]interface{}) {
				// Both should be masked
				userID := result["user_id"].(string)
				if userID == "12345678" {
					t.Error("user_id should be masked (included field)")
				}
				password := result["password"].(string)
				if password == "secretPass123" {
					t.Error("password should be masked (default sensitive)")
				}
				if result["username"] != "ankit" {
					t.Error("username should not be masked")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskFields(tt.fields, config)
			tt.check(t, result)
		})
	}
}

func TestMaskFieldsPriority(t *testing.T) {
	// Test that ExcludedFields has priority over IncludeFields
	config := Config{
		MaskChar:       "*",
		MaskLength:     4,
		IncludeFields:  []string{"special_field"},
		ExcludedFields: []string{"special_field"},
	}

	fields := map[string]interface{}{
		"special_field": "shouldNotBeMasked",
	}

	result := MaskFields(fields, config)

	if result["special_field"] != "shouldNotBeMasked" {
		t.Error("ExcludedFields should take priority over IncludeFields")
	}
}

func BenchmarkMaskValue(b *testing.B) {
	value := "myVeryLongSecretPasswordThatShouldBeMasked123456789"
	for i := 0; i < b.N; i++ {
		_ = maskValue(value, "*", 4)
	}
}

func BenchmarkMaskFields(b *testing.B) {
	config := DefaultConfig()
	fields := map[string]interface{}{
		"username":     "ankit",
		"password":     "secretPassword123",
		"email":        "ankit@example.com",
		"api_key":      "sk-1234567890abcdef",
		"request_id":   "req-12345",
		"service_name": "user-service",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = MaskFields(fields, config)
	}
}
