package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/kingreatwill/aicr/internal/review"
)

type Metadata struct {
	Repository    string
	PRNumber      int
	PRTitle       string
	PRURL         string
	Author        string
	DiffTruncated bool
	Model         string
}

type PushMetadata struct {
	Repository    string
	RefName       string
	BaseSHA       string
	HeadSHA       string
	CompareURL    string
	Author        string
	DiffTruncated bool
	Model         string
}

const githubCommentMaxChars = 65000

func BuildMarkdown(meta Metadata, result review.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AI Code Review Report\n\n")
	fmt.Fprintf(&b, "- Repository: `%s`\n", meta.Repository)
	fmt.Fprintf(&b, "- Pull Request: [#%d](%s)\n", meta.PRNumber, meta.PRURL)
	fmt.Fprintf(&b, "- Title: %s\n", escapeMD(meta.PRTitle))
	fmt.Fprintf(&b, "- Author: %s\n", escapeMD(meta.Author))
	fmt.Fprintf(&b, "- Model: `%s`\n", meta.Model)
	fmt.Fprintf(&b, "- Generated At: %s\n", time.Now().Format(time.RFC3339))
	if meta.DiffTruncated {
		fmt.Fprintf(&b, "- Diff: truncated before sending to model\n")
	}
	fmt.Fprintf(&b, "\n## Summary\n\n%s\n\n", escapeMD(result.Summary))

	if len(result.Findings) == 0 {
		fmt.Fprintf(&b, "## Findings\n\nNo significant issues found.\n")
		return b.String()
	}

	findings := append([]review.Finding(nil), result.Findings...)
	sort.SliceStable(findings, func(i, j int) bool {
		return severityRank(findings[i].Severity) < severityRank(findings[j].Severity)
	})

	fmt.Fprintf(&b, "## Findings (%d)\n\n", len(findings))
	for idx, f := range findings {
		fmt.Fprintf(&b, "### %d. [%s] %s\n", idx+1, strings.ToUpper(f.Severity), escapeMD(f.Title))
		fmt.Fprintf(&b, "- Location: `%s:%d`\n", f.File, f.Line)
		fmt.Fprintf(&b, "- Detail: %s\n", escapeMD(f.Detail))
		fmt.Fprintf(&b, "- Suggestion: %s\n\n", escapeMD(f.Suggestion))
	}

	return b.String()
}

func BuildNotificationMarkdown(meta Metadata, result review.Result) string {
	var b strings.Builder
	critical, high, medium, low := countBySeverity(result.Findings)
	fmt.Fprintf(&b, "### AI Code Review\n")
	fmt.Fprintf(&b, "- Repo: `%s`\n", meta.Repository)
	fmt.Fprintf(&b, "- PR: [#%d](%s)\n", meta.PRNumber, meta.PRURL)
	fmt.Fprintf(&b, "- Summary: %s\n", escapeMD(result.Summary))
	fmt.Fprintf(&b, "- Findings: total=%d, critical=%d, high=%d, medium=%d, low=%d\n",
		len(result.Findings), critical, high, medium, low)

	limit := len(result.Findings)
	if limit > 5 {
		limit = 5
	}
	if limit > 0 {
		fmt.Fprintf(&b, "- Top Issues:\n")
		for i := 0; i < limit; i++ {
			f := result.Findings[i]
			fmt.Fprintf(&b, "  %d) [%s] `%s:%d` %s\n", i+1, strings.ToUpper(f.Severity), f.File, f.Line, escapeMD(f.Title))
		}
	}
	return b.String()
}

func BuildPushMarkdown(meta PushMetadata, result review.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AI Code Review Report (Push)\n\n")
	fmt.Fprintf(&b, "- Repository: `%s`\n", meta.Repository)
	if meta.RefName != "" {
		fmt.Fprintf(&b, "- Branch: `%s`\n", meta.RefName)
	}
	fmt.Fprintf(&b, "- Compare: `%s...%s`\n", shortSHA(meta.BaseSHA), shortSHA(meta.HeadSHA))
	if strings.TrimSpace(meta.CompareURL) != "" {
		fmt.Fprintf(&b, "- Compare URL: %s\n", meta.CompareURL)
	}
	if strings.TrimSpace(meta.Author) != "" {
		fmt.Fprintf(&b, "- Author: %s\n", escapeMD(meta.Author))
	}
	fmt.Fprintf(&b, "- Model: `%s`\n", meta.Model)
	fmt.Fprintf(&b, "- Generated At: %s\n", time.Now().Format(time.RFC3339))
	if meta.DiffTruncated {
		fmt.Fprintf(&b, "- Diff: truncated before sending to model\n")
	}
	fmt.Fprintf(&b, "\n## Summary\n\n%s\n\n", escapeMD(result.Summary))

	if len(result.Findings) == 0 {
		fmt.Fprintf(&b, "## Findings\n\nNo significant issues found.\n")
		return b.String()
	}

	findings := append([]review.Finding(nil), result.Findings...)
	sort.SliceStable(findings, func(i, j int) bool {
		return severityRank(findings[i].Severity) < severityRank(findings[j].Severity)
	})

	fmt.Fprintf(&b, "## Findings (%d)\n\n", len(findings))
	for idx, f := range findings {
		fmt.Fprintf(&b, "### %d. [%s] %s\n", idx+1, strings.ToUpper(f.Severity), escapeMD(f.Title))
		fmt.Fprintf(&b, "- Location: `%s:%d`\n", f.File, f.Line)
		fmt.Fprintf(&b, "- Detail: %s\n", escapeMD(f.Detail))
		fmt.Fprintf(&b, "- Suggestion: %s\n\n", escapeMD(f.Suggestion))
	}
	return b.String()
}

