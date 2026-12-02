package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultRedisAddr         = "localhost:6379"
	defaultRedisDB           = 0
	defaultWorkerConcurrency = 3
	defaultOutputCSVPath     = "output/claim_assessments.csv"
)

// Config holds runtime settings for Redis connectivity, workers, and CSV output.
type Config struct {
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	WorkerConcurrency int
	OutputCSVPath     string
}

// LoadFromEnv loads optional .env files (".env", "../.env") without overriding
// existing environment variables, then reads runtime configuration with defaults.
func LoadFromEnv() (Config, error) {
	// Missing .env files are ignored when configuration is supplied via process env.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	cfg := Config{
		RedisAddr:         defaultRedisAddr,
		RedisDB:           defaultRedisDB,
		WorkerConcurrency: defaultWorkerConcurrency,
		OutputCSVPath:     defaultOutputCSVPath,
	}

	if addr := strings.TrimSpace(os.Getenv("REDIS_ADDR")); addr != "" {
		cfg.RedisAddr = addr
	}

	cfg.RedisPassword = os.Getenv("REDIS_PASSWORD")

	if dbStr := strings.TrimSpace(os.Getenv("REDIS_DB")); dbStr != "" {
		db, err := strconv.Atoi(dbStr)
		if err != nil || db < 0 {
			return Config{}, fmt.Errorf("invalid REDIS_DB %q: must be a non-negative integer", dbStr)
		}
		cfg.RedisDB = db
	}

	if concStr := strings.TrimSpace(os.Getenv("WORKER_CONCURRENCY")); concStr != "" {
		conc, err := strconv.Atoi(concStr)
		if err != nil || conc <= 0 {
			return Config{}, fmt.Errorf("invalid WORKER_CONCURRENCY %q: must be a positive integer", concStr)
		}
		cfg.WorkerConcurrency = conc
	}

	if outPath := strings.TrimSpace(os.Getenv("OUTPUT_CSV_PATH")); outPath != "" {
		cfg.OutputCSVPath = outPath
	}

	return cfg, nil
}
