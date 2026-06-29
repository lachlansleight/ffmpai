package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type anthropicProvider struct {
	apiKey string
	model  string
}

func (p *anthropicProvider) Name() string { return "anthropic" }

func (p *anthropicProvider) Generate(ctx context.Context, req Request) (*ScriptPlan, error) {
	client := anthropic.NewClient(option.WithAPIKey(p.apiKey))

	schema := jsonSchema()
	tool := anthropic.ToolParam{
		Name:        "emit_script",
		Description: anthropic.String("Return the ffmpeg script and its safety metadata."),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: schema["properties"],
			Required:   schema["required"].([]string),
		},
	}

	model := p.model
	if model == "" {
		model = DefaultModel["anthropic"]
	}

	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: 16000,
		System:    []anthropic.TextBlockParam{{Text: systemPrompt}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt(req))),
		},
		Tools: []anthropic.ToolUnionParam{{OfTool: &tool}},
		ToolChoice: anthropic.ToolChoiceUnionParam{
			OfTool: &anthropic.ToolChoiceToolParam{Name: "emit_script"},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("anthropic request failed: %w", err)
	}

	for _, block := range resp.Content {
		if tu, ok := block.AsAny().(anthropic.ToolUseBlock); ok {
			var plan ScriptPlan
			if err := json.Unmarshal([]byte(tu.JSON.Input.Raw()), &plan); err != nil {
				return nil, fmt.Errorf("could not parse model output: %w", err)
			}
			return &plan, nil
		}
	}
	return nil, fmt.Errorf("model did not return a script")
}
