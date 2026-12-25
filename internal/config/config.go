package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServiceName     string
	Environment     string
	HTTPAddr        string
	LogLevel        string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	AuthToken       string
	ScanInterval    time.Duration
}

func Load(defaultServiceName string) (Config, error) {
	readTimeout, err := getDurationEnv("HTTP_READ_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	writeTimeout, err := getDurationEnv("HTTP_WRITE_TIMEOUT", 15*time.Second)
	if err != nil {
		return Config{}, err
	}
	shutdownTimeout, err := getDurationEnv("SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return Config{}, err
	}
	scanInterval, err := getDurationEnv("SECURITY_SCAN_INTERVAL", 30*time.Second)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		ServiceName:     getEnv("SERVICE_NAME", defaultServiceName),
		Environment:     strings.ToLower(getEnv("APP_ENV", "development")),
		HTTPAddr:        getEnv("HTTP_ADDR", ":8080"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		ReadTimeout:     readTimeout,
		WriteTimeout:    writeTimeout,
		ShutdownTimeout: shutdownTimeout,
		AuthToken:       strings.TrimSpace(os.Getenv("PLATFORM_AUTH_TOKEN")),
		ScanInterval:    scanInterval,
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.ServiceName) == "" {
		return fmt.Errorf("SERVICE_NAME must not be empty")
	}

	switch c.Environment {
	case "development", "staging", "production":
	default:
		return fmt.Errorf("invalid APP_ENV %q: must be development, staging, or production", c.Environment)
	}

	if err := validateListenAddr(c.HTTPAddr); err != nil {
		return fmt.Errorf("invalid HTTP_ADDR: %w", err)
	}

	if c.ReadTimeout <= 0 {
		return fmt.Errorf("HTTP_READ_TIMEOUT must be positive")
	}
	if c.WriteTimeout <= 0 {
		return fmt.Errorf("HTTP_WRITE_TIMEOUT must be positive")
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("SHUTDOWN_TIMEOUT must be positive")
	}
	if c.ScanInterval <= 0 {
		return fmt.Errorf("SECURITY_SCAN_INTERVAL must be positive")
	}

	if c.Environment == "production" && len(c.AuthToken) < 16 {
		return fmt.Errorf("PLATFORM_AUTH_TOKEN must be at least 16 characters in production")
	}

	return nil
}

func validateListenAddr(addr string) error {
	idx := strings.LastIndex(addr, ":")
	if idx == -1 || idx == len(addr)-1 {
		return fmt.Errorf("missing port in %q", addr)
	}

	port, err := strconv.Atoi(addr[idx+1:])
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}

	return nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}

	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid %s duration: %w", key, err)
	}
	return d, nil
}
