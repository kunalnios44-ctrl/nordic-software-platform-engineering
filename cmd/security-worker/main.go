package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/config"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/logging"
)

const (
	serviceName       = "security-worker"
	defaultPolicyPath = "security/policies"
)

// main periodically validates OPA policy files and scans the configured
// container image. OPA and Trivy must be installed in the worker environment.
func main() {
	cfg, err := config.Load(serviceName)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	logger := logging.New(cfg.ServiceName, cfg.LogLevel, os.Stdout)
	policyDir := strings.TrimSpace(os.Getenv("OPA_POLICY_DIR"))
	if policyDir == "" {
		policyDir = defaultPolicyPath
	}

	image := strings.TrimSpace(os.Getenv("CONTAINER_IMAGE"))
	if image == "" {
		logger.Error("CONTAINER_IMAGE must be set; refusing to start without a scan target")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info(
		"security worker started",
		"policy_directory", policyDir,
		"container_image", image,
		"scan_interval", cfg.ScanInterval,
	)

	runScanCycle(ctx, logger, policyDir, image)

	ticker := time.NewTicker(cfg.ScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("security worker stopping")
			return
		case <-ticker.C:
			runScanCycle(ctx, logger, policyDir, image)
		}
	}
}

func runScanCycle(ctx context.Context, logger interface {
	Info(string, ...any)
	Error(string, ...any)
}, policyDir, image string) {
	logger.Info("security scan cycle started")

	policyErr := validatePolicies(ctx, policyDir)
	if policyErr != nil {
		logger.Error("OPA policy validation failed", "error", policyErr)
	} else {
		logger.Info("OPA policy validation completed")
	}

	imageErr := scanContainerImage(ctx, image)
	if imageErr != nil {
		logger.Error("container image scan failed", "image", image, "error", imageErr)
	} else {
		logger.Info("container image scan completed", "image", image)
	}

	if err := errors.Join(policyErr, imageErr); err != nil {
		logger.Error("security scan cycle completed with failures", "error", err)
		return
	}

	logger.Info("security scan cycle completed successfully")
}

func validatePolicies(ctx context.Context, policyDir string) error {
	info, err := os.Stat(policyDir)
	if err != nil {
		return fmt.Errorf("inspect policy directory %q: %w", policyDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("policy path %q is not a directory", policyDir)
	}

	hasPolicy := false
	err = filepath.WalkDir(policyDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() && filepath.Ext(path) == ".rego" {
			hasPolicy = true
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("find Rego policy files: %w", err)
	}
	if !hasPolicy {
		return fmt.Errorf("no .rego policy files found in %q", policyDir)
	}

	return runCommand(ctx, "opa", "check", "--strict", policyDir)
}

func scanContainerImage(ctx context.Context, image string) error {
	if strings.TrimSpace(image) == "" {
		return fmt.Errorf("container image must not be empty")
	}

	return runCommand(
		ctx,
		"trivy",
		"image",
		"--exit-code", "1",
		"--severity", "HIGH,CRITICAL",
		"--no-progress",
		image,
	)
}

func runCommand(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		details := strings.TrimSpace(string(output))
		if details == "" {
			return fmt.Errorf("run %s: %w", name, err)
		}
		return fmt.Errorf("run %s: %w: %s", name, err, details)
	}
	return nil
}
