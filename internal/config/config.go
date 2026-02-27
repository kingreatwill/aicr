package config

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type ReviewConfig struct {
	Repo                        string
	PRNumber                    int
	GitHubToken                 string
	OpenAIAPIKey                string
	OpenAIBaseURL               string
	Model                       string
	MaxDiffChars                int
	OutputFile                  string
	RawOutputFile               string
	CommentPR                   bool
	CommentPROnlyHighOrCritical bool
	Timeout                     time.Duration
	WeComWebhook                string
	DingWebhook                 string
	DingSecret                  string
}

type PushReviewConfig struct {
	Repo          string
	BaseSHA       string
	HeadSHA       string
	RefName       string
	Title         string
	URL           string
	Author        string
	GitHubToken   string
	OpenAIAPIKey  string
	OpenAIBaseURL string
	Model         string
	MaxDiffChars  int
	OutputFile    string
	RawOutputFile string
	Timeout       time.Duration
	WeComWebhook  string
	DingWebhook   string
	DingSecret    string
}

func ParseReviewFlags(args []string) (ReviewConfig, error) {
	var cfg ReviewConfig
	fs := flag.NewFlagSet("review", flag.ContinueOnError)

	defaultModel := firstNonEmpty(os.Getenv("OPENAI_MODEL"), "gpt-5-mini")
	defaultBaseURL := firstNonEmpty(os.Getenv("OPENAI_BASE_URL"), "https://api.openai.com/v1")
	defaultMaxDiff := parseIntEnv("AICR_MAX_DIFF_CHARS", 12000)
	defaultTimeoutSeconds := parseIntEnv("AICR_TIMEOUT_SECONDS", 180)
	defaultCommentPR := parseBoolEnv("AICR_COMMENT_PR", false)
	defaultCommentPRHighCriticalOnly := parseBoolEnv("AICR_COMMENT_PR_HIGH_CRITICAL_ONLY", false)

	fs.StringVar(&cfg.Repo, "repo", "", "GitHub repository in owner/repo format")
	fs.IntVar(&cfg.PRNumber, "pr", 0, "GitHub pull request number")
	fs.StringVar(&cfg.GitHubToken, "github-token", os.Getenv("GITHUB_TOKEN"), "GitHub token")
	fs.StringVar(&cfg.OpenAIAPIKey, "openai-api-key", os.Getenv("OPENAI_API_KEY"), "OpenAI API key")
	fs.StringVar(&cfg.OpenAIBaseURL, "openai-base-url", defaultBaseURL, "OpenAI base URL")
	fs.StringVar(&cfg.Model, "model", defaultModel, "OpenAI model")
	fs.IntVar(&cfg.MaxDiffChars, "max-diff-chars", defaultMaxDiff, "Max diff chars sent to model")
	fs.StringVar(&cfg.OutputFile, "output", "", "Markdown output file path")
	fs.StringVar(&cfg.RawOutputFile, "raw-output", "", "Raw model output file path")
	fs.BoolVar(&cfg.CommentPR, "comment-pr", defaultCommentPR, "Post or update review summary comment on the pull request")
	fs.BoolVar(&cfg.CommentPROnlyHighOrCritical, "comment-pr-high-critical-only", defaultCommentPRHighCriticalOnly, "Only post PR comment when high/critical findings exist")
	fs.StringVar(&cfg.WeComWebhook, "wecom-webhook", os.Getenv("WECOM_WEBHOOK"), "WeCom webhook")
	fs.StringVar(&cfg.DingWebhook, "dingtalk-webhook", os.Getenv("DINGTALK_WEBHOOK"), "DingTalk webhook")
	fs.StringVar(&cfg.DingSecret, "dingtalk-secret", os.Getenv("DINGTALK_SECRET"), "DingTalk secret")

	timeoutSeconds := defaultTimeoutSeconds
	fs.IntVar(&timeoutSeconds, "timeout-seconds", defaultTimeoutSeconds, "Timeout seconds for one review run")

	if err := fs.Parse(args); err != nil {
		return cfg, err
	}

	cfg.Timeout = time.Duration(timeoutSeconds) * time.Second
	if cfg.OutputFile == "" && cfg.PRNumber > 0 {
		cfg.OutputFile = fmt.Sprintf("review_pr_%d.md", cfg.PRNumber)
	}

	if err := validate(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}

func ParsePushReviewFlags(args []string) (PushReviewConfig, error) {
	var cfg PushReviewConfig
	fs := flag.NewFlagSet("review-push", flag.ContinueOnError)

	defaultModel := firstNonEmpty(os.Getenv("OPENAI_MODEL"), "gpt-5-mini")
	defaultBaseURL := firstNonEmpty(os.Getenv("OPENAI_BASE_URL"), "https://api.openai.com/v1")
	defaultMaxDiff := parseIntEnv("AICR_MAX_DIFF_CHARS", 12000)
	defaultTimeoutSeconds := parseIntEnv("AICR_TIMEOUT_SECONDS", 180)

	fs.StringVar(&cfg.Repo, "repo", "", "GitHub repository in owner/repo format")
	fs.StringVar(&cfg.BaseSHA, "base-sha", "", "Base commit SHA")
	fs.StringVar(&cfg.HeadSHA, "head-sha", "", "Head commit SHA")
	fs.StringVar(&cfg.RefName, "ref-name", "", "Branch name of push")
	fs.StringVar(&cfg.Title, "title", "", "Review title")
	fs.StringVar(&cfg.URL, "url", "", "Push compare/commit URL")
	fs.StringVar(&cfg.Author, "author", "", "Change author/actor")
	fs.StringVar(&cfg.GitHubToken, "github-token", os.Getenv("GITHUB_TOKEN"), "GitHub token")
	fs.StringVar(&cfg.OpenAIAPIKey, "openai-api-key", os.Getenv("OPENAI_API_KEY"), "OpenAI API key")
	fs.StringVar(&cfg.OpenAIBaseURL, "openai-base-url", defaultBaseURL, "OpenAI base URL")
	fs.StringVar(&cfg.Model, "model", defaultModel, "OpenAI model")
	fs.IntVar(&cfg.MaxDiffChars, "max-diff-chars", defaultMaxDiff, "Max diff chars sent to model")
	fs.StringVar(&cfg.OutputFile, "output", "", "Markdown output file path")
	fs.StringVar(&cfg.RawOutputFile, "raw-output", "", "Raw model output file path")
	fs.StringVar(&cfg.WeComWebhook, "wecom-webhook", os.Getenv("WECOM_WEBHOOK"), "WeCom webhook")
	fs.StringVar(&cfg.DingWebhook, "dingtalk-webhook", os.Getenv("DINGTALK_WEBHOOK"), "DingTalk webhook")
	fs.StringVar(&cfg.DingSecret, "dingtalk-secret", os.Getenv("DINGTALK_SECRET"), "DingTalk secret")

	timeoutSeconds := defaultTimeoutSeconds
	fs.IntVar(&timeoutSeconds, "timeout-seconds", defaultTimeoutSeconds, "Timeout seconds for one review run")

	if err := fs.Parse(args); err != nil {
		return cfg, err
	}

	cfg.Timeout = time.Duration(timeoutSeconds) * time.Second
	cfg.BaseSHA = strings.TrimSpace(cfg.BaseSHA)
	cfg.HeadSHA = strings.TrimSpace(cfg.HeadSHA)
	cfg.RefName = strings.TrimSpace(cfg.RefName)
	cfg.Title = strings.TrimSpace(cfg.Title)
	cfg.URL = strings.TrimSpace(cfg.URL)
	cfg.Author = strings.TrimSpace(cfg.Author)

	if cfg.Title == "" {
		ref := cfg.RefName
		if ref == "" {
			ref = "unknown-branch"
		}
		cfg.Title = fmt.Sprintf("Push review: %s (%s)", ref, shortSHA(cfg.HeadSHA))
	}
	if cfg.OutputFile == "" {
		cfg.OutputFile = fmt.Sprintf("review_push_%s.md", shortSHA(cfg.HeadSHA))
	}

	if err := validatePushReview(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}

func validate(cfg ReviewConfig) error {
	var errs []string
	if cfg.Repo == "" {
		errs = append(errs, "--repo is required")
	} else if parts := strings.Split(cfg.Repo, "/"); len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		errs = append(errs, "--repo must be owner/repo")
	}
	if cfg.PRNumber <= 0 {
		errs = append(errs, "--pr must be > 0")
	}
	if strings.TrimSpace(cfg.GitHubToken) == "" {
		errs = append(errs, "--github-token or GITHUB_TOKEN is required")
	}
	if strings.TrimSpace(cfg.OpenAIAPIKey) == "" {
		errs = append(errs, "--openai-api-key or OPENAI_API_KEY is required")
	}
	if cfg.Timeout <= 0 {
		errs = append(errs, "--timeout-seconds must be > 0")
	}
	if cfg.MaxDiffChars < 0 {
		errs = append(errs, "--max-diff-chars cannot be negative")
	}

	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func validatePushReview(cfg PushReviewConfig) error {
	var errs []string
	if cfg.Repo == "" {
		errs = append(errs, "--repo is required")
	} else if parts := strings.Split(cfg.Repo, "/"); len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		errs = append(errs, "--repo must be owner/repo")
	}
	if cfg.BaseSHA == "" {
		errs = append(errs, "--base-sha is required")
	}
	if cfg.HeadSHA == "" {
		errs = append(errs, "--head-sha is required")
	}
	if strings.TrimSpace(cfg.GitHubToken) == "" {
		errs = append(errs, "--github-token or GITHUB_TOKEN is required")
	}
	if strings.TrimSpace(cfg.OpenAIAPIKey) == "" {
		errs = append(errs, "--openai-api-key or OPENAI_API_KEY is required")
	}
	if cfg.Timeout <= 0 {
		errs = append(errs, "--timeout-seconds must be > 0")
	}
	if cfg.MaxDiffChars < 0 {
		errs = append(errs, "--max-diff-chars cannot be negative")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func parseIntEnv(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return val
}

func parseBoolEnv(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	val, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return val
}

func shortSHA(sha string) string {
	trimmed := strings.TrimSpace(sha)
	if len(trimmed) >= 7 {
		return trimmed[:7]
	}
	if trimmed == "" {
		return "unknown"
	}
	return trimmed
}
