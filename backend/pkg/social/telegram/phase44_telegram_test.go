package telegram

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

func TestPublishPhotoAndErrors_Phase44(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/sendPhoto"):
			_ = json.NewEncoder(w).Encode(apiResponse{OK: true, Result: json.RawMessage(`{"message_id":99,"chat":{"id":-100,"username":"mychannel"}}`)})
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			_ = json.NewEncoder(w).Encode(apiResponse{OK: false, ErrorCode: 429, Description: "Too Many Requests"})
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	c := NewClient(WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))

	// nil input / empty text / missing chat_id
	if _, err := c.Publish(context.Background(), creds(srv.URL), nil); err == nil {
		t.Fatal("expected error for nil input")
	}
	if _, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "  "}); err == nil {
		t.Fatal("expected error for empty text")
	}
	if _, err := c.Publish(context.Background(), social.Credentials{"bot_token": "123:ABC"}, &social.PublishInput{Text: "hi"}); !errors.Is(err, social.ErrInvalidCredentials) {
		t.Fatal("expected ErrInvalidCredentials for missing chat_id")
	}

	// publishPhoto happy path
	res, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{
		Text: "caption",
		Media: []social.MediaAttachment{
			{Filename: "pic.png", ContentType: "image/png", Data: []byte("pngdata")},
		},
	})
	if err != nil {
		t.Fatalf("publishPhoto failed: %v", err)
	}
	if res.ExternalID != "99" || res.ExternalURI != "https://t.me/mychannel/99" {
		t.Fatalf("unexpected photo result: %+v", res)
	}

	// rate limited error mapping
	if _, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "hi"}); !errors.Is(err, social.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
}
