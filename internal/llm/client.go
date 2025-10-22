package llm

import (
	"fmt"

	"github.com/spf13/viper"
)

// LLMClient defines the minimal interface our CLI uses
type LLMClient interface {
	Chat(prompt string) (string, error)
	Embed(text string) ([]float32, error)
}

// NewClientFromConfig returns an LLMClient based on config/env.
func NewClientFromConfig() (LLMClient, error) {
	provider := viper.GetString("provider")
	model := viper.GetString("model")

	switch provider {
	case "ollama":
		if model == "" {
			model = "llama3" // sensible default
		}
		return NewOllama(model), nil
	case "openai", "":
		apiKey := viper.GetString("openai_api_key")
		if apiKey == "" {
			return nil, fmt.Errorf("missing OPENAI_API_KEY or AI_DEV_OPENAI_API_KEY")
		}
		if model == "" {
			model = "gpt-4o-mini"
		}
		return NewOpenAI(apiKey, model), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}
