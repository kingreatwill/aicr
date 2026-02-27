package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kingreatwill/aicr/internal/review"
)

type Client struct {
	baseURL    string
	apiKey     string
	model      string
	httpClient *http.Client
}

type responseRequest struct {
	Model        string              `json:"model"`
	Instructions string              `json:"instructions,omitempty"`
	Input        []responseInputItem `json:"input"`
}

type responseInputItem struct {
	Role    string              `json:"role"`
	Content []responseInputText `json:"content"`
}

type responseInputText struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type responsePayload struct {
	OutputText string `json:"output_text"`
	Output     []struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	} `json:"output"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func NewClient(baseURL, apiKey, model string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     strings.TrimSpace(apiKey),
		model:      strings.TrimSpace(model),
		httpClient: &http.Client{},
	}
}

func (c *Client) ReviewPullRequest(ctx context.Context, in review.Input) (*review.Result, string, error) {
	prompt := review.BuildPrompt(in)
	payload := responseRequest{
		Model: c.model,
		Input: []responseInputItem{
			{
				Role: "user",
				Content: []responseInputText{
					{
						Type: "input_text",
						Text: prompt,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", err
	}

	url := c.baseURL + "/responses"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	if resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("openai request failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	var out responsePayload
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, "", fmt.Errorf("decode openai response: %w", err)
	}
	if out.Error != nil {
		return nil, "", fmt.Errorf("openai error: %s", out.Error.Message)
	}

	modelText := strings.TrimSpace(out.OutputText)
	if modelText == "" {
		modelText = extractTextFromOutput(out)
	}
	if modelText == "" {
		return nil, "", fmt.Errorf("empty model output")
	}

	result, err := review.ParseResult(modelText)
	if err != nil {
		return nil, modelText, err
	}
	return result, modelText, nil
}

func extractTextFromOutput(out responsePayload) string {
	var b strings.Builder
	for _, outputItem := range out.Output {
		for _, content := range outputItem.Content {
			if strings.EqualFold(content.Type, "output_text") || strings.EqualFold(content.Type, "text") {
				if trimmed := strings.TrimSpace(content.Text); trimmed != "" {
					if b.Len() > 0 {
						b.WriteString("\n")
					}
					b.WriteString(trimmed)
				}
			}
		}
	}
	return strings.TrimSpace(b.String())
}
