package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/accesskey"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func testLogger() *log.Helper {
	return log.NewHelper(log.NewStdLogger(io.Discard))
}

func computeHMACSHA256(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// ─── FlowService: bug regressions & core logic ───

func TestFlowExpandPlaceholdersSinglePass(t *testing.T) {
	svc := &FlowService{log: testLogger()}
	rule := &flowV1.FlowRule{Id: trans.Ptr(int64(9))}
	payload := &task.FlowExecutePayload{
		Event:    "post.published",
		EntityID: 42,
		Snapshot: map[string]string{
			"title":   "Literal {event} and {entity_id}",
			"summary": "Safe",
		},
	}

	got := svc.expandPlaceholders("T={title}; E={event}; ID={entity_id}; R={rule_id}; U={unknown}", rule, payload)
	want := "T=Literal {event} and {entity_id}; E=post.published; ID=42; R=9; U={unknown}"
	if got != want {
		t.Fatalf("expandPlaceholders single-pass failed:\n got: %q\nwant: %q", got, want)
	}
}

func TestFlowDoHTTPActionHMACMatchesWireBody(t *testing.T) {
	const secret = "top-secret-key"

	var gotBody, gotSig, gotUA, gotEvent, gotCustom string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotSig = r.Header.Get("X-Webhook-Signature")
		gotUA = r.Header.Get("User-Agent")
		gotEvent = r.Header.Get("X-Flow-Event")
		gotCustom = r.Header.Get("X-Custom")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	svc := &FlowService{log: testLogger(), httpClient: srv.Client()}
	rule := &flowV1.FlowRule{Id: trans.Ptr(int64(7))}
	payload := &task.FlowExecutePayload{
		Event:    "post.published",
		EntityID: 123,
		TenantID: 1,
		Snapshot: map[string]string{"title": "Hello"},
	}

	t.Run("custom body signature matches exact wire body", func(t *testing.T) {
		ok, status, errMsg := svc.doHTTPAction(flowAction{
			Type:   "http",
			URL:    srv.URL,
			Method: "POST",
			Secret: secret,
			Body:   `{"msg":"{title}","id":{entity_id}}`,
			Headers: map[string]string{
				"X-Custom":   "ok",
				"User-Agent": "evil-override",
			},
		}, rule, payload)
		if !ok || status != 200 || errMsg != "" {
			t.Fatalf("expected ok, got ok=%v status=%d err=%q", ok, status, errMsg)
		}
		if gotBody != `{"msg":"Hello","id":123}` {
			t.Fatalf("unexpected body: %q", gotBody)
		}
		wantSig := computeHMACSHA256(secret, gotBody)
		if gotSig != wantSig {
			t.Fatalf("HMAC mismatch: got=%s want=%s", gotSig, wantSig)
		}
		if gotUA != "GoWind-Content-Hub-Flow/1.0" {
			t.Fatalf("User-Agent override should be blocked, got %q", gotUA)
		}
		if gotEvent != "post.published" || gotCustom != "ok" {
			t.Fatalf("unexpected headers: event=%q custom=%q", gotEvent, gotCustom)
		}
	})

	t.Run("default envelope signature matches exact wire body", func(t *testing.T) {
		ok, status, errMsg := svc.doHTTPAction(flowAction{
			Type:   "http",
			URL:    srv.URL,
			Method: "POST",
			Secret: secret,
		}, rule, payload)
		if !ok || status != 200 || errMsg != "" {
			t.Fatalf("expected ok, got ok=%v status=%d err=%q", ok, status, errMsg)
		}
		wantSig := computeHMACSHA256(secret, gotBody)
		if gotSig != wantSig {
			t.Fatalf("default envelope HMAC mismatch: got=%s want=%s", gotSig, wantSig)
		}
	})

	t.Run("GET request signs envelope and sends empty body", func(t *testing.T) {
		ok, status, errMsg := svc.doHTTPAction(flowAction{
			Type:   "http",
			URL:    srv.URL,
			Method: "GET",
			Secret: secret,
		}, rule, payload)
		if !ok || status != 200 || errMsg != "" {
			t.Fatalf("expected ok, got ok=%v status=%d err=%q", ok, status, errMsg)
		}
		if gotBody != "" {
			t.Fatalf("GET should have empty body, got %q", gotBody)
		}
		if !strings.HasPrefix(gotSig, "sha256=") {
			t.Fatalf("expected signature header on GET, got %q", gotSig)
		}
	})

	t.Run("invalid method and too many headers rejected", func(t *testing.T) {
		if ok, _, _ := svc.doHTTPAction(flowAction{URL: srv.URL, Method: "DELETE"}, rule, payload); ok {
			t.Fatal("expected DELETE to be rejected")
		}
		headers := map[string]string{"a": "1", "b": "2", "c": "3", "d": "4", "e": "5", "f": "6", "g": "7", "h": "8", "i": "9"}
		if ok, _, _ := svc.doHTTPAction(flowAction{URL: srv.URL, Method: "POST", Headers: headers}, rule, payload); ok {
			t.Fatal("expected >8 headers to be rejected")
		}
	})
}

func TestFlowPostWebhook(t *testing.T) {
	const secret = "wh-secret"
	var gotBody, gotSig string
	statusCode := http.StatusAccepted
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotSig = r.Header.Get("X-Webhook-Signature")
		w.WriteHeader(statusCode)
	}))
	defer srv.Close()

	svc := &FlowService{log: testLogger(), httpClient: srv.Client()}
	payload := &task.FlowExecutePayload{Event: "page.created", EntityID: 5, RuleID: 2, TenantID: 3}

	ok, code, _ := svc.postWebhook(flowAction{URL: srv.URL, Secret: secret}, payload)
	if !ok || code != http.StatusAccepted {
		t.Fatalf("expected 202 ok, got ok=%v code=%d", ok, code)
	}
	if gotSig != computeHMACSHA256(secret, gotBody) {
		t.Fatalf("webhook signature mismatch")
	}

	statusCode = http.StatusBadGateway
	ok, code, msg := svc.postWebhook(flowAction{URL: srv.URL}, payload)
	if ok || code != http.StatusBadGateway || msg == "" {
		t.Fatalf("expected 502 failure, got ok=%v code=%d msg=%q", ok, code, msg)
	}
}

