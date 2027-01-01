package weibo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-wind-cms/pkg/social"
)

func TestWeiboPublishPicAndErrors_Phase45(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/statuses/upload.json":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 7001, "user": map[string]any{"id": 123}})
		case "/statuses/update.json":
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "rate limit", "error_code": 10023})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))

	// Guards
	if _, err := c.Publish(context.Background(), creds(srv.URL), nil); err == nil {
		t.Fatal("expected error for nil input")
	}
	if _, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "  "}); err == nil {
		t.Fatal("expected error for empty text")
	}
	if _, err := c.Publish(context.Background(), social.Credentials{}, &social.PublishInput{
		Text:  "pic",
		Media: []social.MediaAttachment{{Filename: "a.png", ContentType: "image/png", Data: []byte("png")}},
	}); !errors.Is(err, social.ErrInvalidCredentials) {
		t.Fatal("expected ErrInvalidCredentials for missing token")
	}
	if _, err := c.FetchStats(context.Background(), creds(srv.URL), "", ""); err == nil {
		t.Fatal("expected error for empty external id")
	}

	// publishWithPic happy path
	res, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{
		Text: "with pic",
		Media: []social.MediaAttachment{
			{Filename: "pic.png", ContentType: "image/png", Data: []byte("pngdata")},
		},
	})
	if err != nil {
		t.Fatalf("publishWithPic failed: %v", err)
	}
	if res.ExternalID != "7001" {
		t.Fatalf("unexpected id: %s", res.ExternalID)
	}

	// rate limit error
	if _, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "hi"}); !errors.Is(err, social.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
}
