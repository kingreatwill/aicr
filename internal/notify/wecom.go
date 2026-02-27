package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type WeCom struct {
	webhook string
	client  *http.Client
}

type weComResp struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func NewWeCom(webhook string) *WeCom {
	return &WeCom{
		webhook: strings.TrimSpace(webhook),
		client:  &http.Client{},
	}
}

func (w *WeCom) Name() string {
	return "wecom"
}

func (w *WeCom) SendMarkdown(ctx context.Context, _ string, markdown string) error {
	payload := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": markdown,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("status=%d body=%s", resp.StatusCode, string(respBody))
	}

	var out weComResp
	if err := json.Unmarshal(respBody, &out); err != nil {
		return err
	}
	if out.ErrCode != 0 {
		return fmt.Errorf("errcode=%d errmsg=%s", out.ErrCode, out.ErrMsg)
	}
	return nil
}
