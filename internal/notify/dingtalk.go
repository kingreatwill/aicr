package notify

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type DingTalk struct {
	webhook string
	secret  string
	client  *http.Client
}

type dingTalkResp struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

func NewDingTalk(webhook, secret string) *DingTalk {
	return &DingTalk{
		webhook: strings.TrimSpace(webhook),
		secret:  strings.TrimSpace(secret),
		client:  &http.Client{},
	}
}

func (d *DingTalk) Name() string {
	return "dingtalk"
}

func (d *DingTalk) SendMarkdown(ctx context.Context, title, markdown string) error {
	webhook := d.webhook
	if d.secret != "" {
		signed, err := d.signWebhook(webhook)
		if err != nil {
			return err
		}
		webhook = signed
	}

	payload := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": title,
			"text":  markdown,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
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

	var out dingTalkResp
	if err := json.Unmarshal(respBody, &out); err != nil {
		return err
	}
	if out.ErrCode != 0 {
		return fmt.Errorf("errcode=%d errmsg=%s", out.ErrCode, out.ErrMsg)
	}
	return nil
}

func (d *DingTalk) signWebhook(rawWebhook string) (string, error) {
	parsed, err := url.Parse(rawWebhook)
	if err != nil {
		return "", err
	}

	timestamp := strconv.FormatInt(time.Now().UnixMilli(), 10)
	signInput := timestamp + "\n" + d.secret

	mac := hmac.New(sha256.New, []byte(d.secret))
	if _, err := mac.Write([]byte(signInput)); err != nil {
		return "", err
	}
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	q := parsed.Query()
	q.Set("timestamp", timestamp)
	q.Set("sign", signature)
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}
