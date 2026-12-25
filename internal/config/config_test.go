package config

import (
	"strings"
	"testing"
	"time"
)

func setValidTestEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("SERVICE_NAME", "")
	t.Setenv("APP_ENV", "development")
	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("PLATFORM_AUTH_TOKEN", "")
}

func TestLoadRejectsMalformedDurationEnvironmentValues(t *testing.T) {
	durationVariables := []string{
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"SHUTDOWN_TIMEOUT",
		"SECURITY_SCAN_INTERVAL",
	}

	for _, variable := range durationVariables {
		t.Run(variable, func(t *testing.T) {
			setValidTestEnvironment(t)
			for _, key := range durationVariables {
				t.Setenv(key, "")
			}
			t.Setenv(variable, "not-a-duration")

			_, err := Load("test-service")
			if err == nil {
				t.Fatalf("Load() error = nil, want malformed %s to be rejected", variable)
			}
			if !strings.Contains(err.Error(), variable) {
				t.Fatalf("Load() error = %q, want it to mention %s", err, variable)
			}
		})
	}
}

func TestLoadUsesDefaultDurationsWhenUnset(t *testing.T) {
	setValidTestEnvironment(t)
	for _, key := range []string{
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"SHUTDOWN_TIMEOUT",
		"SECURITY_SCAN_INTERVAL",
	} {
		t.Setenv(key, "")
	}

	cfg, err := Load("test-service")
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	tests := []struct {
		name string
		got  time.Duration
		want time.Duration
	}{
		{"read timeout", cfg.ReadTimeout, 10 * time.Second},
		{"write timeout", cfg.WriteTimeout, 15 * time.Second},
		{"shutdown timeout", cfg.ShutdownTimeout, 10 * time.Second},
		{"scan interval", cfg.ScanInterval, 30 * time.Second},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.got != test.want {
				t.Errorf("duration = %s, want %s", test.got, test.want)
			}
		})
	}
}

func TestLoadParsesConfiguredDurations(t *testing.T) {
	setValidTestEnvironment(t)
	values := map[string]string{
		"HTTP_READ_TIMEOUT":      "2s",
		"HTTP_WRITE_TIMEOUT":     "3s",
		"SHUTDOWN_TIMEOUT":       "4s",
		"SECURITY_SCAN_INTERVAL": "5m",
	}
	for key, value := range values {
		t.Setenv(key, value)
	}

	cfg, err := Load("test-service")
	if err != nil {
		t.Fatalf("Load() error = %v, want nil", err)
	}

	if cfg.ReadTimeout != 2*time.Second {
		t.Errorf("ReadTimeout = %s, want 2s", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 3*time.Second {
		t.Errorf("WriteTimeout = %s, want 3s", cfg.WriteTimeout)
	}
	if cfg.ShutdownTimeout != 4*time.Second {
		t.Errorf("ShutdownTimeout = %s, want 4s", cfg.ShutdownTimeout)
	}
	if cfg.ScanInterval != 5*time.Minute {
		t.Errorf("ScanInterval = %s, want 5m", cfg.ScanInterval)
	}
}

func TestLoadRejectsNonPositiveDurationValues(t *testing.T) {
	variables := []string{"HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "SHUTDOWN_TIMEOUT", "SECURITY_SCAN_INTERVAL"}
	for _, variable := range variables {
		for _, value := range []string{"0s", "-1s"} {
			t.Run(variable+"/"+value, func(t *testing.T) {
				setValidTestEnvironment(t)
				for _, key := range variables {
					t.Setenv(key, "")
				}
				t.Setenv(variable, value)
				_, err := Load("test-service")
				if err == nil {
					t.Fatalf("Load() accepted %s=%s", variable, value)
				}
				if !strings.Contains(err.Error(), variable) {
					t.Fatalf("error %q does not identify %s", err, variable)
				}
			})
		}
	}
}