func TestFlowValidation(t *testing.T) {
	svc := &FlowService{log: testLogger()}

	if err := svc.validateActions(""); err == nil {
		t.Fatal("empty actions must fail")
	}
	if err := svc.validateActions("not json"); err == nil {
		t.Fatal("invalid JSON actions must fail")
	}
	if err := svc.validateActions(`[{"type":"webhook"}]`); err == nil {
		t.Fatal("webhook without url must fail")
	}
	if err := svc.validateActions(`[{"type":"http","url":"https://x.com","method":"PUT"}]`); err == nil {
		t.Fatal("http PUT must fail")
	}
	if err := svc.validateActions(`[{"type":"notification","title":"t","content":"c"}]`); err == nil {
		t.Fatal("notification without targets must fail")
	}
	if err := svc.validateActions(`[{"type":"delay","seconds":0}]`); err == nil {
		t.Fatal("delay 0 must fail")
	}
	if err := svc.validateActions(`[{"type":"unknown"}]`); err == nil {
		t.Fatal("unsupported type must fail")
	}
	validActions := `[
		{"type":"webhook","url":"https://example.com/hook"},
		{"type":"http","url":"https://example.com/api","method":"GET"},
		{"type":"notification","title":"t","content":"c","target_user_ids":[1]},
		{"type":"delay","seconds":60}
	]`
	if err := svc.validateActions(validActions); err != nil {
		t.Fatalf("expected valid actions, got %v", err)
	}
	if err := svc.validateOptionalActions(""); err != nil {
		t.Fatalf("empty optional actions should pass: %v", err)
	}
	if err := svc.validateTriggerCron(&flowV1.FlowRule{TriggerCron: trans.Ptr("*/5 * * * *")}); err != nil {
		t.Fatalf("valid cron should pass: %v", err)
	}
	if err := svc.validateTriggerCron(&flowV1.FlowRule{TriggerCron: trans.Ptr("invalid cron")}); err == nil {
		t.Fatal("invalid cron should fail")
	}
	if err := svc.validateConditions(`[{"field":"status","op":"eq","value":"PUBLISHED"}]`); err != nil {
		t.Fatalf("valid condition should pass: %v", err)
	}
	if err := svc.validateConditions(`[{"field":"status","op":"bogus","value":"x"}]`); err == nil {
		t.Fatal("unsupported op should fail")
	}
	if err := svc.validateConditions(`[{"field":"","op":"eq","value":"x"}]`); err == nil {
		t.Fatal("empty field should fail")
	}
}

