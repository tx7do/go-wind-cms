package service

import (
	"context"
	"testing"

	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"
)

func TestValidateRedirectTargetAndServiceGuards(t *testing.T) {
	for _, okURL := range []string{"/new-path", "/zh-CN/posts/1?ref=old", "https://example.com/blog", "http://example.com"} {
		if err := validateRedirectTarget(okURL); err != nil {
			t.Fatalf("expected %q to be valid, got %v", okURL, err)
		}
	}
	for _, badURL := range []string{
		"",
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"//evil.com/phish",
		`/\evil.com`,
		"https://user:pass@evil.com/path",
		"https://example.com\r\nSet-Cookie: a=1",
		"/ok\nHeader: bad",
	} {
		if err := validateRedirectTarget(badURL); err == nil {
			t.Fatalf("expected %q to be rejected, got nil", badURL)
		}
	}

	rSvc := &RedirectService{}
	if _, err := rSvc.Create(context.Background(), &contentV1.CreateRedirectRequest{
		Data: &contentV1.Redirect{FromPath: trans.Ptr("/old"), ToUrl: trans.Ptr("javascript:alert(1)")},
	}); err == nil {
		t.Fatal("expected RedirectService.Create to reject javascript: URL")
	}
	if _, err := rSvc.Update(context.Background(), &contentV1.UpdateRedirectRequest{
		Id:   1,
		Data: &contentV1.Redirect{ToUrl: trans.Ptr("//evil.com")},
	}); err == nil {
		t.Fatal("expected RedirectService.Update to reject protocol-relative URL")
	}

	wSvc := &WebhookService{}
	if _, err := wSvc.Create(context.Background(), &webhookV1.CreateWebhookRequest{
		Data: &webhookV1.Webhook{Url: trans.Ptr("https://user:pass@evil.com/hook")},
	}); err == nil {
		t.Fatal("expected WebhookService.Create to reject userinfo URL")
	}
	if _, err := wSvc.Update(context.Background(), &webhookV1.UpdateWebhookRequest{
		Id:   1,
		Data: &webhookV1.Webhook{Url: trans.Ptr("http://")},
	}); err == nil {
		t.Fatal("expected WebhookService.Update to reject empty-host URL")
	}
}
