package review

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseResult(raw string) (*Result, error) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return nil, fmt.Errorf("empty model output")
	}

	clean = stripCodeFence(clean)
	var out Result
	if err := json.Unmarshal([]byte(clean), &out); err != nil {
		return nil, fmt.Errorf("invalid review json: %w", err)
	}

	out.Summary = strings.TrimSpace(out.Summary)
	normalizeFindings(out.Findings)
	return &out, nil
}

func stripCodeFence(s string) string {
	if !strings.HasPrefix(s, "```") {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) < 3 {
		return s
	}
	return strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
}

func normalizeFindings(findings []Finding) {
	for i := range findings {
		f := &findings[i]
		f.Severity = normalizeSeverity(f.Severity)
		if f.Line < 0 {
			f.Line = 0
		}
	}
}

func normalizeSeverity(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "critical":
		return "critical"
	case "high":
		return "high"
	case "low":
		return "low"
	default:
		return "medium"
	}
}
