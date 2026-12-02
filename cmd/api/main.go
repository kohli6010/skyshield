package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"skyshield/internal/claims"
	"skyshield/internal/config"
	"skyshield/internal/connection"
	"skyshield/internal/producer"
)

func main() {
	logger := log.New(os.Stdout, "[skyshield-api] ", log.LstdFlags)

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runProducer(sigCtx, logger); err != nil {
		logger.Fatalf("API producer exited with error: %v", err)
	}
}

func locateClaimsCSV() (string, error) {
	for _, base := range []string{"data", "skyshield/data", "../data"} {
		path := filepath.Join(base, "claims.csv")
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("failed to locate claims.csv")
}

func runProducer(ctx context.Context, logger *log.Logger) error {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	claimsCSV, err := locateClaimsCSV()
	if err != nil {
		return err
	}

	claimsList, err := claims.LoadClaims(claimsCSV)
	if err != nil {
		return fmt.Errorf("load claims: %w", err)
	}
	if len(claimsList) == 0 {
		return fmt.Errorf("no claims found in %s", claimsCSV)
	}

	redisClient, err := connection.NewRedisClient(cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logger.Printf("Error closing Redis client: %v", err)
		}
	}()

	p, err := producer.New(redisClient, nil, logger)
	if err != nil {
		return fmt.Errorf("initialize producer: %w", err)
	}

	logger.Printf("Enqueueing claim assessment events (claims=%d, redis=%s)", len(claimsList), cfg.RedisAddr)
	summary, err := p.EnqueueClaims(ctx, claimsList)
	if err != nil {
		return fmt.Errorf("enqueue claims: %w", err)
	}

	logger.Printf("Enqueue summary: total=%d enqueued=%d skipped_completed=%d skipped_duplicate=%d failed=%d",
		summary.TotalClaims, summary.Enqueued, summary.SkippedCompleted, summary.SkippedDuplicate, summary.Failed)
	return nil
}
