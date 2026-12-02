package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromEnv_Defaults(t *testing.T) {
	for _, key := range []string{"REDIS_ADDR", "REDIS_PASSWORD", "REDIS_DB", "WORKER_CONCURRENCY", "OUTPUT_CSV_PATH"} {
		t.Setenv(key, "")
	}

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv failed: %v", err)
	}

	if cfg.RedisAddr != "localhost:6379" {
		t.Errorf("expected default RedisAddr localhost:6379, got %q", cfg.RedisAddr)
	}
	if cfg.RedisDB != 0 {
		t.Errorf("expected default RedisDB 0, got %d", cfg.RedisDB)
	}
	if cfg.WorkerConcurrency != 3 {
		t.Errorf("expected default WorkerConcurrency 3, got %d", cfg.WorkerConcurrency)
	}
	if cfg.OutputCSVPath != "output/claim_assessments.csv" {
		t.Errorf("expected default OutputCSVPath output/claim_assessments.csv, got %q", cfg.OutputCSVPath)
	}
}

func TestLoadFromEnv_CustomAndInvalid(t *testing.T) {
	t.Setenv("REDIS_ADDR", "127.0.0.1:6380")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "2")
	t.Setenv("WORKER_CONCURRENCY", "5")
	t.Setenv("OUTPUT_CSV_PATH", "/tmp/results.csv")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv failed: %v", err)
	}

	if cfg.RedisAddr != "127.0.0.1:6380" || cfg.RedisPassword != "secret" || cfg.RedisDB != 2 {
		t.Errorf("unexpected Redis settings: %+v", cfg)
	}
	if cfg.WorkerConcurrency != 5 || cfg.OutputCSVPath != "/tmp/results.csv" {
		t.Errorf("unexpected Config values: %+v", cfg)
	}

	t.Setenv("REDIS_DB", "-1")
	if _, err := LoadFromEnv(); err == nil {
		t.Error("expected error for negative REDIS_DB")
	}

	t.Setenv("REDIS_DB", "0")
	t.Setenv("WORKER_CONCURRENCY", "0")
	if _, err := LoadFromEnv(); err == nil {
		t.Error("expected error for zero WORKER_CONCURRENCY")
	}
}

func TestLoadFromEnv_ReadsDotEnvFile(t *testing.T) {
	tmpDir := t.TempDir()
	envContent := "REDIS_ADDR=redis.local:6381\nWORKER_CONCURRENCY=7\n"
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(envContent), 0o600); err != nil {
		t.Fatalf("failed to write temp .env: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd failed: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir failed: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	for _, key := range []string{"REDIS_ADDR", "WORKER_CONCURRENCY"} {
		origVal, existed := os.LookupEnv(key)
		_ = os.Unsetenv(key)
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, origVal)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv failed: %v", err)
	}
	if cfg.RedisAddr != "redis.local:6381" || cfg.WorkerConcurrency != 7 {
		t.Errorf("expected values from .env, got: %+v", cfg)
	}
}
