package loglib

// Config holds the logger configuration
type Config struct {
	// Level specifies the logging level: "DEBUG", "INFO", "WARN", "ERROR", "FATAL"
	// Default: "INFO"
	Level string

	// MaskChar is the character used for masking sensitive data
	// Default: "*"
	MaskChar string

	// MaskLength specifies how many characters to show at the start
	// Default: 4
	MaskLength int

	// OutputPaths specifies where logs should be written
	// Examples: ["stdout"], ["stdout", "app.log"], ["app.log"]
	// Default: ["stdout"]
	OutputPaths []string

	// ExcludedFields is a list of field names that should NOT be masked
	// even if they contain sensitive keywords
	ExcludedFields []string

	// IncludeFields is a list of additional field names that SHOULD be masked
	// even if they don't match the default sensitive keywords
	// Use this to mask application-specific sensitive fields
	IncludeFields []string
}

// DefaultConfig returns a Config with sensible defaults
func DefaultConfig() Config {
	return Config{
		Level:              "INFO",
		MaskChar:           "*",
		MaskLength:         4,
		OutputPaths:        []string{"stdout"},
		ExcludedFields:     []string{},
		IncludeFields:      []string{},
	}
}

// Validate ensures the config has valid values
func (c *Config) Validate() {
	if c.Level == "" {
		c.Level = "INFO"
	}
	if c.MaskChar == "" {
		c.MaskChar = "*"
	}
	if c.MaskLength < 0 {
		c.MaskLength = 4
	}
	if len(c.OutputPaths) == 0 {
		c.OutputPaths = []string{"stdout"}
	}
	if c.ExcludedFields == nil {
		c.ExcludedFields = []string{}
	}
	if c.IncludeFields == nil {
		c.IncludeFields = []string{}
	}
}
