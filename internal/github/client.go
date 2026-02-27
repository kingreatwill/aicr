package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const githubAPIBaseURL = "https://api.github.com"

type Client struct {
	token      string
	httpClient *http.Client
}

type PullRequest struct {
	Title  string
	URL    string
	Author string
	Diff   string
}

type pullResponse struct {
	Title string `json:"title"`
	URL   string `json:"html_url"`
	User  struct {
		Login string `json:"login"`
	} `json:"user"`
}

type issueComment struct {
	ID   int64  `json:"id"`
	Body string `json:"body"`
}

func NewClient(token string) *Client {
	return &Client{
		token:      strings.TrimSpace(token),
		httpClient: &http.Client{},
	}
}

func (c *Client) FetchPR(ctx context.Context, repo string, number int) (*PullRequest, error) {
	meta, err := c.fetchPRMeta(ctx, repo, number)
	if err != nil {
		return nil, err
	}
	diff, err := c.fetchPRDiff(ctx, repo, number)
	if err != nil {
		return nil, err
	}

	return &PullRequest{
		Title:  meta.Title,
		URL:    meta.URL,
		Author: meta.User.Login,
		Diff:   diff,
	}, nil
}

func (c *Client) FetchCompareDiff(ctx context.Context, repo, baseSHA, headSHA string) (string, error) {
	url := fmt.Sprintf("%s/repos/%s/compare/%s...%s", githubAPIBaseURL, repo, baseSHA, headSHA)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github.v3.diff")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("github compare diff request failed: status=%d body=%s", resp.StatusCode, string(body))
	}
	return string(body), nil
}

func (c *Client) fetchPRMeta(ctx context.Context, repo string, number int) (*pullResponse, error) {
	url := fmt.Sprintf("%s/repos/%s/pulls/%d", githubAPIBaseURL, repo, number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github metadata request failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	var parsed pullResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (c *Client) fetchPRDiff(ctx context.Context, repo string, number int) (string, error) {
	url := fmt.Sprintf("%s/repos/%s/pulls/%d", githubAPIBaseURL, repo, number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github.v3.diff")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("github diff request failed: status=%d body=%s", resp.StatusCode, string(body))
	}
	return string(body), nil
}

func (c *Client) setBaseHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", "aicr/0.1")
}

func (c *Client) UpsertPRComment(ctx context.Context, repo string, number int, body, marker string) error {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return fmt.Errorf("comment body is empty")
	}

	comments, err := c.listIssueComments(ctx, repo, number)
	if err != nil {
		return err
	}

	var targetID int64
	for i := len(comments) - 1; i >= 0; i-- {
		if marker != "" && strings.Contains(comments[i].Body, marker) {
			targetID = comments[i].ID
			break
		}
	}

	if targetID > 0 {
		return c.updateIssueComment(ctx, repo, targetID, trimmed)
	}
	return c.createIssueComment(ctx, repo, number, trimmed)
}

func (c *Client) DeletePRCommentsByMarker(ctx context.Context, repo string, number int, marker string) error {
	if strings.TrimSpace(marker) == "" {
		return nil
	}

	comments, err := c.listIssueComments(ctx, repo, number)
	if err != nil {
		return err
	}

	var errs []string
	for _, comment := range comments {
		if !strings.Contains(comment.Body, marker) {
			continue
		}
		if err := c.deleteIssueComment(ctx, repo, comment.ID); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf(strings.Join(errs, "; "))
	}
	return nil
}

func (c *Client) listIssueComments(ctx context.Context, repo string, number int) ([]issueComment, error) {
	url := fmt.Sprintf("%s/repos/%s/issues/%d/comments?per_page=100", githubAPIBaseURL, repo, number)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("list issue comments failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	var out []issueComment
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) createIssueComment(ctx context.Context, repo string, number int, body string) error {
	url := fmt.Sprintf("%s/repos/%s/issues/%d/comments", githubAPIBaseURL, repo, number)
	payload := map[string]string{"body": body}
	reqBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("create issue comment failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}
	return nil
}

func (c *Client) updateIssueComment(ctx context.Context, repo string, commentID int64, body string) error {
	url := fmt.Sprintf("%s/repos/%s/issues/comments/%d", githubAPIBaseURL, repo, commentID)
	payload := map[string]string{"body": body}
	reqBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("update issue comment failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}
	return nil
}

func (c *Client) deleteIssueComment(ctx context.Context, repo string, commentID int64) error {
	url := fmt.Sprintf("%s/repos/%s/issues/comments/%d", githubAPIBaseURL, repo, commentID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}

	c.setBaseHeaders(req)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("delete issue comment failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}
	return nil
}
