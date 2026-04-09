package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOllamaComplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/generate" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["stream"] != false {
			t.Error("complete should set stream=false")
		}
		json.NewEncoder(w).Encode(map[string]string{"response": "test response"})
	}))
	defer server.Close()

	p := NewOllamaProvider("llama3", server.URL)
	result, err := p.Complete(context.Background(), "test prompt")
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if result != "test response" {
		t.Errorf("result = %q, want %q", result, "test response")
	}
}

func TestOllamaStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher := w.(http.Flusher)
		for _, c := range []string{"hello ", "world"} {
			json.NewEncoder(w).Encode(map[string]string{"response": c})
			flusher.Flush()
		}
	}))
	defer server.Close()

	p := NewOllamaProvider("llama3", server.URL)
	var result strings.Builder
	err := p.Stream(context.Background(), "test", func(chunk string) {
		result.WriteString(chunk)
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if result.String() != "hello world" {
		t.Errorf("result = %q, want %q", result.String(), "hello world")
	}
}

func TestOllamaStreamChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		msgs := body["messages"].([]any)
		if len(msgs) < 2 {
			t.Error("should have system + user messages")
		}
		flusher := w.(http.Flusher)
		json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"content": "chat response"}})
		flusher.Flush()
	}))
	defer server.Close()

	p := NewOllamaProvider("llama3", server.URL)
	var result strings.Builder
	err := p.StreamChat(context.Background(), "system prompt", []ChatMessage{{Role: "user", Content: "hi"}}, func(chunk string) {
		result.WriteString(chunk)
	})
	if err != nil {
		t.Fatalf("StreamChat: %v", err)
	}
	if result.String() != "chat response" {
		t.Errorf("result = %q, want %q", result.String(), "chat response")
	}
}
