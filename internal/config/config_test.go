package config

import (
	"strings"
	"testing"
)

func TestParseReviewFlags_ReadsOpenAIEnv(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "gh-token")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	t.Setenv("OPENAI_BASE_URL", "https://example-openai.local/v1")

	cfg, err := ParseReviewFlags([]string{
		"--repo", "owner/repo",
		"--pr", "12",
	})
	if err != nil {
		t.Fatalf("ParseReviewFlags returned error: %v", err)
	}

	if got, want := cfg.OpenAIAPIKey, "sk-test"; got != want {
		t.Fatalf("OpenAIAPIKey mismatch: got %q want %q", got, want)
	}
	if got, want := cfg.OpenAIBaseURL, "https://example-openai.local/v1"; got != want {
		t.Fatalf("OpenAIBaseURL mismatch: got %q want %q", got, want)
	}
}

func TestParseReviewFlags_MissingOpenAIAPIKey(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "gh-token")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("OPENAI_BASE_URL", "https://example-openai.local/v1")

	_, err := ParseReviewFlags([]string{
		"--repo", "owner/repo",
		"--pr", "12",
	})
	if err == nil {
		t.Fatalf("expected validation error, got nil")
	}
	if !strings.Contains(err.Error(), "--openai-api-key or OPENAI_API_KEY is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParsePushReviewFlags_ReadsOpenAIEnv(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "gh-token")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	t.Setenv("OPENAI_BASE_URL", "https://example-openai.local/v1")

	cfg, err := ParsePushReviewFlags([]string{
		"--repo", "owner/repo",
		"--base-sha", "1111111",
		"--head-sha", "2222222",
	})
	if err != nil {
		t.Fatalf("ParsePushReviewFlags returned error: %v", err)
	}

	if got, want := cfg.OpenAIAPIKey, "sk-test"; got != want {
		t.Fatalf("OpenAIAPIKey mismatch: got %q want %q", got, want)
	}
	if got, want := cfg.OpenAIBaseURL, "https://example-openai.local/v1"; got != want {
		t.Fatalf("OpenAIBaseURL mismatch: got %q want %q", got, want)
	}
}

