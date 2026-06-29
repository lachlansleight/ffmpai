// Package provider defines the LLM abstraction and the structured plan a model
// returns for a natural-language ffmpeg request.
package provider

import (
	"context"
	"fmt"
)

// Supported provider IDs and their display names / default models.
var (
	// IDs is the ordered list of selectable providers.
	IDs = []string{"anthropic", "openai", "gemini"}

	// DisplayName maps a provider ID to a human-readable label.
	DisplayName = map[string]string{
		"anthropic": "Anthropic Claude Opus 4.8",
		"openai":    "OpenAI GPT-5.5",
		"gemini":    "Google Gemini 3.1 Pro",
	}

	// DefaultModel maps a provider ID to its default model string.
	DefaultModel = map[string]string{
		"anthropic": "claude-opus-4-8",
		"openai":    "gpt-5.5",
		"gemini":    "gemini-3.1-pro",
	}
)

// ScriptPlan is the structured output every provider must return.
type ScriptPlan struct {
	// Shell is the interpreter the script targets: "bash" or "powershell".
	Shell string `json:"shell"`
	// Script is the full script body.
	Script string `json:"script"`
	// Explanation is a short, human-readable summary of what the script does.
	Explanation string `json:"explanation"`
	// IsDestructive is true when the operation overwrites or deletes data.
	IsDestructive bool `json:"is_destructive"`
	// DestructiveReason explains why, when IsDestructive is true.
	DestructiveReason string `json:"destructive_reason"`
	// ExternalPaths lists paths the model believes are touched outside the
	// current working directory (the model's self-report; verified locally too).
	ExternalPaths []string `json:"external_paths"`
}

// Request carries the user's prompt plus the local context injected into the
// model prompt so it can resolve globs and target the right shell.
type Request struct {
	Prompt        string
	OS            string
	Shell         string
	Cwd           string
	Files         []string
	FfmpegVersion string
}

// Provider generates a ScriptPlan from a Request.
type Provider interface {
	Name() string
	Generate(ctx context.Context, req Request) (*ScriptPlan, error)
}

// New constructs the provider for the given ID with the supplied API key/model.
func New(id, apiKey, model string) (Provider, error) {
	switch id {
	case "anthropic":
		return &anthropicProvider{apiKey: apiKey, model: model}, nil
	case "openai":
		return &openAIProvider{apiKey: apiKey, model: model}, nil
	case "gemini":
		return &geminiProvider{apiKey: apiKey, model: model}, nil
	default:
		return nil, fmt.Errorf("unknown provider %q", id)
	}
}