func BuildPushNotificationMarkdown(meta PushMetadata, result review.Result) string {
	var b strings.Builder
	critical, high, medium, low := countBySeverity(result.Findings)
	fmt.Fprintf(&b, "### AI Code Review (Push)\n")
	fmt.Fprintf(&b, "- Repo: `%s`\n", meta.Repository)
	if meta.RefName != "" {
		fmt.Fprintf(&b, "- Branch: `%s`\n", meta.RefName)
	}
	fmt.Fprintf(&b, "- Compare: `%s...%s`\n", shortSHA(meta.BaseSHA), shortSHA(meta.HeadSHA))
	fmt.Fprintf(&b, "- Summary: %s\n", escapeMD(result.Summary))
	fmt.Fprintf(&b, "- Findings: total=%d, critical=%d, high=%d, medium=%d, low=%d\n",
		len(result.Findings), critical, high, medium, low)

	limit := len(result.Findings)
	if limit > 5 {
		limit = 5
	}
	if limit > 0 {
		fmt.Fprintf(&b, "- Top Issues:\n")
		for i := 0; i < limit; i++ {
			f := result.Findings[i]
			fmt.Fprintf(&b, "  %d) [%s] `%s:%d` %s\n", i+1, strings.ToUpper(f.Severity), f.File, f.Line, escapeMD(f.Title))
		}
	}
	return b.String()
}

func BuildPRCommentMarkdown(meta Metadata, result review.Result, marker string) string {
	var b strings.Builder
	if strings.TrimSpace(marker) != "" {
		fmt.Fprintf(&b, "%s\n", marker)
	}

	critical, high, medium, low := countBySeverity(result.Findings)
	fmt.Fprintf(&b, "## AI Code Review\n\n")
	fmt.Fprintf(&b, "- Model: `%s`\n", meta.Model)
	fmt.Fprintf(&b, "- PR: [#%d](%s)\n", meta.PRNumber, meta.PRURL)
	fmt.Fprintf(&b, "- Summary: %s\n", escapeMD(result.Summary))
	fmt.Fprintf(&b, "- Findings: total=%d, critical=%d, high=%d, medium=%d, low=%d\n",
		len(result.Findings), critical, high, medium, low)
	if meta.DiffTruncated {
		fmt.Fprintf(&b, "- Note: diff was truncated before review\n")
	}
	fmt.Fprintf(&b, "\n")

	if len(result.Findings) == 0 {
		fmt.Fprintf(&b, "No significant issues found.\n")
		return truncateGitHubComment(b.String())
	}

	findings := append([]review.Finding(nil), result.Findings...)
	sort.SliceStable(findings, func(i, j int) bool {
		return severityRank(findings[i].Severity) < severityRank(findings[j].Severity)
	})

	limit := len(findings)
	if limit > 10 {
		limit = 10
	}
	fmt.Fprintf(&b, "### Top Issues\n\n")
	for i := 0; i < limit; i++ {
		f := findings[i]
		fmt.Fprintf(&b, "%d. **[%s] %s**\n", i+1, strings.ToUpper(f.Severity), escapeMD(f.Title))
		fmt.Fprintf(&b, "   - Location: `%s:%d`\n", f.File, f.Line)
		fmt.Fprintf(&b, "   - Detail: %s\n", escapeMD(f.Detail))
		fmt.Fprintf(&b, "   - Suggestion: %s\n\n", escapeMD(f.Suggestion))
	}
	if len(findings) > limit {
		fmt.Fprintf(&b, "_%d additional issues omitted from PR comment._\n", len(findings)-limit)
	}
	return truncateGitHubComment(b.String())
}

func severityRank(s string) int {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "critical":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	case "low":
		return 3
	default:
		return 4
	}
}

func countBySeverity(findings []review.Finding) (critical, high, medium, low int) {
	for _, f := range findings {
		switch strings.ToLower(strings.TrimSpace(f.Severity)) {
		case "critical":
			critical++
		case "high":
			high++
		case "low":
			low++
		default:
			medium++
		}
	}
	return critical, high, medium, low
}

func escapeMD(s string) string {
	trimmed := strings.TrimSpace(s)
	return strings.ReplaceAll(trimmed, "\n", " ")
}

func truncateGitHubComment(s string) string {
	if len(s) <= githubCommentMaxChars {
		return s
	}
	suffix := "\n\n_Comment truncated due to GitHub size limits._\n"
	limit := githubCommentMaxChars - len(suffix)
	if limit < 0 {
		return suffix
	}
	return s[:limit] + suffix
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
