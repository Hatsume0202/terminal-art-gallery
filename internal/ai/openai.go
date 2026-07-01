package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
	openai "github.com/sashabaranov/go-openai"
)

// OpenAIGenerator generates ASCII art using the OpenAI API.
type OpenAIGenerator struct {
	client  *openai.Client
	model   string
}

// NewOpenAIGenerator creates a new OpenAI-backed generator.
// apiKey is the OpenAI API key; endpoint can be empty for default.
func NewOpenAIGenerator(apiKey, endpoint string) *OpenAIGenerator {
	config := openai.DefaultConfig(apiKey)
	if endpoint != "" {
		config.BaseURL = endpoint
	}

	return &OpenAIGenerator{
		client: openai.NewClientWithConfig(config),
		model:  openai.GPT3Dot5Turbo,
	}
}

// Name returns the generator name.
func (g *OpenAIGenerator) Name() string {
	return "OpenAI GPT-4o-mini"
}

// Generate creates ASCII art using OpenAI.
func (g *OpenAIGenerator) Generate(prompt, styleID string) (*ascii.Artwork, error) {
	style, err := FindStyle(styleID)
	if err != nil {
		return nil, err
	}

	systemPrompt := g.buildSystemPrompt(style)
	userPrompt := g.buildUserPrompt(prompt, style)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resp, err := g.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: g.model,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPrompt,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: userPrompt,
			},
		},
		MaxTokens:   2000,
		Temperature: 0.8,
	})

	if err != nil {
		return nil, fmt.Errorf("OpenAI API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from OpenAI")
	}

	content := resp.Choices[0].Message.Content
	content = g.cleanArtResponse(content)

	id := fmt.Sprintf("ai-%d", time.Now().UnixNano())
	title := fmt.Sprintf("AI: %s", prompt)

	art := ascii.NewArtwork(
		id,
		title,
		"AI (OpenAI)",
		"ai-generated",
		content,
		[]string{"ai-generated", styleID},
		fmt.Sprintf("AI-generated ASCII art of '%s' in %s style", prompt, style.Name),
	)
	art.Source = "ai-generated"

	return art, nil
}

// buildSystemPrompt creates the system prompt for the AI.
func (g *OpenAIGenerator) buildSystemPrompt(style Style) string {
	return fmt.Sprintf(`You are an ASCII art generator. Create beautiful ASCII art based on user prompts.

Rules:
1. Output ONLY the ASCII art. No explanations, no markdown code blocks.
2. Use only printable ASCII characters.
3. The art should be between 10-30 lines tall and 30-60 characters wide.
4. %s
5. Make sure the art is recognizable and well-proportioned.
6. Use spaces for background/negative space.
7. Do not use markdown formatting. Output raw text only.`, style.PromptHint)
}

// buildUserPrompt creates the user prompt for the AI.
func (g *OpenAIGenerator) buildUserPrompt(prompt string, style Style) string {
	return fmt.Sprintf("Create ASCII art of: %s\nStyle: %s", prompt, style.Name)
}

// cleanArtResponse removes markdown code blocks and extra whitespace from the response.
func (g *OpenAIGenerator) cleanArtResponse(response string) string {
	// Remove markdown code blocks
	response = strings.TrimPrefix(response, "```\n")
	response = strings.TrimPrefix(response, "```")
	response = strings.TrimSuffix(response, "\n```")
	response = strings.TrimSuffix(response, "```")

	// Trim extra blank lines at start and end
	response = strings.TrimSpace(response)

	return response
}