// ─── WebhookService: URL scheme bug regression & delivery ───

func TestWebhookUpdateRejectsInvalidScheme(t *testing.T) {
	svc := &WebhookService{log: testLogger()}
	ctx := context.Background()

	for _, badURL := range []string{"file:///etc/passwd", "gopher://127.0.0.1:6379", "ftp://example.com"} {
		_, err := svc.Update(ctx, &webhookV1.UpdateWebhookRequest{
			Id:   1,
			Data: &webhookV1.Webhook{Url: trans.Ptr(badURL)},
		})
		if err == nil {
			t.Errorf("Update should reject url %q", badURL)
		}
		_, err = svc.Create(ctx, &webhookV1.CreateWebhookRequest{
			Data: &webhookV1.Webhook{Url: trans.Ptr(badURL)},
		})
		if err == nil {
			t.Errorf("Create should reject url %q", badURL)
		}
	}
}

func TestWebhookPostSignatureAndStatus(t *testing.T) {
	const secret = "s3cr3t"
	var gotBody, gotSig, gotEvent string
	respCode := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		gotSig = r.Header.Get("X-Webhook-Signature")
		gotEvent = r.Header.Get("X-Webhook-Event")
		w.WriteHeader(respCode)
	}))
	defer srv.Close()

	svc := &WebhookService{log: testLogger(), httpClient: srv.Client()}
	ok, status, errMsg, _ := svc.post(srv.URL, secret, "post.published", 1, 2, 3)
	if !ok || status != 200 || errMsg != "" {
		t.Fatalf("expected success, got ok=%v status=%d err=%q", ok, status, errMsg)
	}
	if gotEvent != "post.published" || gotSig != computeHMACSHA256(secret, gotBody) {
		t.Fatalf("header/signature mismatch: event=%q sig=%q", gotEvent, gotSig)
	}

	respCode = http.StatusInternalServerError
	ok, status, errMsg, _ = svc.post(srv.URL, "", "post.deleted", 1, 2, 3)
	if ok || status != 500 || !strings.Contains(errMsg, "500") {
		t.Fatalf("expected 500 failure, got ok=%v status=%d err=%q", ok, status, errMsg)
	}
}

// ─── ContentHealthService: bug regressions ───

func TestCountDistinctPostsWithHashInTitle(t *testing.T) {
	lines := []string{
		"《Release Notes (#99)》(#1) zh-CN 缺少摘要",
		"《Release Notes (#99)》(#1) 疑似死链 https://dead.example (HTTP 404)",
		"《Another (#99)》(#2) en-US 缺少摘要",
	}
	if got := countDistinctPosts(lines); got != 2 {
		t.Fatalf("countDistinctPosts = %d, want 2 (lines=%v)", got, lines)
	}
	if got := len(flattenIssues(map[int64][]string{1: lines[:2], 2: lines[2:]})); got != 3 {
		t.Fatalf("flattenIssues len = %d, want 3", got)
	}
	if got := firstNonEmptyMcp("", "fallback"); got != "fallback" {
		t.Fatalf("firstNonEmptyMcp = %q", got)
	}
}

func TestContentHealthProbeLinkFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/no-head":
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			w.WriteHeader(http.StatusOK)
		case "/not-impl":
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusNotImplemented)
				return
			}
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	svc := &ContentHealthService{log: testLogger(), httpClient: srv.Client()}

	if code, err := svc.probeLink(srv.URL + "/ok"); err != nil || code != 200 {
		t.Fatalf("/ok got code=%d err=%v", code, err)
	}
	if code, err := svc.probeLink(srv.URL + "/no-head"); err != nil || code != 200 {
		t.Fatalf("/no-head got code=%d err=%v", code, err)
	}
	if code, err := svc.probeLink(srv.URL + "/not-impl"); err != nil || code != 404 {
		t.Fatalf("/not-impl got code=%d err=%v", code, err)
	}
	if _, err := svc.probeLink("://bad url"); err == nil {
		t.Fatal("invalid URL should return error")
	}
}

// ─── FormSubmissionService ───

