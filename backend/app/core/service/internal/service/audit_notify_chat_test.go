package service

import (
	"context"
	"testing"
	"time"

	openai "github.com/sashabaranov/go-openai"
	"github.com/tx7do/go-utils/trans"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent/aimessage"
)

func TestNotificationDeliveryStaleAfter(t *testing.T) {
	svc := &NotificationService{log: testLogger()}

	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "")
	if got := svc.deliveryStaleAfter(context.Background()); got != deliverySweepDefaultStaleAfter {
		t.Fatalf("empty env should return default %s, got %s", deliverySweepDefaultStaleAfter, got)
	}

	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "not-a-number")
	if got := svc.deliveryStaleAfter(context.Background()); got != deliverySweepDefaultStaleAfter {
		t.Fatalf("invalid env should return default %s, got %s", deliverySweepDefaultStaleAfter, got)
	}

	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "-5")
	if got := svc.deliveryStaleAfter(context.Background()); got != deliverySweepDefaultStaleAfter {
		t.Fatalf("negative env should return default %s, got %s", deliverySweepDefaultStaleAfter, got)
	}

	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "1")
	if got := svc.deliveryStaleAfter(context.Background()); got != deliverySweepMinStaleAfter {
		t.Fatalf("below-floor env should clamp to min %s, got %s", deliverySweepMinStaleAfter, got)
	}

	t.Setenv("NOTIFICATION_DELIVERY_STALE_MINUTES", "120")
	if got := svc.deliveryStaleAfter(context.Background()); got != 120*time.Minute {
		t.Fatalf("expected 120m, got %s", got)
	}
}

func TestNotificationApplyTemplateWithoutRepo(t *testing.T) {
	svc := &NotificationService{log: testLogger()}
	err := svc.applyTemplate(context.Background(), &notifyV1.SendDirectNotificationRequest{
		TemplateCode: trans.Ptr("welcome"),
	})
	if err == nil {
		t.Fatal("expected error when templateRepo is nil")
	}
}

func TestAiChatHelpers(t *testing.T) {
	cases := map[aimessage.Role]string{
		aimessage.RoleUSER:      openai.ChatMessageRoleUser,
		aimessage.RoleASSISTANT: openai.ChatMessageRoleAssistant,
		aimessage.RoleSYSTEM:    openai.ChatMessageRoleSystem,
		aimessage.Role("OTHER"): openai.ChatMessageRoleUser,
	}
	for in, want := range cases {
		if got := aiRoleToOpenAI(in); got != want {
			t.Fatalf("aiRoleToOpenAI(%q) = %q, want %q", in, got, want)
		}
	}

	if got := truncateRunes("你好世界测试", 4); got != "你好世界" {
		t.Fatalf("truncateRunes CJK got %q, want %q", got, "你好世界")
	}
	if got := truncateRunes("abc", 10); got != "abc" {
		t.Fatalf("truncateRunes short got %q, want %q", got, "abc")
	}

	if ptrStr(nil) != "" {
		t.Fatal("ptrStr(nil) must return empty string")
	}
	s := "hello"
	if ptrStr(&s) != "hello" {
		t.Fatalf("ptrStr(&s) = %q, want %q", ptrStr(&s), "hello")
	}
}
