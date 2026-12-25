package mastodon

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-wind-cms/pkg/social"
)

func creds(server string) social.Credentials {
	return social.Credentials{"server": server, "access_token": "token-abc"}
}

func TestValidateCredentials_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/accounts/verify_credentials" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer token-abc" {
			t.Errorf("missing bearer, got %q", got)
		}
		_ = json.NewEncoder(w).Encode(accountView{ID: "1", Username: "alice"})
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))
	if err := c.ValidateCredentials(context.Background(), creds(srv.URL)); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestValidateCredentials_BadToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "The access token is invalid"})
	}))
	defer srv.Close()

	err := NewClient(WithHTTPClient(srv.Client())).ValidateCredentials(context.Background(), creds(srv.URL))
	if !errors.Is(err, social.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestValidateCredentials_MissingToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach server")
	}))
	defer srv.Close()

	err := NewClient().ValidateCredentials(context.Background(), social.Credentials{"server": srv.URL})
	if !errors.Is(err, social.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for missing token, got %v", err)
	}
}

func TestValidateCredentials_MissingServer(t *testing.T) {
	err := NewClient().ValidateCredentials(context.Background(), social.Credentials{"access_token": "x"})
	if !errors.Is(err, social.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for missing server, got %v", err)
	}
}

func TestPublish_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/statuses" || r.Method != http.MethodPost {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		raw, _ := io.ReadAll(r.Body)
		body := string(raw)
		if !strings.Contains(body, "status=hello") || !strings.Contains(body, "visibility=public") {
			t.Errorf("unexpected form body: %s", body)
		}
		_ = json.NewEncoder(w).Encode(statusView{ID: "109", URL: "https://mastodon.social/@alice/109"})
	}))
	defer srv.Close()

	res, err := NewClient(WithHTTPClient(srv.Client())).Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "hello"})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if res.ExternalID != "109" {
		t.Errorf("unexpected external id: %s", res.ExternalID)
	}
}

func TestPublish_TooLong(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not reach server")
	}))
	defer srv.Close()

	long := strings.Repeat("好", 501)
	_, err := NewClient().Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: long})
	if !errors.Is(err, social.ErrContentTooLong) {
		t.Fatalf("expected ErrContentTooLong, got %v", err)
	}
}

func TestPublish_RateLimited(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Rate limited"})
	}))
	defer srv.Close()

	_, err := NewClient(WithHTTPClient(srv.Client())).Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "hi"})
	if !errors.Is(err, social.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
}

func TestFetchStats_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/statuses/109" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(statusView{
			ID: "109", FavouritesCount: 7, RepliesCount: 2, ReblogsCount: 4,
		})
	}))
	defer srv.Close()

	stats, err := NewClient(WithHTTPClient(srv.Client())).FetchStats(context.Background(), creds(srv.URL), "109", "")
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if stats.Likes != 7 || stats.Replies != 2 || stats.Reposts != 4 {
		t.Errorf("unexpected stats: %+v", stats)
	}
}

func TestRegistryRegistration(t *testing.T) {
	p, err := social.GetProvider(Platform)
	if err != nil {
		t.Fatalf("mastodon not registered via init(): %v", err)
	}
	if _, ok := p.(*Client); !ok {
		t.Fatalf("registered provider is not *Client")
	}
}

func TestPublish_WithMediaAndInputGuards(t *testing.T) {
	var uploaded, posted bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/media":
			uploaded = true
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "media-1"})
		case "/api/v1/statuses":
			posted = true
			raw, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(raw), "media_ids%5B%5D=media-1") {
				t.Errorf("expected media_ids[]=media-1 in form body, got %s", string(raw))
			}
			_ = json.NewEncoder(w).Encode(statusView{ID: "200", URL: "https://m.example/@a/200"})
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	c := NewClient(WithHTTPClient(srv.Client()))
	if _, err := c.Publish(context.Background(), creds(srv.URL), nil); err == nil {
		t.Fatal("expected error for nil input")
	}
	if _, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{Text: "   "}); err == nil {
		t.Fatal("expected error for empty text and media")
	}

	res, err := c.Publish(context.Background(), creds(srv.URL), &social.PublishInput{
		Text:  "with pic",
		Media: []social.MediaAttachment{{Filename: "a.png", Data: []byte("png")}},
	})
	if err != nil || !uploaded || !posted || res.ExternalID != "200" {
		t.Fatalf("unexpected publish with media result: res=%+v uploaded=%v posted=%v err=%v", res, uploaded, posted, err)
	}
}

func TestFetchInbox_FiltersAndStripsHTML(t *testing.T) {
	oldTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	newTime := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/notifications" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		_, _ = io.WriteString(w, `[
			{"id":"1","type":"mention","created_at":"`+oldTime.Format(time.RFC3339)+`","account":{"username":"old","display_name":"Old"}},
			{"id":"2","type":"mention","created_at":"`+newTime.Format(time.RFC3339)+`","account":{"username":"bob","display_name":"Bob"},"status":{"id":"s2","url":"https://m.example/s2","content":"<p>Hello <b>world</b></p>","account":{"username":"bob","display_name":"Bob"}}},
			{"id":"3","type":"mention","created_at":"`+newTime.Format(time.RFC3339)+`","account":{"username":"carol","display_name":"Carol"}}
		]`)
	}))
	defer srv.Close()

	items, err := NewClient(WithHTTPClient(srv.Client())).FetchInbox(context.Background(), creds(srv.URL), time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("FetchInbox unexpected error: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items after since filter, got %d", len(items))
	}
	if items[0].ExternalID != "s2" || items[0].Content != "Hello world" {
		t.Fatalf("unexpected first inbox item: %+v", items[0])
	}
	if items[1].ExternalID != "3" || items[1].AuthorHandle != "carol" {
		t.Fatalf("unexpected second inbox item: %+v", items[1])
	}
}

func TestClassifyErrorAndHelpers(t *testing.T) {
	if !errors.Is(classifyError(http.StatusForbidden, nil), social.ErrInvalidCredentials) {
		t.Fatal("403 should map to ErrInvalidCredentials")
	}
	if !errors.Is(classifyError(http.StatusNotFound, nil), social.ErrNotFound) {
		t.Fatal("404 should map to ErrNotFound")
	}
	if !errors.Is(classifyError(http.StatusUnprocessableEntity, []byte(`{"error":"Validation failed: character limit"}`)), social.ErrContentTooLong) {
		t.Fatal("422 character limit should map to ErrContentTooLong")
	}
	if err := classifyError(http.StatusInternalServerError, []byte(`{"error":"boom"}`)); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("expected wrapped 500 error, got %v", err)
	}
	if clampUint64(-3) != 0 || clampUint64(5) != 5 {
		t.Fatal("clampUint64 mismatch")
	}
	if !parseMastoTime("not-a-time").IsZero() {
		t.Fatal("invalid time should return zero")
	}
	if got := stripHTMLTags("<p>Hi <span>there</span>!</p>"); got != "Hi there !" {
		t.Fatalf("unexpected stripHTMLTags result: %q", got)
	}
}

func TestDefaultClientBlocksLoopbackSSRF(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("default SafeHTTPClient must not reach loopback server")
	}))
	defer srv.Close()

	err := NewClient().ValidateCredentials(context.Background(), creds(srv.URL))
	if err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("expected SSRF loopback block error, got %v", err)
	}
}