func TestParseAndValidateFormData(t *testing.T) {
	fields, err := parseFormFields(nil)
	if err != nil || len(fields) != 0 {
		t.Fatalf("nil config should give empty fields, got %v %v", fields, err)
	}
	if _, err := parseFormFields(map[string]string{"fields": "not-json"}); err == nil {
		t.Fatal("invalid fields JSON should fail")
	}
	if _, err := parseFormFields(map[string]string{"fields": `[{"type":"text"}]`}); err == nil {
		t.Fatal("missing field name should fail")
	}

	raw, _ := json.Marshal([]formField{
		{Name: "email", Type: "email", Required: true},
		{Name: "note", Type: "text", Required: false},
	})
	fields, err = parseFormFields(map[string]string{"fields": string(raw)})
	if err != nil || len(fields) != 2 {
		t.Fatalf("parse valid fields failed: %v", err)
	}

	if err := validateFormData(fields, map[string]string{"email": "a@b.com", "note": "hi"}); err != nil {
		t.Fatalf("valid submission should pass: %v", err)
	}
	if err := validateFormData(fields, map[string]string{"note": "hi"}); err == nil {
		t.Fatal("missing required field should fail")
	}
	if err := validateFormData(fields, map[string]string{"email": ""}); err == nil {
		t.Fatal("empty required field should fail")
	}
	if err := validateFormData(fields, map[string]string{"email": "a@b.com", "extra": "x"}); err == nil {
		t.Fatal("unknown field should fail")
	}
	if err := validateFormData(fields, map[string]string{"email": strings.Repeat("a", formMaxValueBytes+1)}); err == nil {
		t.Fatal("oversized value should fail")
	}
	tooMany := make(map[string]string, formMaxFields+1)
	for i := 0; i <= formMaxFields; i++ {
		tooMany[strings.Repeat("k", i+1)] = "v"
	}
	if err := validateFormData(fields, tooMany); err == nil {
		t.Fatal("too many fields should fail")
	}
}

// ─── ExperimentService ───

func TestExperimentStateMachineAndVariants(t *testing.T) {
	draft := contentV1.Experiment_EXPERIMENT_STATUS_DRAFT
	running := contentV1.Experiment_EXPERIMENT_STATUS_RUNNING
	paused := contentV1.Experiment_EXPERIMENT_STATUS_PAUSED
	ended := contentV1.Experiment_EXPERIMENT_STATUS_ENDED

	cases := []struct {
		from, to contentV1.Experiment_Status
		want     bool
	}{
		{draft, running, true},
		{draft, ended, true},
		{draft, paused, false},
		{running, paused, true},
		{running, ended, true},
		{running, draft, false},
		{paused, running, true},
		{paused, ended, true},
		{ended, running, false},
		{ended, draft, false},
	}
	for _, c := range cases {
		if got := canTransition(c.from, c.to); got != c.want {
			t.Errorf("canTransition(%s -> %s) = %v, want %v", c.from, c.to, got, c.want)
		}
	}

	if err := validateVariants([]*contentV1.ExperimentVariant{{Name: trans.Ptr("")}}); err == nil {
		t.Fatal("empty variant name should fail")
	}
	if err := validateVariants([]*contentV1.ExperimentVariant{{Name: trans.Ptr("A")}, {Name: trans.Ptr("A")}}); err == nil {
		t.Fatal("duplicate variant name should fail")
	}
	if err := validateVariants([]*contentV1.ExperimentVariant{{Name: trans.Ptr("A"), Weight: trans.Ptr(int32(-1))}}); err == nil {
		t.Fatal("negative weight should fail")
	}
	if err := validateVariants([]*contentV1.ExperimentVariant{{Name: trans.Ptr("A"), Weight: trans.Ptr(int32(60))}, {Name: trans.Ptr("B"), Weight: trans.Ptr(int32(50))}}); err == nil {
		t.Fatal("weight sum > 100 should fail")
	}
	if err := validateVariants([]*contentV1.ExperimentVariant{{Name: trans.Ptr("A"), Conditions: trans.Ptr("{bad")}}); err == nil {
		t.Fatal("invalid conditions JSON should fail")
	}
	if err := validateVariants([]*contentV1.ExperimentVariant{{Name: trans.Ptr("A"), Sections: trans.Ptr("[bad")}}); err == nil {
		t.Fatal("invalid sections JSON should fail")
	}
	if err := validateVariants([]*contentV1.ExperimentVariant{
		{Name: trans.Ptr("control"), Weight: trans.Ptr(int32(50)), Conditions: trans.Ptr(`[{"field":"locale","value":"zh-CN"}]`)},
		{Name: trans.Ptr("treatment"), Weight: trans.Ptr(int32(50)), Sections: trans.Ptr(`{"sections":[]}`)},
	}); err != nil {
		t.Fatalf("valid variants should pass: %v", err)
	}
}

