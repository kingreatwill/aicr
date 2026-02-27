package review

import "fmt"

func BuildPrompt(in Input) string {
	changeType := in.ChangeType
	if changeType == "" {
		changeType = "pull_request"
	}

	reviewObject := "GitHub pull request diff"
	referenceLabel := "PR"
	referenceValue := fmt.Sprintf("#%d", in.PRNumber)
	if changeType == "push" {
		reviewObject = "GitHub push diff"
		referenceLabel = "Push"
		referenceValue = in.Reference
	}

	return fmt.Sprintf(`You are a senior Go code reviewer.
Review this %s.
Focus on correctness, concurrency safety, data races, panic risks, security, API behavior regressions, and test gaps.

Return JSON ONLY with this schema:
{
  "summary": "short overall summary",
  "findings": [
    {
      "severity": "critical|high|medium|low",
      "file": "path/to/file.go",
      "line": 123,
      "title": "short issue title",
      "detail": "why this is a problem",
      "suggestion": "specific fix suggestion"
    }
  ]
}

Rules:
- Do not include markdown fences.
- If no clear issue is found, return findings as [] and summary accordingly.
- Be strict about real risks; avoid vague style comments.

Change Type: %s
Repository: %s
%s: %s
Title: %s
URL: %s
Author: %s

Diff:
%s
`, reviewObject, changeType, in.Repository, referenceLabel, referenceValue, in.Title, in.URL, in.Author, in.Diff)
}
