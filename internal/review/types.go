package review

type Input struct {
	ChangeType string
	Reference  string
	Repository string
	PRNumber   int
	Title      string
	URL        string
	Author     string
	Diff       string
}

type Result struct {
	Summary  string    `json:"summary"`
	Findings []Finding `json:"findings"`
}

type Finding struct {
	Severity   string `json:"severity"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Title      string `json:"title"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}