// ─── OnlineSessionService ───

func TestEntriesToProto(t *testing.T) {
	now := time.Now().Unix()
	entries := []data.SessionEntry{
		{Jti: "nil-meta", UserId: 1, Meta: nil},
		{Jti: "old", UserId: 2, ClientType: authenticationV1.ClientType_admin, Meta: &data.SessionMeta{Username: "Alice", Ip: "10.0.0.1", LoginAt: now - 100}},
		{Jti: "new", UserId: 3, ClientType: authenticationV1.ClientType_app, Meta: &data.SessionMeta{Username: "Bob", Ip: "10.0.0.2", LoginAt: now}},
	}

	got := entriesToProto(entries, "", "old")
	if len(got) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(got))
	}
	if got[0].GetJti() != "new" || got[0].GetCurrent() {
		t.Fatalf("expected newest non-current first, got %+v", got[0])
	}
	if got[1].GetJti() != "old" || !got[1].GetCurrent() {
		t.Fatalf("expected old current second, got %+v", got[1])
	}

	filtered := entriesToProto(entries, "alice", "")
	if len(filtered) != 1 || filtered[0].GetJti() != "old" {
		t.Fatalf("keyword filter failed: %+v", filtered)
	}
}

// ─── AccessKey / MFA / ForgotPassword / EditLock / ReferenceTracking helpers ───

func TestMiscServiceHelpers(t *testing.T) {
	tok, err := randomToken("ak-", 8)
	if err != nil || !strings.HasPrefix(tok, "ak-") || len(tok) != 3+16 {
		t.Fatalf("randomToken = %q, err=%v", tok, err)
	}
	if len(hashSecret("secret")) != 64 {
		t.Fatal("hashSecret should return 64-char hex SHA-256")
	}
	off := accesskey.StatusOff
	on := accesskey.StatusOn
	if statusProto(nil) != nil || *statusProto(&off) != 0 && statusProto(&off).String() != "OFF" {
		t.Fatalf("unexpected statusProto(off) = %v", statusProto(&off))
	}
	if statusProto(&on).String() != "ON" {
		t.Fatalf("unexpected statusProto(on) = %v", statusProto(&on))
	}
	if timestampOf(nil) != nil || timestampOf(&time.Time{}) != nil {
		t.Fatal("zero/nil time should yield nil timestamp")
	}
	if ts := timestampOf(trans.Ptr(time.Now())); ts == nil || !ts.IsValid() {
		t.Fatal("non-zero time should yield valid timestamp")
	}
	_ = timestamppb.Now()

	// MFA parseUint32
	if parseUint32(" 42 ") != 42 || parseUint32("abc") != 0 || parseUint32("99999999999999") != 0 || parseUint32("") != 0 {
		t.Fatal("parseUint32 edge cases failed")
	}

	// ForgotPassword helpers
	code1 := generateVCode()
	code2 := generateVCode()
	if len(code1) != 6 || len(code2) != 6 {
		t.Fatalf("generateVCode should be 6 digits: %q, %q", code1, code2)
	}
	if title, body := passwordResetCodeText(alertLocaleEnUS, "123456"); !strings.Contains(title, "123456") || !strings.Contains(body, "10 minutes") {
		t.Fatalf("en reset text unexpected: %q / %q", title, body)
	}
	if title, body := passwordResetCodeText(alertLocaleZhCN, "654321"); !strings.Contains(title, "654321") || !strings.Contains(body, "10 分钟") {
		t.Fatalf("zh reset text unexpected: %q / %q", title, body)
	}

	// EditLock helpers
	if editLockKey("post", 9) != "gowind-cms:editlock:post:9" {
		t.Fatalf("editLockKey unexpected: %q", editLockKey("post", 9))
	}
	if firstNonEmpty("", "b", "c") != "b" || firstNonEmpty("", "") != "" {
		t.Fatal("firstNonEmpty failed")
	}

	// ReferenceTracking helpers
	urls := extractImageURLs(`<img src="https://a.com/1.png"><img src='https://a.com/2.jpg'><img src=https://a.com/3.webp> ![alt](https://a.com/4.gif)`)
	if len(urls) != 4 {
		t.Fatalf("extractImageURLs got %d (%v), want 4", len(urls), urls)
	}
	if !isURLLike("https://a.com/x") || !isURLLike("http://a.com/x") || isURLLike("/rel/x") {
		t.Fatal("isURLLike failed")
	}
	secURLs := extractSectionContentURLs([]*contentV1.Section{
		nil,
		{
			Translations: []*contentV1.SectionTranslation{
				{Content: map[string]string{
					"hero":    "https://cdn.example.com/hero.png",
					"gallery": `[{"url":"https://cdn.example.com/g1.png"},"<img src=\"https://cdn.example.com/g2.png\">"]`,
				}},
			},
		},
	})
	if len(secURLs) != 3 {
		t.Fatalf("extractSectionContentURLs got %d (%v), want 3", len(secURLs), secURLs)
	}
}

