package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/kingreatwill/aicr/internal/config"
	gh "github.com/kingreatwill/aicr/internal/github"
	"github.com/kingreatwill/aicr/internal/notify"
	"github.com/kingreatwill/aicr/internal/openai"
	"github.com/kingreatwill/aicr/internal/report"
	"github.com/kingreatwill/aicr/internal/review"
)

const prCommentMarker = "<!-- aicr:pr-review -->"

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Printf("error: %v", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return errors.New("missing command")
	}

	switch args[0] {
	case "review":
		return runReviewPR(args[1:])
	case "review-push":
		return runReviewPush(args[1:])
	default:
		printUsage()
		return fmt.Errorf("unsupported command: %s", args[0])
	}
}

func runReviewPR(args []string) error {
	cfg, err := config.ParseReviewFlags(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	ghClient := gh.NewClient(cfg.GitHubToken)
	pr, err := ghClient.FetchPR(ctx, cfg.Repo, cfg.PRNumber)
	if err != nil {
		return fmt.Errorf("fetch GitHub PR: %w", err)
	}

	diff := pr.Diff
	diffTruncated := false
	if cfg.MaxDiffChars > 0 && len(diff) > cfg.MaxDiffChars {
		diff = diff[:cfg.MaxDiffChars]
		diffTruncated = true
	}

	oaClient := openai.NewClient(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.Model)
	result, rawModelOutput, err := oaClient.ReviewPullRequest(ctx, review.Input{
		ChangeType: "pull_request",
		Reference:  fmt.Sprintf("#%d", cfg.PRNumber),
		Repository: cfg.Repo,
		PRNumber:   cfg.PRNumber,
		Title:      pr.Title,
		URL:        pr.URL,
		Author:     pr.Author,
		Diff:       diff,
	})
	if err != nil {
		return fmt.Errorf("run AI review: %w", err)
	}

	metadata := report.Metadata{
		Repository:    cfg.Repo,
		PRNumber:      cfg.PRNumber,
		PRTitle:       pr.Title,
		PRURL:         pr.URL,
		Author:        pr.Author,
		DiffTruncated: diffTruncated,
		Model:         cfg.Model,
	}

	markdown := report.BuildMarkdown(metadata, *result)
	if cfg.OutputFile != "" {
		if err := os.WriteFile(cfg.OutputFile, []byte(markdown), 0o644); err != nil {
			return fmt.Errorf("write report file: %w", err)
		}
	}

	fmt.Println(markdown)

	shouldCommentPR := cfg.CommentPR
	if shouldCommentPR && cfg.CommentPROnlyHighOrCritical && !hasHighOrCritical(result.Findings) {
		shouldCommentPR = false
		log.Printf("skip PR comment: no high/critical findings")
	}

	if shouldCommentPR {
		commentMarkdown := report.BuildPRCommentMarkdown(metadata, *result, prCommentMarker)
		if err := ghClient.UpsertPRComment(ctx, cfg.Repo, cfg.PRNumber, commentMarkdown, prCommentMarker); err != nil {
			return fmt.Errorf("comment PR: %w", err)
		}
	} else if cfg.CommentPR && cfg.CommentPROnlyHighOrCritical {
		if err := ghClient.DeletePRCommentsByMarker(ctx, cfg.Repo, cfg.PRNumber, prCommentMarker); err != nil {
			return fmt.Errorf("clear PR comment: %w", err)
		}
	}

	summaryMarkdown := report.BuildNotificationMarkdown(metadata, *result)
	if err := notify.SendConfigured(ctx, cfg, summaryMarkdown); err != nil {
		return fmt.Errorf("send notifications: %w", err)
	}

	if cfg.RawOutputFile != "" {
		if err := os.WriteFile(cfg.RawOutputFile, []byte(rawModelOutput), 0o644); err != nil {
			return fmt.Errorf("write raw output: %w", err)
		}
	}

	return nil
}

func runReviewPush(args []string) error {
	cfg, err := config.ParsePushReviewFlags(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	ghClient := gh.NewClient(cfg.GitHubToken)
	diff, err := ghClient.FetchCompareDiff(ctx, cfg.Repo, cfg.BaseSHA, cfg.HeadSHA)
	if err != nil {
		return fmt.Errorf("fetch GitHub compare diff: %w", err)
	}

	diffTruncated := false
	if cfg.MaxDiffChars > 0 && len(diff) > cfg.MaxDiffChars {
		diff = diff[:cfg.MaxDiffChars]
		diffTruncated = true
	}

	changeURL := cfg.URL
	if strings.TrimSpace(changeURL) == "" {
		changeURL = fmt.Sprintf("https://github.com/%s/compare/%s...%s", cfg.Repo, cfg.BaseSHA, cfg.HeadSHA)
	}

	changeRef := fmt.Sprintf("%s...%s", cfg.BaseSHA, cfg.HeadSHA)
	oaClient := openai.NewClient(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey, cfg.Model)
	result, rawModelOutput, err := oaClient.ReviewPullRequest(ctx, review.Input{
		ChangeType: "push",
		Reference:  changeRef,
		Repository: cfg.Repo,
		Title:      cfg.Title,
		URL:        changeURL,
		Author:     cfg.Author,
		Diff:       diff,
	})
	if err != nil {
		return fmt.Errorf("run AI review: %w", err)
	}

	metadata := report.PushMetadata{
		Repository:    cfg.Repo,
		RefName:       cfg.RefName,
		BaseSHA:       cfg.BaseSHA,
		HeadSHA:       cfg.HeadSHA,
		CompareURL:    changeURL,
		Author:        cfg.Author,
		DiffTruncated: diffTruncated,
		Model:         cfg.Model,
	}

	markdown := report.BuildPushMarkdown(metadata, *result)
	if cfg.OutputFile != "" {
		if err := os.WriteFile(cfg.OutputFile, []byte(markdown), 0o644); err != nil {
			return fmt.Errorf("write report file: %w", err)
		}
	}

	fmt.Println(markdown)

	summaryMarkdown := report.BuildPushNotificationMarkdown(metadata, *result)
	if err := notify.Send(ctx, cfg.WeComWebhook, cfg.DingWebhook, cfg.DingSecret, summaryMarkdown); err != nil {
		return fmt.Errorf("send notifications: %w", err)
	}

	if cfg.RawOutputFile != "" {
		if err := os.WriteFile(cfg.RawOutputFile, []byte(rawModelOutput), 0o644); err != nil {
			return fmt.Errorf("write raw output: %w", err)
		}
	}

	return nil
}

func printUsage() {
	fmt.Print(`Usage:
  aicr review --repo owner/repo --pr 123 [options]
  aicr review-push --repo owner/repo --base-sha <sha> --head-sha <sha> [options]

PR review options:
  --repo string                GitHub repository in owner/repo format
  --pr int                     Pull request number
  --github-token string        GitHub token (or env GITHUB_TOKEN)
  --openai-api-key string      OpenAI API key (or env OPENAI_API_KEY)

Optional:
  --model string               Model name (default: env OPENAI_MODEL or gpt-5-mini)
  --openai-base-url string     OpenAI base URL (default: https://api.openai.com/v1)
  --max-diff-chars int         Max diff length sent to model (default: 12000)
  --output string              Markdown report file (default: review_pr_<n>.md)
  --raw-output string          Save raw model text output for debugging
  --comment-pr                 Post or update summary comment on the PR
  --comment-pr-high-critical-only
                              Only comment PR when high/critical findings exist
  --timeout-seconds int        Total timeout for the review run (default: 180)

Notifications:
  --wecom-webhook string       Enterprise WeCom bot webhook URL
  --dingtalk-webhook string    DingTalk bot webhook URL
  --dingtalk-secret string     DingTalk bot secret (optional, for signed bots)

Push review options:
  --base-sha string            Base commit SHA for compare
  --head-sha string            Head commit SHA for compare
  --ref-name string            Branch name
  --title string               Review title
  --url string                 Compare/commit URL
  --author string              Actor or author
`)
}

func hasHighOrCritical(findings []review.Finding) bool {
	for _, f := range findings {
		switch f.Severity {
		case "critical", "high":
			return true
		}
	}
	return false
}
