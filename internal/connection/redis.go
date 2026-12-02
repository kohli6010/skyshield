package connection

import (
	"fmt"

	"github.com/hibiken/asynq"
	"skyshield/internal/config"
)

// RedisConnOpt builds Asynq Redis connection options from application config.
func RedisConnOpt(cfg config.Config) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	}
}

// NewRedisClient creates an Asynq client and verifies connectivity with Ping.
func NewRedisClient(cfg config.Config) (*asynq.Client, error) {
	client := asynq.NewClient(RedisConnOpt(cfg))
	if err := client.Ping(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("connect to Redis at %s: %w", cfg.RedisAddr, err)
	}
	return client, nil
}

// NewRedisInspector creates an Asynq inspector for monitoring queue state.
func NewRedisInspector(cfg config.Config) *asynq.Inspector {
	return asynq.NewInspector(RedisConnOpt(cfg))
}
