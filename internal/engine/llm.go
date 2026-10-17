package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"virtual-date-copilot/internal/config"
)

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLMResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func CallLLM(ctx context.Context, systemPrompt string, messages []ChatMessage, maxTokens int, temperature float64) (string, error) {
	return callLLMWithModel(ctx, "", systemPrompt, messages, maxTokens, temperature)
}

func CallLLMJudge(ctx context.Context, systemPrompt string, messages []ChatMessage, maxTokens int, temperature float64) (string, error) {
	return callLLMWithModel(ctx, "judge", systemPrompt, messages, maxTokens, temperature)
}

func callLLMWithModel(ctx context.Context, modelOverride string, systemPrompt string, messages []ChatMessage, maxTokens int, temperature float64) (string, error) {
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	model := cfg.Model
	if modelOverride == "judge" {
		model = cfg.JudgeModel
	}

	reqBody := map[string]any{
		"model":       model,
		"messages":    append([]ChatMessage{{Role: "system", Content: systemPrompt}}, messages...),
		"temperature": temperature,
		"max_tokens":  maxTokens,
	}

	reqBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	reqURL := strings.TrimRight(cfg.BaseURL, "/") + "/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", reqURL, bytes.NewReader(reqBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	client := &http.Client{Timeout: 300 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("LLM request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	elapsed := time.Since(start)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM API error %d: %s", resp.StatusCode, string(body))
	}

	var llmResp LLMResponse
	if err := json.Unmarshal(body, &llmResp); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if llmResp.Usage != nil {
		log.Printf("[LLM] model=%s time=%s prompt_tokens=%d completion_tokens=%d total_tokens=%d",
			model, elapsed.Round(time.Millisecond),
			llmResp.Usage.PromptTokens, llmResp.Usage.CompletionTokens, llmResp.Usage.TotalTokens)
	} else {
		log.Printf("[LLM] model=%s time=%s", model, elapsed.Round(time.Millisecond))
	}

	if len(llmResp.Choices) == 0 {
		if llmResp.Error != nil {
			return "", fmt.Errorf("LLM error: %s", llmResp.Error.Message)
		}
		return "", fmt.Errorf("no choices in LLM response")
	}

	text := llmResp.Choices[0].Message.Content

	text = strings.TrimSpace(text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")

	return text, nil
}
