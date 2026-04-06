package config

import (
	"os"
	"strings"
	"testing"
)

func TestLogLevel_String(t *testing.T) {
	tests := []struct {
		level LogLevel
		want  string
	}{
		{LogLevelDebug, "debug"},
		{LogLevelInfo, "info"},
		{LogLevelWarn, "warn"},
		{LogLevelError, "error"},
		{LogLevel(99), "unknown"},
	}

	for _, tt := range tests {
		if got := tt.level.String(); got != tt.want {
			t.Errorf("LogLevel(%d).String() = %v, want %v", tt.level, got, tt.want)
		}
	}
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input string
		want  LogLevel
	}{
		{"debug", LogLevelDebug},
		{"DEBUG", LogLevelDebug},
		{"dbg", LogLevelDebug},
		{"info", LogLevelInfo},
		{"INFO", LogLevelInfo},
		{"", LogLevelInfo},
		{"warn", LogLevelWarn},
		{"warning", LogLevelWarn},
		{"WARN", LogLevelWarn},
		{"error", LogLevelError},
		{"err", LogLevelError},
		{"ERROR", LogLevelError},
		{"unknown", LogLevelInfo},
		{"  debug  ", LogLevelDebug},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := parseLogLevel(tt.input)
			if got != tt.want {
				t.Errorf("parseLogLevel(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestGetEnvOrDefault(t *testing.T) {
	const testKey = "TEST_ENV_VAR_FOR_CONFIG"

	_ = os.Unsetenv(testKey)
	got := getEnvOrDefault(testKey, "default")
	if got != "default" {
		t.Errorf("getEnvOrDefault() = %v, want 'default'", got)
	}

	_ = os.Setenv(testKey, "custom")
	defer func() { _ = os.Unsetenv(testKey) }()
	got = getEnvOrDefault(testKey, "default")
	if got != "custom" {
		t.Errorf("getEnvOrDefault() = %v, want 'custom'", got)
	}
}

func TestConfig_Validate_MissingBotToken(t *testing.T) {
	c := &Config{
		DatabaseDSN: "sqlite:lifeos.db",
	}

	err := c.Validate()
	if err == nil {
		t.Fatal("Validate() should fail without bot token")
	}
	if !strings.Contains(err.Error(), "TELEGRAM_BOT_TOKEN") {
		t.Errorf("Error should mention TELEGRAM_BOT_TOKEN, got: %v", err)
	}
}

func TestConfig_Validate_InvalidDSN(t *testing.T) {
	c := &Config{
		BotToken:    "test_token",
		DatabaseDSN: "postgres://localhost",
	}

	err := c.Validate()
	if err == nil {
		t.Fatal("Validate() should fail with non-sqlite DSN")
	}
	if !strings.Contains(err.Error(), "sqlite") {
		t.Errorf("Error should mention sqlite, got: %v", err)
	}
}

func TestConfig_Validate_Valid(t *testing.T) {
	c := &Config{
		BotToken:    "test_token",
		DatabaseDSN: "sqlite:lifeos.db",
		LogLevel:    LogLevelInfo,
	}

	err := c.Validate()
	if err != nil {
		t.Errorf("Validate() error = %v", err)
	}
}

func TestConfig_Validate_WithOptionalFields(t *testing.T) {
	c := &Config{
		BotToken:       "test_token",
		DatabaseDSN:    "sqlite:lifeos.db",
		LogLevel:       LogLevelDebug,
		OpenWeatherAPI: "weather_key",
	}

	err := c.Validate()
	if err != nil {
		t.Errorf("Validate() error = %v", err)
	}
}

func TestConfig_GetLogLevel(t *testing.T) {
	c := &Config{LogLevel: LogLevelDebug}
	if c.GetLogLevel() != LogLevelDebug {
		t.Errorf("GetLogLevel() = %v, want LogLevelDebug", c.GetLogLevel())
	}
}

func TestNewConfig_MissingBotToken(t *testing.T) {
	_ = os.Unsetenv("TELEGRAM_BOT_TOKEN")

	_, err := NewConfig()
	if err == nil {
		t.Fatal("NewConfig() should fail without TELEGRAM_BOT_TOKEN")
	}
}

func TestNewConfig_ValidEnv(t *testing.T) {
	_ = os.Setenv("TELEGRAM_BOT_TOKEN", "test_token")
	_ = os.Setenv("DATABASE_DSN", "sqlite:test.db")
	_ = os.Setenv("LOG_LEVEL", "debug")
	defer func() {
		_ = os.Unsetenv("TELEGRAM_BOT_TOKEN")
		_ = os.Unsetenv("DATABASE_DSN")
		_ = os.Unsetenv("LOG_LEVEL")
	}()

	c, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if c.BotToken != "test_token" {
		t.Errorf("BotToken = %v, want test_token", c.BotToken)
	}
	if c.DatabaseDSN != "sqlite:test.db" {
		t.Errorf("DatabaseDSN = %v, want sqlite:test.db", c.DatabaseDSN)
	}
	if c.LogLevel != LogLevelDebug {
		t.Errorf("LogLevel = %v, want LogLevelDebug", c.LogLevel)
	}
}

func TestNewConfig_DefaultDSN(t *testing.T) {
	_ = os.Setenv("TELEGRAM_BOT_TOKEN", "test_token")
	_ = os.Unsetenv("DATABASE_DSN")
	defer func() { _ = os.Unsetenv("TELEGRAM_BOT_TOKEN") }()

	c, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if c.DatabaseDSN != "sqlite:lifeos.db?cache=shared&mode=rwc" {
		t.Errorf("DatabaseDSN = %v, want default", c.DatabaseDSN)
	}
}

func TestNewConfig_DefaultLogLevel(t *testing.T) {
	_ = os.Setenv("TELEGRAM_BOT_TOKEN", "test_token")
	_ = os.Unsetenv("LOG_LEVEL")
	defer func() { _ = os.Unsetenv("TELEGRAM_BOT_TOKEN") }()

	c, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}

	if c.LogLevel != LogLevelInfo {
		t.Errorf("LogLevel = %v, want LogLevelInfo", c.LogLevel)
	}
}

func TestConfigValidator_ValidateConfig(t *testing.T) {
	v := &ConfigValidator{}

	_ = os.Setenv("TEST_VAR_A", "value")
	_ = os.Setenv("TEST_VAR_B", "value")
	defer func() {
		_ = os.Unsetenv("TEST_VAR_A")
		_ = os.Unsetenv("TEST_VAR_B")
	}()

	err := v.ValidateConfig([]string{"TEST_VAR_A", "TEST_VAR_B"})
	if err != nil {
		t.Errorf("ValidateConfig() error = %v", err)
	}

	err = v.ValidateConfig([]string{"TEST_VAR_A", "TEST_VAR_MISSING"})
	if err == nil {
		t.Fatal("ValidateConfig() should fail for missing var")
	}
	if !strings.Contains(err.Error(), "TEST_VAR_MISSING") {
		t.Errorf("Error should mention missing var, got: %v", err)
	}
}

func TestLoadEnvConfig(t *testing.T) {
	_ = os.Setenv("TELEGRAM_BOT_TOKEN", "env_token")
	_ = os.Setenv("LOG_LEVEL", "debug")
	defer func() {
		_ = os.Unsetenv("TELEGRAM_BOT_TOKEN")
		_ = os.Unsetenv("LOG_LEVEL")
	}()

	c := LoadEnvConfig()

	if c.BotToken != "env_token" {
		t.Errorf("BotToken = %v, want env_token", c.BotToken)
	}
	if c.LogLevel != "debug" {
		t.Errorf("LogLevel = %v, want debug", c.LogLevel)
	}
	if c.DatabaseDSN != "sqlite:lifeos.db?cache=shared&mode=rwc" {
		t.Errorf("DatabaseDSN = %v, want default", c.DatabaseDSN)
	}
}

func TestEnvConfig_ToConfig(t *testing.T) {
	_ = os.Setenv("TELEGRAM_BOT_TOKEN", "env_token")
	_ = os.Setenv("DATABASE_DSN", "sqlite:test.db")
	defer func() {
		_ = os.Unsetenv("TELEGRAM_BOT_TOKEN")
		_ = os.Unsetenv("DATABASE_DSN")
	}()

	env := LoadEnvConfig()
	c, err := env.ToConfig()
	if err != nil {
		t.Fatalf("ToConfig() error = %v", err)
	}

	if c.BotToken != "env_token" {
		t.Errorf("BotToken = %v, want env_token", c.BotToken)
	}
}

func TestEnvConfig_ToConfig_Invalid(t *testing.T) {
	_ = os.Unsetenv("TELEGRAM_BOT_TOKEN")

	env := LoadEnvConfig()
	_, err := env.ToConfig()
	if err == nil {
		t.Fatal("ToConfig() should fail without bot token")
	}
}
