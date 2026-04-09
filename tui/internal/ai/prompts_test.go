package ai

import (
	"strings"
	"testing"
)

func TestBuildSuggestPrompt(t *testing.T) {
	prompt := BuildSuggestPrompt("Shipped the new checkout flow")
	if !strings.Contains(prompt, "Shipped the new checkout flow") {
		t.Error("prompt should contain the entry content")
	}
	if !strings.Contains(prompt, "bucket") {
		t.Error("prompt should mention bucket classification")
	}
	if !strings.Contains(prompt, "JSON") {
		t.Error("prompt should ask for JSON output")
	}
}

func TestBuildCorrectPrompt(t *testing.T) {
	prompt := BuildCorrectPrompt("I writed the code")
	if !strings.Contains(prompt, "I writed the code") {
		t.Error("prompt should contain the input text")
	}
	if !strings.Contains(prompt, "spelling") {
		t.Error("prompt should mention spelling correction")
	}
}

func TestBuildBragMonthPrompt(t *testing.T) {
	entries := []PromptEntry{
		{Content: "Shipped auth flow", EntryType: "win", Bucket: "execution", ImpactLevel: "org"},
		{Content: "Alice rocked the deploy", EntryType: "shoutout", Bucket: "people-impact", ImpactLevel: "team", ShoutoutPerson: "Alice"},
	}
	bucketNames := map[string]string{"execution": "Execution & Delivery", "people-impact": "People Impact"}
	user := UserContext{Name: "Bob", Role: "SWE"}
	prompt := BuildBragMonthPrompt(entries, "January", 2026, user, bucketNames)
	if !strings.Contains(prompt, "January 2026") {
		t.Error("prompt should contain month and year")
	}
	if !strings.Contains(prompt, "Execution & Delivery") {
		t.Error("prompt should use resolved bucket names")
	}
	if !strings.Contains(prompt, "Alice") {
		t.Error("prompt should include shoutout person")
	}
	if !strings.Contains(prompt, "Bob") {
		t.Error("prompt should include user name")
	}
}

func TestBuildBragDocPrompt(t *testing.T) {
	entries := []PromptEntry{
		{Content: "Led migration", EntryType: "delivery", Bucket: "technical-scope", ImpactLevel: "org"},
	}
	bucketNames := map[string]string{"technical-scope": "Technical Scope & Influence"}
	user := UserContext{Name: "Bob", Role: "Senior SWE"}
	prompt := BuildBragDocPrompt(entries, "Q1", 2026, user, bucketNames)
	if !strings.Contains(prompt, "Q1 2026") {
		t.Error("prompt should contain quarter and year")
	}
	if !strings.Contains(prompt, "Executive Summary") {
		t.Error("prompt should ask for executive summary")
	}
	if !strings.Contains(prompt, "Senior SWE") {
		t.Error("prompt should include user role")
	}
}

func TestBuildQuarterlyPrompt(t *testing.T) {
	entries := []PromptEntry{
		{Content: "Shipped feature X", EntryType: "win", Bucket: "execution", ImpactLevel: "org"},
	}
	user := UserContext{Name: "Bob"}
	prompt := BuildQuarterlyPrompt(entries, "Q1", 2026, user)
	if !strings.Contains(prompt, "Q1 2026") {
		t.Error("prompt should contain quarter and year")
	}
	if !strings.Contains(prompt, "Situation") {
		t.Error("prompt should request STO format")
	}
}

func TestBuildAskSystemPromptNormal(t *testing.T) {
	entries := []PromptEntry{
		{ID: "abc", Content: "Shipped X", EntryType: "win", Bucket: "execution", ImpactLevel: "org", CreatedAt: "2026-01-15T10:00:00Z"},
	}
	user := UserContext{Role: "SWE"}
	prompt := BuildAskSystemPrompt(entries, "normal", user)
	if !strings.Contains(prompt, "[entry:abc]") {
		t.Error("prompt should include entry references")
	}
	if !strings.Contains(prompt, "concise but substantive") {
		t.Error("normal mode should mention substantive")
	}
}

func TestBuildAskSystemPromptBrag(t *testing.T) {
	entries := []PromptEntry{
		{ID: "abc", Content: "Shipped X", EntryType: "win", Bucket: "execution", ImpactLevel: "org", CreatedAt: "2026-01-15T10:00:00Z"},
	}
	user := UserContext{Role: "SWE"}
	prompt := BuildAskSystemPrompt(entries, "brag", user)
	if !strings.Contains(prompt, "BRAG MODE") {
		t.Error("brag mode prompt should contain BRAG MODE")
	}
}
