package ai

import (
	"context"
	"fmt"
	"os"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
	Stream(ctx context.Context, prompt string, onChunk func(string)) error
	StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error
}

type ProviderConfig struct {
	Provider     string
	Model        string
	OllamaHost   string
	AnthropicKey string
}

func NewProvider(cfg ProviderConfig) (Provider, error) {
	provider := coalesce(cfg.Provider, os.Getenv("AI_PROVIDER"), "ollama")
	model := coalesce(cfg.Model, os.Getenv("AI_MODEL"), "llama3")

	switch provider {
	case "anthropic":
		apiKey := coalesce(cfg.AnthropicKey, os.Getenv("ANTHROPIC_API_KEY"), "")
		if apiKey == "" {
			return nil, fmt.Errorf("anthropic API key required: set in settings or ANTHROPIC_API_KEY env var")
		}
		return NewAnthropicProvider(model, apiKey), nil
	default:
		host := coalesce(cfg.OllamaHost, os.Getenv("OLLAMA_HOST"), "http://localhost:11434")
		return NewOllamaProvider(model, host), nil
	}
}

func coalesce(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
