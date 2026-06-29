package provider

import (
	"context"
	"encoding/json"
	"fmt"
)

type openAIProvider struct {
	apiKey string
	model  string
}

func (p *openAIProvider) Name() string { return "openai" }

func (p *openAIProvider) Generate(ctx context.Context, req Request) (*ScriptPlan, error) {
	model := p.model
	if model == "" {
		model = DefaultModel["openai"]
	}

	body := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt(req)},
		},
		"response_format": map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   "script_plan",
				"strict": true,
				"schema": jsonSchema(),
			},
		},
	}

	var resp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	headers := map[string]string{"Authorization": "Bearer " + p.apiKey}
	if err := postJSON(ctx, "https://api.openai.com/v1/chat/completions", headers, body, &resp); err != nil {
		return nil, fmt.Errorf("openai request failed: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("model returned no choices")
	}

	var plan ScriptPlan
	if err := json.Unmarshal([]byte(resp.Choices[0].Message.Content), &plan); err != nil {
		return nil, fmt.Errorf("could not parse model output: %w", err)
	}
	return &plan, nil
}
