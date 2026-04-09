package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type ollamaProvider struct {
	model   string
	baseURL string
	client  *http.Client
}

func NewOllamaProvider(model, baseURL string) Provider {
	return &ollamaProvider{model: model, baseURL: baseURL, client: &http.Client{}}
}

func (p *ollamaProvider) Complete(ctx context.Context, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model": p.model, "prompt": prompt, "stream": false,
		"options": map[string]any{"num_predict": 1000},
	})
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()
	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	return result.Response, nil
}

func (p *ollamaProvider) Stream(ctx context.Context, prompt string, onChunk func(string)) error {
	body, _ := json.Marshal(map[string]any{"model": p.model, "prompt": prompt, "stream": true})
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()
	return p.readStream(resp, onChunk, "response")
}

func (p *ollamaProvider) StreamChat(ctx context.Context, system string, messages []ChatMessage, onChunk func(string)) error {
	allMessages := make([]map[string]string, 0, len(messages)+1)
	allMessages = append(allMessages, map[string]string{"role": "system", "content": system})
	for _, m := range messages {
		allMessages = append(allMessages, map[string]string{"role": m.Role, "content": m.Content})
	}
	body, _ := json.Marshal(map[string]any{"model": p.model, "stream": true, "messages": allMessages})
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()
	return p.readStream(resp, onChunk, "message")
}

func (p *ollamaProvider) readStream(resp *http.Response, onChunk func(string), mode string) error {
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			continue
		}
		var text string
		switch mode {
		case "response":
			if r, ok := obj["response"].(string); ok {
				text = r
			}
		case "message":
			if msg, ok := obj["message"].(map[string]any); ok {
				if c, ok := msg["content"].(string); ok {
					text = c
				}
			}
		}
		if text != "" {
			onChunk(text)
		}
	}
	return scanner.Err()
}
