package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const (
	anthropicAPIURL     = "https://api.anthropic.com"
	anthropicAPIVersion = "2023-06-01"
)

type anthropicProvider struct {
	model   string
	apiKey  string
	baseURL string
	client  *http.Client
}

func NewAnthropicProvider(model, apiKey string) Provider {
	return &anthropicProvider{model: model, apiKey: apiKey, baseURL: anthropicAPIURL, client: &http.Client{}}
}

func newAnthropicProviderWithURL(model, apiKey, baseURL string) Provider {
	return &anthropicProvider{model: model, apiKey: apiKey, baseURL: baseURL, client: &http.Client{}}
}

func (p *anthropicProvider) Complete(ctx context.Context, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model": p.model, "max_tokens": 1000, "stream": false,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	})
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)
	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("anthropic request: %w", err)
	}
	defer resp.Body.Close()
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(result.Content) > 0 && result.Content[0].Type == "text" {
		return result.Content[0].Text, nil
	}
	return "", nil
}

func (p *anthropicProvider) Stream(ctx context.Context, prompt string, onChunk func(string)) error {
	body, _ := json.Marshal(map[string]any{
		"model": p.model, "max_tokens": 2048, "stream": true,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	})
	return p.doStream(ctx, body, onChunk)
}

func (p *anthropicProvider) StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error {
	msgList := make([]map[string]string, len(messages))
	for i, m := range messages {
		msgList[i] = map[string]string{"role": m.Role, "content": m.Content}
	}
	body, _ := json.Marshal(map[string]any{
		"model": p.model, "max_tokens": 2048, "stream": true, "system": system, "messages": msgList,
	})
	return p.doStream(ctx, body, onChunk)
}

func (p *anthropicProvider) doStream(ctx context.Context, body []byte, onChunk func(string)) error {
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	p.setHeaders(req)
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("anthropic request: %w", err)
	}
	defer resp.Body.Close()
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := strings.TrimPrefix(line, "data: ")
		var event struct {
			Type  string `json:"type"`
			Delta struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
		}
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}
		if event.Type == "content_block_delta" && event.Delta.Type == "text_delta" {
			onChunk(event.Delta.Text)
		}
	}
	return scanner.Err()
}

func (p *anthropicProvider) setHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", anthropicAPIVersion)
}
