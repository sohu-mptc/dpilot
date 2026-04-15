package configuration

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/viper"
	"k8s.io/klog/v2"
)

// EnvConfig holds the application configuration
type EnvConfig struct {
	DpilotDB struct {
		Type           string // postgres, mysql, sqlite
		Host           string
		Port           int
		User           string
		Password       string
		ConnectTimeout int
		SslMode        string
	}
	Jwt struct {
		Secret      string
		ExpireHours int
	}
	Variables *Config
}

func LoadConfig(variables *Config) (*EnvConfig, error) {
	v := viper.New()

	// Set up environment variable support
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Set default values
	v.SetDefault("dpilotDB.type", "sqlite")
	v.SetDefault("dpilotDB.host", "localhost")
	v.SetDefault("dpilotDB.port", 5432)
	v.SetDefault("dpilotDB.user", "postgres")
	v.SetDefault("dpilotDB.password", "")
	v.SetDefault("dpilotDB.connectTimeout", 30)
	v.SetDefault("dpilotDB.sslMode", "disable")
	v.SetDefault("jwt.secret", "your_jwt_secret_here")
	v.SetDefault("jwt.expireHours", 168)

	// Try to load .env file from multiple locations (priority: current dir > parent dir)
	envPaths := []string{
		filepath.Join(variables.WorkRoot, ".env"),       // current directory (server/)
		filepath.Join(variables.WorkRoot, "..", ".env"), // parent directory
	}
	loaded := false
	for _, envPath := range envPaths {
		if err := LoadEnvFile(envPath); err == nil {
			klog.InfoS("## Env Config ##", "fileName", envPath, "status", "loaded")
			loaded = true
			break
		} else {
			klog.InfoS("## Env Config ##", "info", ".env file not found in this location, trying next", "path", envPath)
		}
	}
	if !loaded {
		klog.InfoS("## Env Config ##", "info", "no .env file found in any location, using defaults and environment variables")
	}

	var cfg EnvConfig

	// Bind environment variables explicitly
	if err := bindEnv(v, "dpilotDB.type", "DPILOT_DB_TYPE"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "dpilotDB.host", "DPILOT_DB_HOST"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "dpilotDB.port", "DPILOT_DB_PORT"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "dpilotDB.user", "DPILOT_DB_USER"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "dpilotDB.password", "DPILOT_DB_PASSWORD"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "dpilotDB.connectTimeout", "DPILOT_DB_CONNECT_TIMEOUT"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "dpilotDB.sslMode", "DPILOT_DB_SSL_MODE"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "jwt.secret", "JWT_SECRET"); err != nil {
		return nil, err
	}
	if err := bindEnv(v, "jwt.expireHours", "JWT_EXPIRE_HOURS"); err != nil {
		return nil, err
	}

	// Unmarshal configuration
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	// Additional type conversion for numeric fields (workaround for viper env issue)
	cfg.DpilotDB.Port = getEnvAsInt("DPILOT_DB_PORT", v.GetInt("dpilotDB.port"))
	cfg.DpilotDB.ConnectTimeout = getEnvAsInt("DPILOT_DB_CONNECT_TIMEOUT", v.GetInt("dpilotDB.connectTimeout"))
	cfg.Jwt.ExpireHours = getEnvAsInt("JWT_EXPIRE_HOURS", v.GetInt("jwt.expireHours"))

	// Explicitly read sensitive information from environment variables
	if dbType := os.Getenv("DPILOT_DB_TYPE"); dbType != "" {
		klog.InfoS("Loading database type from env", "DPILOT_DB_TYPE", dbType)
		cfg.DpilotDB.Type = dbType
	} else {
		klog.InfoS("DPILOT_DB_TYPE not set in environment, using default", "default", cfg.DpilotDB.Type)
	}
	if password := os.Getenv("DPILOT_DB_PASSWORD"); password != "" {
		klog.InfoS("Loading password from env", "DPILOT_DB_PASSWORD", "***")
		cfg.DpilotDB.Password = password
	} else {
		klog.InfoS("DPILOT_DB_PASSWORD not set in environment")
	}
	if user := os.Getenv("DPILOT_DB_USER"); user != "" {
		klog.InfoS("Loading user from env", "DPILOT_DB_USER", user)
		cfg.DpilotDB.User = user
	}
	if host := os.Getenv("DPILOT_DB_HOST"); host != "" {
		klog.InfoS("Loading host from env", "DPILOT_DB_HOST", host)
		cfg.DpilotDB.Host = host
	}
	if port := os.Getenv("DPILOT_DB_PORT"); port != "" {
		if val, err := strconv.Atoi(port); err == nil {
			klog.InfoS("Loading port from env", "DPILOT_DB_PORT", val)
			cfg.DpilotDB.Port = val
		}
	}
	if sslMode := os.Getenv("DPILOT_DB_SSL_MODE"); sslMode != "" {
		klog.InfoS("Loading sslMode from env", "DPILOT_DB_SSL_MODE", sslMode)
		cfg.DpilotDB.SslMode = sslMode
	}
	if connectTimeout := os.Getenv("DPILOT_DB_CONNECT_TIMEOUT"); connectTimeout != "" {
		if val, err := strconv.Atoi(connectTimeout); err == nil {
			klog.InfoS("Loading connectTimeout from env", "DPILOT_DB_CONNECT_TIMEOUT", val)
			cfg.DpilotDB.ConnectTimeout = val
		}
	}

	cfg.Variables = variables
	return &cfg, nil
}

func bindEnv(v *viper.Viper, configKey, envKey string) error {
	if err := v.BindEnv(configKey, envKey); err != nil {
		return fmt.Errorf("failed to bind env %s to %s: %w", envKey, configKey, err)
	}
	return nil
}

func getEnvAsInt(key string, defaultValue int) int {
	envValue := viper.GetString(key)
	if envValue == "" {
		return defaultValue
	}
	if val, err := strconv.Atoi(envValue); err == nil {
		return val
	}
	return defaultValue
}

// LoadEnvFile loads environment variables from a .env file
func LoadEnvFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			// Only set if not already set in environment
			// This avoids duplicate logging when .env is pre-loaded
			if _, exists := os.LookupEnv(key); !exists {
				value := strings.TrimSpace(parts[1])
				// Remove quotes if present
				if (strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"")) ||
					(strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'")) {
					value = value[1 : len(value)-1]
				}
				os.Setenv(key, value)
				klog.InfoS("Loaded env var from .env file", "key", key)
			}
		}
	}
	return scanner.Err()
}
