package notify

import (
	"context"
	"fmt"
	"strings"

	"github.com/kingreatwill/aicr/internal/config"
)

type Sender interface {
	Name() string
	SendMarkdown(ctx context.Context, title, markdown string) error
}

func SendConfigured(ctx context.Context, cfg config.ReviewConfig, markdown string) error {
	return Send(ctx, cfg.WeComWebhook, cfg.DingWebhook, cfg.DingSecret, markdown)
}

func Send(ctx context.Context, wecomWebhook, dingWebhook, dingSecret, markdown string) error {
	var senders []Sender
	if strings.TrimSpace(wecomWebhook) != "" {
		senders = append(senders, NewWeCom(wecomWebhook))
	}
	if strings.TrimSpace(dingWebhook) != "" {
		senders = append(senders, NewDingTalk(dingWebhook, dingSecret))
	}

	if len(senders) == 0 {
		return nil
	}

	var errs []string
	const title = "AI Code Review"
	for _, s := range senders {
		if err := s.SendMarkdown(ctx, title, markdown); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", s.Name(), err))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf(strings.Join(errs, "; "))
	}
	return nil
}
