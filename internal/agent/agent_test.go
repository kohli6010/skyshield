package agent

import (
	"context"
	"iter"
	"os"
	"strings"
	"testing"

	"google.golang.org/adk/v2/model"
	"google.golang.org/genai"
)

type stubLLM struct {
	responseText string
}

func (s *stubLLM) Name() string { return "stub-llm" }

func (s *stubLLM) GenerateContent(_ context.Context, _ *model.LLMRequest, _ bool) iter.Seq2[*model.LLMResponse, error] {
	return func(yield func(*model.LLMResponse, error) bool) {
		yield(&model.LLMResponse{
			Content:      genai.NewContentFromText(s.responseText, genai.RoleModel),
			TurnComplete: true,
		}, nil)
	}
}

func TestSystemPrompt_Loaded(t *testing.T) {
	if strings.TrimSpace(SystemPrompt) == "" {
		t.Fatal("expected SystemPrompt to be loaded from prompt.md, got empty string")
	}

	expectedPhrases := []string{
		"SkyShield AI Claims Assessment Agent",
		"APPROVE",
		"REJECT",
		"FORWARDED_TO_HUMAN",
		"ELIGIBLE",
		"INELIGIBLE",
		"INDETERMINATE",
		"ClaimRecommendation",
		"potential_policy_benefit_amount_usd",
		"applicable_policy_clauses",
		"evidence_analysis",
		"PENDING_HUMAN_REVIEW",
	}

	for _, phrase := range expectedPhrases {
		if !strings.Contains(SystemPrompt, phrase) {
			t.Errorf("expected SystemPrompt to contain %q", phrase)
		}
	}
}

func TestInitAgent_MissingAPIKey(t *testing.T) {
	origKey := os.Getenv("OPENROUTER_API_KEY")
	t.Cleanup(func() {
		os.Setenv("OPENROUTER_API_KEY", origKey)
	})

	os.Unsetenv("OPENROUTER_API_KEY")

	ctx := context.Background()
	_, err := InitAgent(ctx)
	if err == nil {
		t.Fatal("expected error when OPENROUTER_API_KEY is missing, got nil")
	}

	if !strings.Contains(err.Error(), "OPENROUTER_API_KEY") {
		t.Fatalf("expected error mentioning OPENROUTER_API_KEY, got: %v", err)
	}
}

func TestInitAgentWithModel_NilModel(t *testing.T) {
	if _, err := InitAgentWithModel(nil); err == nil {
		t.Fatal("expected error when model is nil, got nil")
	}
}

func TestRunAgent_WithMockModel(t *testing.T) {
	r, err := InitAgentWithModel(&stubLLM{responseText: "mock response"})
	if err != nil {
		t.Fatalf("InitAgentWithModel failed: %v", err)
	}

	resp, err := RunAgent(context.Background(), r, "user-1", "session-1", "hello")
	if err != nil {
		t.Fatalf("RunAgent failed: %v", err)
	}
	if resp != "mock response" {
		t.Fatalf("expected %q, got %q", "mock response", resp)
	}
}

func TestRunAgent_Validation(t *testing.T) {
	ctx := context.Background()

	// Nil runner
	_, err := RunAgent(ctx, nil, "user-1", "session-1", "hello")
	if err == nil {
		t.Fatal("expected error when runner is nil, got nil")
	}

	// Empty userID
	_, err = RunAgent(ctx, nil, "", "session-1", "hello")
	if err == nil {
		t.Fatal("expected error when userID is empty, got nil")
	}

	// Empty sessionID
	_, err = RunAgent(ctx, nil, "user-1", "", "hello")
	if err == nil {
		t.Fatal("expected error when sessionID is empty, got nil")
	}
}
