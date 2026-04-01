package agent

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

type GeminiAgent struct {
	client *genai.Client
	ctx    context.Context
}

// NewGeminiAgent creates a new Gemini-powered agent
func NewGeminiAgent(apiKey string) (*GeminiAgent, error) {
	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	// List available models to help debug
	modelsPage, err := client.Models.List(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list models: %w", err)
	}

	fmt.Println("\nAvailable Gemini models:")
	for _, model := range modelsPage.Items {
		fmt.Printf("  - %s\n", model.Name)
	}
	fmt.Println()

	return &GeminiAgent{
		client: client,
		ctx:    ctx,
	}, nil
}

// Analyze generates portfolio analysis from gathered data
func (a *GeminiAgent) Analyze(prompt string) (string, error) {
	contents := []*genai.Content{
		{
			Role: "user",
			Parts: []*genai.Part{
				{Text: prompt},
			},
		},
	}

	resp, err := a.client.Models.GenerateContent(a.ctx, "models/gemini-2.5-flash", contents, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	if resp == nil || len(resp.Candidates) == 0 {
		return "", fmt.Errorf("no response from model")
	}

	// Extract text from first candidate
	candidate := resp.Candidates[0]
	if candidate.Content == nil || len(candidate.Content.Parts) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	// Get text from parts
	result := ""
	for _, part := range candidate.Content.Parts {
		result += part.Text
	}

	if result == "" {
		return "", fmt.Errorf("no text content in response")
	}

	return result, nil
}

// Close closes the Gemini client
func (a *GeminiAgent) Close() error {
	// google.golang.org/genai Client doesn't have Close method
	return nil
}