func TestCommentModerationFailOpenOnNilDeps(t *testing.T) {
	svc := &CommentService{log: testLogger()}
	if err := svc.moderateCommentAI(context.Background(), "hello world"); err != nil {
		t.Fatalf("nil deps should fail-open, got %v", err)
	}
}

func TestOidcConsumeStateFailClosed(t *testing.T) {
	svc := &AuthenticationService{log: testLogger()}
	if err := svc.oidcConsumeState(context.Background(), ""); err == nil {
		t.Fatal("empty oidc state must be rejected")
	}
	if err := svc.oidcConsumeState(context.Background(), "some-state"); err == nil {
		t.Fatal("nil redis client must fail-closed on oidc state check")
	}
}

func TestTenantQuotaWatermarkCopy(t *testing.T) {
	hits := []QuotaWatermarkHit{
		{TenantID: 1, TenantName: "Acme", QuotaType: "USER_LIMIT", Used: 8, Limit: 10, RatioPct: 80},
	}
	if title := watermarkTitle("zh-cn", "Acme"); !strings.Contains(title, "Acme") {
		t.Fatalf("zh title unexpected: %q", title)
	}
	if title := watermarkTitle("en-us", "Acme"); !strings.Contains(title, "Tenant Quota Watermark Alert") {
		t.Fatalf("en title unexpected: %q", title)
	}
	if body := watermarkBody("EN-US", "Acme", hits); !strings.Contains(body, "USER_LIMIT") || !strings.Contains(body, "80%") {
		t.Fatalf("en body unexpected: %q", body)
	}
	if body := watermarkBody("fr-FR", "Acme", hits); !strings.Contains(body, "配额") {
		t.Fatalf("unknown locale should fall back to zh-cn: %q", body)
	}
}

