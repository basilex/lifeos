package config

import (
	"fmt"
	"os"
	"strings"
)

// Config зберігає конфігурацію додатка
type Config struct {
	BotToken       string
	DatabaseDSN    string
	LogLevel       LogLevel
	OpenWeatherAPI string
}

// LogLevel визначає рівень логуювання
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

// String повертає рядкове представлення рівня логів
func (l LogLevel) String() string {
	switch l {
	case LogLevelDebug:
		return "debug"
	case LogLevelInfo:
		return "info"
	case LogLevelWarn:
		return "warn"
	case LogLevelError:
		return "error"
	default:
		return "unknown"
	}
}

// NewConfig створює нову конфігурацію з оточення
func NewConfig() (*Config, error) {
	config := &Config{
		BotToken:       os.Getenv("TELEGRAM_BOT_TOKEN"),
		DatabaseDSN:    getEnvOrDefault("DATABASE_DSN", "sqlite:lifeos.db?cache=shared&mode=rwc"),
		LogLevel:       parseLogLevel(os.Getenv("LOG_LEVEL")),
		OpenWeatherAPI: os.Getenv("OPENWEATHERMAP_API_KEY"),
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// Validate перевіряє валідність конфігурації
func (c *Config) Validate() error {
	if c.BotToken == "" {
		return fmt.Errorf("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	if !strings.HasPrefix(c.DatabaseDSN, "sqlite:") {
		return fmt.Errorf("DATABASE_DSN must start with sqlite")
	}

	return nil
}

// GetLogLevel повертає рівень логів для slog
func (c *Config) GetLogLevel() LogLevel {
	return c.LogLevel
}

// parseLogLevel парсить рядковий рівень логів у enum
func parseLogLevel(levelStr string) LogLevel {
	switch strings.ToLower(strings.TrimSpace(levelStr)) {
	case "debug", "dbg":
		return LogLevelDebug
	case "warn", "warning":
		return LogLevelWarn
	case "error", "err":
		return LogLevelError
	case "", "info":
		fallthrough
	default:
		return LogLevelInfo
	}
}

// getEnvOrDefault повертає значення з оточення або дефолтне значення
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// ConfigValidator валідує конфігурацію
type ConfigValidator struct{}

// ValidateConfig перевіряє всі необхідні змінні оточення
func (v *ConfigValidator) ValidateConfig(envVars []string) error {
	var missing []string

	for _, envVar := range envVars {
		if value := os.Getenv(envVar); value == "" {
			missing = append(missing, envVar)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ", "))
	}

	return nil
}

// EnvConfig зберігає конфігурацію з оточення для тестування
type EnvConfig struct {
	BotToken       string
	DatabaseDSN    string
	LogLevel       string
	OpenWeatherAPI string
}

// LoadEnvConfig завантажує конфігурацію з оточення без валідації
func LoadEnvConfig() *EnvConfig {
	return &EnvConfig{
		BotToken:       os.Getenv("TELEGRAM_BOT_TOKEN"),
		DatabaseDSN:    getEnvOrDefault("DATABASE_DSN", "sqlite:lifeos.db?cache=shared&mode=rwc"),
		LogLevel:       os.Getenv("LOG_LEVEL"),
		OpenWeatherAPI: os.Getenv("OPENWEATHERMAP_API_KEY"),
	}
}

// ToConfig конвертує EnvConfig у Config
func (e *EnvConfig) ToConfig() (*Config, error) {
	return NewConfig()
}
