package bluesky

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-wind-cms/pkg/social"
)

func TestBlueskyMediaInboxAndHelpers_Phase45(t *testing.T) {
	c := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/xrpc/com.atproto.server.createSession":
			sessionHandler(w)
		case "/xrpc/com.atproto.repo.uploadBlob":
			_ = json.NewEncoder(w).Encode(uploadBlobResponse{
				Blob: json.RawMessage(`{"$type":"blob","ref":{"$link":"bafy123"},"mimeType":"image/png","size":3}`),
			})
		case "/xrpc/com.atproto.repo.createRecord":
			_ = json.NewEncoder(w).Encode(createRecordResponse{
				Uri: "at://did:plc:test1234/app.bsky.feed.post/abc123",
				Cid: "cid123",
			})
		case "/xrpc/app.bsky.feed.notifications":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"notifications": []map[string]any{
					{
						"uri":       "at://did:plc:other/app.bsky.feed.post/r1",
						"reason":    "reply",
						"indexedAt": "2026-10-01T12:00:00Z",
						"author":    map[string]any{"handle": "bob.test", "displayName": "Bob"},
						"record":    map[string]any{"text": "Great post!"},
					},
					{
						"uri":       "at://did:plc:other/app.bsky.feed.post/m1",
						"reason":    "mention",
						"indexedAt": "2026-10-01T13:00:00Z",
						"author":    map[string]any{"handle": "carol.test", "displayName": "Carol"},
						"record":    map[string]any{"text": "Hey @alice.test"},
					},
				},
			})
		default:
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(xrpcError{Error: "RateLimitExceeded", Message: "slow down"})
		}
	})

	// Publish with media triggers uploadBlob
	res, err := c.Publish(context.Background(), creds(), &social.PublishInput{
		Text: "with image",
		Media: []social.MediaAttachment{
			{Filename: "pic.png", ContentType: "image/png", Data: []byte("png")},
		},
	})
	if err != nil {
		t.Fatalf("publish with media failed: %v", err)
	}
	if res.ExternalID == "" {
		t.Fatal("expected external id")
	}

	// FetchInbox
	items, err := c.FetchInbox(context.Background(), creds(), time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("FetchInbox failed: %v", err)
	}
	if len(items) != 2 || items[0].Type != "REPLY" || items[1].Type != "MENTION" {
		t.Fatalf("unexpected inbox items: %+v", items)
	}

	// Helpers
	if got := rkeyOf("at://did/col/rkey99"); got != "rkey99" {
		t.Fatalf("unexpected rkey: %s", got)
	}
	if !parseATTime("bad-time").IsZero() {
		t.Fatal("expected zero time")
	}
	if !errors.Is(classifyError(http.StatusTooManyRequests, []byte(`{"message":"rl"}`)), social.ErrRateLimited) {
		t.Fatal("expected ErrRateLimited")
	}
	if _, err := c.FetchStats(context.Background(), creds(), "", ""); err == nil {
		t.Fatal("expected error for empty external id")
	}
	_ = httptest.NewRecorder()
}