func TestMonitorAlertValidationBreachAndCopy(t *testing.T) {
	// Validation
	if err := validateAlertRule(nil); err == nil {
		t.Fatal("nil rule should fail")
	}
	if err := validateAlertRule(&monitorAlertV1.MonitorAlertRule{
		Metric:  monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum(),
		Channel: notifyV1.Channel_EMAIL.Enum(),
		Target:  trans.Ptr("ops@example.com"),
	}); err != nil {
		t.Fatalf("DB_PING_FAIL without op/threshold should pass: %v", err)
	}
	if err := validateAlertRule(&monitorAlertV1.MonitorAlertRule{
		Metric:  monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
		Channel: notifyV1.Channel_WEBHOOK.Enum(),
		Target:  trans.Ptr("https://hooks.example.com"),
	}); err == nil {
		t.Fatal("non-boolean metric without op/threshold should fail")
	}
	if err := validateAlertRule(&monitorAlertV1.MonitorAlertRule{
		Metric:    monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
		Channel:   notifyV1.Channel_SMS.Enum(),
		Target:    trans.Ptr("13800000000"),
		Op:        monitorAlertV1.AlertOp_GE.Enum(),
		Threshold: trans.Ptr(float64(100)),
	}); err == nil {
		t.Fatal("SMS channel should be rejected")
	}

	// isBreached
	pingRule := &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum()}
	if isBreached(pingRule, 0) || !isBreached(pingRule, 1) {
		t.Fatal("DB_PING_FAIL breach check failed")
	}
	geRule := &monitorAlertV1.MonitorAlertRule{
		Name: trans.Ptr("High Goroutines"), Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
		Op: monitorAlertV1.AlertOp_GE.Enum(), Threshold: trans.Ptr(float64(500)), CooldownMinutes: trans.Ptr(uint32(10)),
	}
	if isBreached(geRule, 499) || !isBreached(geRule, 500) {
		t.Fatal("GE breach check failed")
	}
	leRule := &monitorAlertV1.MonitorAlertRule{
		Metric: monitorAlertV1.MonitorMetric_DB_OPEN_CONNECTIONS.Enum(),
		Op: monitorAlertV1.AlertOp_LE.Enum(), Threshold: trans.Ptr(float64(5)),
	}
	if !isBreached(leRule, 5) || isBreached(leRule, 6) {
		t.Fatal("LE breach check failed")
	}

	// cooldownElapsed
	now := time.Now()
	if !cooldownElapsed(geRule, now) {
		t.Fatal("nil lastAlertedAt should allow alert")
	}
	geRule.LastAlertedAt = timestamppb.New(now.Add(-5 * time.Minute))
	if cooldownElapsed(geRule, now) {
		t.Fatal("5m < 10m cooldown should not elapse")
	}
	geRule.LastAlertedAt = timestamppb.New(now.Add(-11 * time.Minute))
	if !cooldownElapsed(geRule, now) {
		t.Fatal("11m >= 10m cooldown should elapse")
	}

	// alertText & normalizeLocaleTag
	if normalizeLocaleTag("  EN_US ") != "en-us" {
		t.Fatal("normalizeLocaleTag failed")
	}
	title, body := alertText(alertLocaleEnUS, geRule, 600, false, now)
	if !strings.Contains(title, "[Alert]") || !strings.Contains(body, "600.00") {
		t.Fatalf("en alertText unexpected: %q / %q", title, body)
	}
	title, _ = alertText(alertLocaleZhCN, geRule, 100, true, now)
	if !strings.Contains(title, "[已恢复]") {
		t.Fatalf("zh resolved title unexpected: %q", title)
	}
}

type fakeCoreUserRepo struct {
	data.UserRepo
	users map[int64]*identityV1.User
}

func (f *fakeCoreUserRepo) Get(_ context.Context, req *identityV1.GetUserRequest) (*identityV1.User, error) {
	return f.users[req.GetId()], nil
}

func TestRoleUnassignCrossTenantForbiddenAndHelpers(t *testing.T) {
	svc := &RoleService{
		log: testLogger(),
		userRepo: &fakeCoreUserRepo{
			users: map[int64]*identityV1.User{
				200: {Id: trans.Ptr(int64(200)), TenantId: trans.Ptr(int64(2))},
			},
		},
	}

	// Tenant 1 caller tries to unassign roles from Tenant 2 user -> 403
	tenant1Ctx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(10, 1, 0, "", identityV1.DataScope_ALL))
	if _, err := svc.UnassignRolesFromUser(tenant1Ctx, &permissionV1.UnassignRolesFromUserRequest{
		UserId:  200,
		RoleIds: []int64{1},
	}); err == nil {
		t.Fatal("cross-tenant UnassignRolesFromUser must be forbidden")
	}

	// Update with missing role ID in both req.Id and req.Data.Id -> 400
	if _, err := svc.Update(tenant1Ctx, &permissionV1.UpdateRoleRequest{
		Data: &permissionV1.Role{},
	}); err == nil {
		t.Fatal("Update with zero role ID must fail")
	}

	// Helpers
	if !hasMaskPath(nil, "parent_id") || !hasMaskPath(&fieldmaskpb.FieldMask{Paths: []string{"parentId"}}, "parent_id", "parentId") {
		t.Fatal("hasMaskPath failed")
	}
	if hasMaskPath(&fieldmaskpb.FieldMask{Paths: []string{"name"}}, "parent_id", "parentId") {
		t.Fatal("hasMaskPath false positive")
	}
	if !containsPermission([]string{"a", "b"}, "b") || containsPermission([]string{"a"}, "c") {
		t.Fatal("containsPermission failed")
	}
	if normalizeLoginVerifyError(authenticationV1.ErrorUserFreeze("frozen")).Error() != authenticationV1.ErrorInvalidPassword("invalid username or password").Error() {
		t.Fatal("normalizeLoginVerifyError should mask USER_FREEZE as generic invalid password")
	}
}

