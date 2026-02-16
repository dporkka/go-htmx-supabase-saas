package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	Environment       string
	Port              string
	AllowedOrigins    []string
	RateLimitRequests int
	RateLimitWindow   time.Duration

	// Supabase configuration
	SupabaseURL      string
	SupabaseKey      string
	SupabaseJWTSecret string

	// Session configuration
	SessionSecret    string
	SessionMaxAge    time.Duration

	// Plugin configuration
	EnabledPlugins   []string
	PluginConfigPath string

	// Email configuration
	SMTPHost         string
	SMTPPort         int
	SMTPUser         string
	SMTPPassword     string
	FromEmail        string

	// Feature flags
	EnableRegistration bool
	EnableOAuth        bool
	OAuthProviders     []string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	_ = godotenv.Load()

	cfg := &Config{
		Environment:        getEnv("ENVIRONMENT", "development"),
		Port:               getEnv("PORT", "8080"),
		AllowedOrigins:     getEnvSlice("ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:8080"}),
		RateLimitRequests:  getEnvInt("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:    getEnvDuration("RATE_LIMIT_WINDOW", time.Minute),
		SupabaseURL:        getEnv("SUPABASE_URL", ""),
		SupabaseKey:        getEnv("SUPABASE_KEY", ""),
		SupabaseJWTSecret:  getEnv("SUPABASE_JWT_SECRET", ""),
		SessionSecret:      getEnv("SESSION_SECRET", "your-secret-key-change-in-production"),
		SessionMaxAge:      getEnvDuration("SESSION_MAX_AGE", 24*time.Hour),
		EnabledPlugins:     getEnvSlice("ENABLED_PLUGINS", []string{"dashboard", "users", "settings"}),
		PluginConfigPath:   getEnv("PLUGIN_CONFIG_PATH", "./plugins/config"),
		SMTPHost:           getEnv("SMTP_HOST", ""),
		SMTPPort:           getEnvInt("SMTP_PORT", 587),
		SMTPUser:           getEnv("SMTP_USER", ""),
		SMTPPassword:       getEnv("SMTP_PASSWORD", ""),
		FromEmail:          getEnv("FROM_EMAIL", "noreply@example.com"),
		EnableRegistration: getEnvBool("ENABLE_REGISTRATION", true),
		EnableOAuth:        getEnvBool("ENABLE_OAUTH", false),
		OAuthProviders:     getEnvSlice("OAUTH_PROVIDERS", []string{}),
	}

	// Validate required configuration
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Validate validates the configuration
func (c *Config) Validate() error {
	var errors []string

	if c.SupabaseURL == "" {
		errors = append(errors, "SUPABASE_URL is required")
	}

	if c.SupabaseKey == "" {
		errors = append(errors, "SUPABASE_KEY is required")
	}

	if c.Environment == "production" {
		if c.SessionSecret == "your-secret-key-change-in-production" {
			errors = append(errors, "SESSION_SECRET must be changed in production")
		}
		if c.SupabaseJWTSecret == "" {
			errors = append(errors, "SUPABASE_JWT_SECRET is required in production")
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration errors: %s", strings.Join(errors, ", "))
	}

	return nil
}

// IsDevelopment returns true if running in development mode
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if running in production mode
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// Helper functions
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getEnvSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
