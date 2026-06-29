package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type geminiProvider struct {
	apiKey string
	model  string
}

func (p *geminiProvider) Name() string { return "gemini" }

func (p *geminiProvider) Generate(ctx context.Context, req Request) (*ScriptPlan, error) {
	model := p.model
	if model == "" {
		model = DefaultModel["gemini"]
	}

	body := map[string]any{
		"systemInstruction": map[string]any{
			"parts": []map[string]string{{"text": systemPrompt}},
		},
		"contents": []map[string]any{
			{"role": "user", "parts": []map[string]string{{"text": userPrompt(req)}}},
		},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   geminiSchema(),
		},
	}

	endpoint := fmt.Sprintf(
		"https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		url.PathEscape(model), url.QueryEscape(p.apiKey),
	)

	var resp struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := postJSON(ctx, endpoint, nil, body, &resp); err != nil {
		return nil, fmt.Errorf("gemini request failed: %w", err)
	}
	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("model returned no content")
	}

	var sb strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		sb.WriteString(part.Text)
	}
	var plan ScriptPlan
	if err := json.Unmarshal([]byte(sb.String()), &plan); err != nil {
		return nil, fmt.Errorf("could not parse model output: %w", err)
	}
	return &plan, nil
}

// geminiSchema builds the response schema in Gemini's OpenAPI-subset dialect
// (uppercase type names, no additionalProperties).
func geminiSchema() map[string]any {
	props := map[string]any{
		"shell":              map[string]any{"type": "STRING", "enum": []string{"bash", "powershell"}},
		"script":             map[string]any{"type": "STRING"},
		"explanation":        map[string]any{"type": "STRING"},
		"is_destructive":     map[string]any{"type": "BOOLEAN"},
		"destructive_reason": map[string]any{"type": "STRING"},
		"external_paths":     map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
	}
	return map[string]any{
		"type":       "OBJECT",
		"properties": props,
		"required":   []string{"shell", "script", "explanation", "is_destructive", "destructive_reason", "external_paths"},
	}
}
