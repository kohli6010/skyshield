package agent

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"strings"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"
)

const (
	// AppName identifies the SkyShield application for the ADK runner.
	AppName = "skyshield"
	// DefaultModel is the fallback OpenRouter model used if OPENROUTER_MODEL is unset.
	DefaultModel = "openrouter/free"
)

// SystemPrompt contains the role definition, assessment responsibilities,
// recommendation rules, and output requirements for the claims assessment agent.
//
//go:embed prompt.md
var SystemPrompt string

// InitAgent initializes the OpenRouter Chat Completions model and returns the configured runner.
// Returns an error if OPENROUTER_API_KEY is missing or if initialization fails.
func InitAgent(ctx context.Context) (*runner.Runner, error) {
	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		return nil, errors.New("OPENROUTER_API_KEY environment variable is required")
	}

	modelName := os.Getenv("OPENROUTER_MODEL")
	if modelName == "" {
		modelName = DefaultModel
	}

	m, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		APIKey:  apiKey,
		BaseURL: "https://openrouter.ai/api/v1",
		API:     openaimodel.APIChatCompletions,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize model: %w", err)
	}

	return InitAgentWithModel(m)
}

// InitAgentWithModel initializes the SkyShield claims assessment LLM agent,
// an in-memory session service, and returns the configured runner for the supplied model.
func InitAgentWithModel(m model.LLM) (*runner.Runner, error) {
	if m == nil {
		return nil, errors.New("model cannot be nil")
	}

	assessmentAgent, err := llmagent.New(llmagent.Config{
		Model:       m,
		Name:        "claims_assessment_agent",
		Description: "SkyShield AI Claims Assessment Agent",
		Instruction: SystemPrompt,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize agent: %w", err)
	}

	sessionSvc := session.InMemoryService()
	r, err := runner.New(runner.Config{
		AppName:           AppName,
		Agent:             assessmentAgent,
		SessionService:    sessionSvc,
		AutoCreateSession: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create runner: %w", err)
	}

	return r, nil
}

// RunAgent executes a user message with the provided runner, using the caller-supplied
// session ID. The caller must supply a unique session ID for each independent claim assessment
// to ensure session isolation. Non-final events are ignored, and text is extracted only
// from final responses.
func RunAgent(ctx context.Context, r *runner.Runner, userID, sessionID, message string) (string, error) {
	if r == nil {
		return "", errors.New("runner cannot be nil")
	}
	if strings.TrimSpace(userID) == "" {
		return "", errors.New("userID must not be empty")
	}
	if strings.TrimSpace(sessionID) == "" {
		return "", errors.New("sessionID must not be empty")
	}

	userMsg := genai.NewContentFromText(message, genai.RoleUser)

	var sb strings.Builder
	for event, err := range r.Run(ctx, userID, sessionID, userMsg, agent.RunConfig{}) {
		if err != nil {
			return "", fmt.Errorf("agent run error: %w", err)
		}
		if event == nil || !event.IsFinalResponse() {
			continue
		}
		if event.LLMResponse.Content != nil {
			for _, part := range event.LLMResponse.Content.Parts {
				sb.WriteString(part.Text)
			}
		}
	}

	result := strings.TrimSpace(sb.String())
	if result == "" {
		return "", errors.New("agent produced no textual response")
	}

	return result, nil
}
