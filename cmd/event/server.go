package main

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/hibiken/asynq"
	"skyshield/internal/config"
	"skyshield/internal/connection"
)

// newWorkerServer configures the Asynq worker server with concurrency,
// graceful shutdown timeout, and failure/archive logging.
func newWorkerServer(ctx context.Context, cfg config.Config, logger *log.Logger) *asynq.Server {
	return asynq.NewServer(connection.RedisConnOpt(cfg), asynq.Config{
		Concurrency:     cfg.WorkerConcurrency,
		ShutdownTimeout: 30 * time.Second,
		BaseContext:     func() context.Context { return ctx },
		ErrorHandler: asynq.ErrorHandlerFunc(func(taskCtx context.Context, task *asynq.Task, err error) {
			retried, _ := asynq.GetRetryCount(taskCtx)
			maxRetry, _ := asynq.GetMaxRetry(taskCtx)
			if errors.Is(err, asynq.SkipRetry) || retried >= maxRetry {
				logger.Printf("ERROR: task archived (type=%s, retries=%d/%d): %v", task.Type(), retried, maxRetry, err)
				return
			}
			logger.Printf("WARN: task failed and scheduled for retry (type=%s, retry=%d/%d): %v", task.Type(), retried+1, maxRetry, err)
		}),
	})
}