func TestSocialTenantHelpers(t *testing.T) {
	if tid, ok := maybeTenantFromViewerSocial(context.Background()); ok || tid != 0 {
		t.Fatalf("empty ctx should return (0, false), got (%d, %v)", tid, ok)
	}
	sysCtx := appViewer.NewSystemViewerContext(context.Background())
	if tid, ok := maybeTenantFromViewerSocial(sysCtx); ok || tid != 0 {
		t.Fatalf("system viewer (tid=0) should return (0, false), got (%d, %v)", tid, ok)
	}
	if tid := socialTenantIDFromViewerContext(sysCtx); tid != 0 {
		t.Fatalf("socialTenantIDFromViewerContext(sysCtx) = %d, want 0", tid)
	}
	userCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 7, 0, "", identityV1.DataScope_ALL))
	if tid, ok := maybeTenantFromViewerSocial(userCtx); !ok || tid != 7 {
		t.Fatalf("user viewer should return (7, true), got (%d, %v)", tid, ok)
	}
	if tid := socialTenantIDFromViewerContext(userCtx); tid != 7 {
		t.Fatalf("socialTenantIDFromViewerContext(userCtx) = %d, want 7", tid)
	}
}

func TestAiKnowledgeNilRequestGuards(t *testing.T) {
	svc := &AiKnowledgeService{log: testLogger()}
	if _, err := svc.Create(context.Background(), nil); err == nil {
		t.Fatal("Create(nil) should return 400 instead of panicking")
	}
	if _, err := svc.Update(context.Background(), nil); err == nil {
		t.Fatal("Update(nil) should return 400 instead of panicking")
	}
	if got := vectorToLiteral([]float32{0.5, -1, 0}); got != "[0.5,-1,0]" {
		t.Fatalf("vectorToLiteral unexpected: %q", got)
	}

	convSvc := &AiConversationService{log: testLogger()}
	if _, err := convSvc.Update(context.Background(), nil); err == nil {
		t.Fatal("AiConversationService.Update(nil) should return 400 instead of panicking")
	}
}

func TestNotificationChannelDeleteValidation(t *testing.T) {
	svc := &NotificationChannelService{log: testLogger()}
	if _, err := svc.Delete(context.Background(), nil); err == nil {
		t.Fatal("Delete(nil) should fail with 400")
	}
}

func TestSearchServiceFailClosedAndReindexGuards(t *testing.T) {
	svc := &SearchService{log: testLogger()}

	// No viewer & no metadata -> fail-closed empty result (does not touch searchRepo)
	res, err := svc.Search(context.Background(), "hello", "zh-CN", "POST_STATUS_PUBLISHED", 1, 10)
	if err != nil || len(res.Hits) != 0 || res.Total != 0 {
		t.Fatalf("expected fail-closed empty search result, got %+v err=%v", res, err)
	}
	titles, err := svc.SearchPostsSuggest(context.Background(), "he", "zh-CN", 5)
	if err != nil || len(titles) != 0 {
		t.Fatalf("expected fail-closed empty suggest result, got %v err=%v", titles, err)
	}
	if tid := tenantIDFromGlobalMetadata(context.Background()); tid != 0 {
		t.Fatalf("expected 0 tenant id without metadata, got %d", tid)
	}

	// ReindexPost guards: nil payload, unsupported entity, unknown op
	if err := svc.ReindexPost("search.reindex", nil); err != nil {
		t.Fatalf("nil payload should return nil, got %v", err)
	}
	if err := svc.ReindexPost("search.reindex", &task.SearchReindexPayload{Entity: "page", ID: 1}); err != nil {
		t.Fatalf("unsupported entity should return nil, got %v", err)
	}
	if err := svc.ReindexPost("search.reindex", &task.SearchReindexPayload{Entity: "post", ID: 1, Op: "noop"}); err != nil {
		t.Fatalf("unknown op should return nil, got %v", err)
	}
}
