//go:build integration

package agent

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestInitAndRunAgent_Integration(t *testing.T) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		t.Skip("skipping integration test: OPENROUTER_API_KEY not configured")
	}

	ctx := context.Background()
	r, err := InitAgent(ctx)
	if err != nil {
		t.Fatalf("InitAgent failed: %v", err)
	}

	sessionID := "test-session-integration-1"
	userID := "test-user-1"
	prompt := "Say hello in exactly 3 words."

	resp, err := RunAgent(ctx, r, userID, sessionID, prompt)
	if err != nil {
		t.Fatalf("RunAgent failed: %v", err)
	}

	if strings.TrimSpace(resp) == "" {
		t.Fatal("expected non-empty response from agent, got empty string")
	}

	t.Logf("Received agent response: %s", resp)
}
