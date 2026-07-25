package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/leeshun/wallpaper/pkg/models"
)

const defaultSystemPrompt = `You are an expert prompt engineer for text-to-image models.
Given a topic, style and mood from the user, generate a single high-quality English prompt optimized for image generation.

Requirements:
- Output ONLY the prompt text, no markdown, no explanation, no quotes.
- The prompt should be vivid, detailed, and include subject, lighting, color palette, atmosphere, and art style.
- Keep it under 200 words.
- If the input is in Chinese, translate the concept into English naturally.`

// Generator 调用 DeepSeek API 生成文生图 prompt。
type Generator struct {
	apiKey  string
	model   string
	baseURL string
	client  *http.Client
}

// NewGenerator 创建 Generator。
func NewGenerator(apiKey, model, baseURL string) *Generator {
	return &Generator{
		apiKey:  apiKey,
		model:   model,
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{},
	}
}

// Generate 根据用户请求生成 prompt。
func (g *Generator) Generate(ctx context.Context, req models.GenerateRequest) (string, error) {
	userContent := fmt.Sprintf("Topic: %s\nStyle: %s\nMood: %s", req.Topic, req.Style, req.Mood)

	payload := chatCompletionRequest{
		Model: g.model,
		Messages: []message{
			{Role: "system", Content: defaultSystemPrompt},
			{Role: "user", Content: userContent},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+g.apiKey)

	resp, err := g.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("deepseek request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("deepseek returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result chatCompletionResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in deepseek response")
	}

	prompt := strings.TrimSpace(result.Choices[0].Message.Content)
	if prompt == "" {
		return "", fmt.Errorf("empty prompt from deepseek")
	}

	return prompt, nil
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message message `json:"message"`
	} `json:"choices"`
}
