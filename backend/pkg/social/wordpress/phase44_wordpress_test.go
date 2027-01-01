package wordpress

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-wind-cms/pkg/social"
)

func TestPublishMediaAndErrors_Phase44(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/wp-json/wp/v2/media":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 55, "source_url": "https://example.com/pic.png"})
		case "/wp-json/wp/v2/posts":
			var req createPostRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.Title == "ratelimit" {
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]string{"code": "rate_limit", "message": "slow down"})
				return
			}
			if !strings.Contains(req.Content, "pic.png") && req.FeaturedMedia == 0 {
				t.Errorf("expected media attachment in post request: %+v", req)
			}
			_ = json.NewEncoder(w).Encode(postView{ID: 88, Link: "https://example.com/p/88"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))

	// Publish with media
	res, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{
		Title: "With Media",
		Text:  "body",
		Media: []social.MediaAttachment{
			{Filename: "pic.png", ContentType: "image/png", Data: []byte("png")},
		},
	})
	if err != nil {
		t.Fatalf("publish with media failed: %v", err)
	}
	if res.ExternalID != "88" {
		t.Fatalf("unexpected external id: %s", res.ExternalID)
	}

	// Rate limited
	if _, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{
		Title: "ratelimit",
		Text:  "body",
	}); !errors.Is(err, social.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}

	// Nil input
	if _, err := c.Publish(context.Background(), creds(srv.URL), nil); err == nil {
		t.Fatal("expected error for nil input")
	}

	// FetchStats unsupported
	if _, err := c.FetchStats(context.Background(), creds(srv.URL), "88", ""); !errors.Is(err, social.ErrStatsUnsupported) {
		t.Fatalf("expected ErrStatsUnsupported, got %v", err)
	}
}
