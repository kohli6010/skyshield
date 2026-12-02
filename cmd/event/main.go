package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"skyshield/internal/agent"
	"skyshield/internal/config"
	"skyshield/internal/connection"
	"skyshield/internal/storage"
)

func main() {
	logger := log.New(os.Stdout, "[skyshield-event] ", log.LstdFlags)

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runWorker(sigCtx, logger); err != nil {
		logger.Fatalf("Event worker exited with error: %v", err)
	}
}

func runWorker(ctx context.Context, logger *log.Logger) error {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	data, err := loadDatasets()
	if err != nil {
		return err
	}

	runner, err := agent.InitAgent(ctx)
	if err != nil {
		return fmt.Errorf("initialize ADK agent: %w", err)
	}

	// Verify Redis connectivity before starting workers.
	client, err := connection.NewRedisClient(cfg)
	if err != nil {
		return err
	}
	_ = client.Close()

	writer, err := storage.NewCSVWriter(cfg.OutputCSVPath)
	if err != nil {
		return fmt.Errorf("initialize CSV writer: %w", err)
	}
	defer func() {
		logger.Println("Flushing and closing CSV writer...")
		if err := writer.Close(); err != nil {
			logger.Printf("Error closing CSV writer: %v", err)
		}
	}()

	mux, err := newMux(data, runner, writer, logger)
	if err != nil {
		return err
	}

	srv := newWorkerServer(ctx, cfg, logger)
	if err := srv.Start(mux); err != nil {
		return fmt.Errorf("start Asynq worker server: %w", err)
	}

	logger.Printf("Event worker listening (concurrency=%d, redis=%s, output=%s). Press Ctrl+C to stop.",
		cfg.WorkerConcurrency, cfg.RedisAddr, cfg.OutputCSVPath)

	<-ctx.Done()
	logger.Println("Shutdown signal received; stopping new work and waiting for active assessments...")
	srv.Shutdown()

	inspector := connection.NewRedisInspector(cfg)
	defer inspector.Close()
	if info, err := inspector.GetQueueInfo("default"); err == nil && info.Archived > 0 {
		logger.Printf("WARNING: %d task(s) are in the Asynq archive queue and require inspection", info.Archived)
	}

	return nil
}
