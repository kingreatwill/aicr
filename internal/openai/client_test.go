package openai

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/kingreatwill/aicr/internal/review"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestReviewPullRequest_SucceedsWithConfiguredBaseURLAndAPIKey(t *testing.T) {
	const apiKey = "sk-test"

	t.Setenv("OPENAI_BASE_URL", "https://openai-mock.local/v1")
	t.Setenv("OPENAI_API_KEY", apiKey)

	client := NewClient(os.Getenv("OPENAI_BASE_URL"), os.Getenv("OPENAI_API_KEY"), "gpt-5-mini")
	client.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost {
				t.Fatalf("method mismatch: got %s want %s", r.Method, http.MethodPost)
			}
			if got, want := r.URL.String(), "https://openai-mock.local/v1/responses"; got != want {
				t.Fatalf("url mismatch: got %s want %s", got, want)
			}
			if got, want := r.Header.Get("Authorization"), "Bearer "+apiKey; got != want {
				t.Fatalf("authorization mismatch: got %q want %q", got, want)
			}
			if got := r.Header.Get("Content-Type"); got != "application/json" {
				t.Fatalf("content-type mismatch: got %q", got)
			}

			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatalf("read request body: %v", err)
			}
			bodyText := string(body)
			if !strings.Contains(bodyText, `"model":"gpt-5-mini"`) {
				t.Fatalf("request body does not contain model: %s", bodyText)
			}

			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"output_text":"{\"summary\":\"ok\",\"findings\":[]}"}`)),
			}, nil
		}),
	}

	result, raw, err := client.ReviewPullRequest(context.Background(), review.Input{
		ChangeType: "push",
		Reference:  "a..b",
		Repository: "owner/repo",
		Title:      "push review",
		URL:        "https://github.com/owner/repo/compare/a...b",
		Author:     "tester",
		Diff:       "diff --git a/a.go b/a.go\n+fmt.Println(\"hi\")\n",
	})
	if err != nil {
		t.Fatalf("ReviewPullRequest returned error: %v", err)
	}
	if result == nil {
		t.Fatalf("result is nil")
	}
	if got, want := result.Summary, "ok"; got != want {
		t.Fatalf("summary mismatch: got %q want %q", got, want)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("findings mismatch: got %d want 0", len(result.Findings))
	}
	if strings.TrimSpace(raw) == "" {
		t.Fatalf("raw model output should not be empty")
	}
}
