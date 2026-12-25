package graphql

import (
	"math"
	"testing"
	"time"

	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

func TestGraphQLMappersAndHelpers(t *testing.T) {
	now := time.Date(2026, 12, 26, 1, 2, 3, 0, time.UTC)

	// mapPost with locale selection and fallback
	post := &contentV1.Post{
		Id:          trans.Ptr(int64(42)),
		Code:        trans.Ptr("code-slug"),
		PublishTime: timestamppb.New(now),
		Translations: []*contentV1.PostTranslation{
			{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("标题"), Slug: trans.Ptr("zh-slug")},
			{LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("Title"), Summary: trans.Ptr("Sum")},
		},
	}
	gp := mapPost(post, "en-US")
	if gp == nil || gp.ID != "42" || *gp.Title != "Title" || *gp.Summary != "Sum" || *gp.Slug != "code-slug" {
		t.Fatalf("unexpected mapped post (en-US): %+v", gp)
	}
	if *gp.PublishTime != "2026-12-26T01:02:03Z" {
		t.Fatalf("unexpected publish time: %s", *gp.PublishTime)
	}
	gpFallback := mapPost(post, "fr-FR")
	if *gpFallback.Title != "标题" || *gpFallback.Slug != "zh-slug" {
		t.Fatalf("expected fallback to first translation, got %+v", gpFallback)
	}
	if mapPost(nil, "") != nil {
		t.Fatal("expected nil for nil post")
	}

	// mapPage & mapSections
	page := &contentV1.Page{
		Id:   trans.Ptr(int64(7)),
		Slug: trans.Ptr("home"),
		Translations: []*contentV1.PageTranslation{
			{LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("Home")},
		},
		Sections: []*contentV1.Section{
			nil,
			{
				Id:        trans.Ptr(int64(1)),
				Name:      trans.Ptr("hero"),
				SortOrder: trans.Ptr(uint32(2)),
				Translations: []*contentV1.SectionTranslation{
					{LanguageCode: trans.Ptr("en-US"), Content: map[string]string{"b": "2", "a": "1"}},
				},
			},
		},
	}
	gpg := mapPage(page, "en-US")
	if gpg == nil || len(gpg.Sections) != 1 || gpg.Sections[0].Content[0].Key != "a" {
		t.Fatalf("unexpected mapped page/sections: %+v", gpg)
	}

	// mapCategory & mapTag
	cat := mapCategory(&contentV1.Category{
		Id:        trans.Ptr(int64(3)),
		Thumbnail: trans.Ptr("thumb.png"),
		Translations: []*contentV1.CategoryTranslation{
			{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("新闻")},
		},
	}, "zh-CN")
	if cat == nil || *cat.Name != "新闻" || *cat.CoverImage != "thumb.png" {
		t.Fatalf("unexpected mapped category: %+v", cat)
	}
	tag := mapTag(&contentV1.Tag{
		Id: trans.Ptr(int64(9)),
		Translations: []*contentV1.TagTranslation{
			{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("Go"), Slug: trans.Ptr("go")},
		},
	}, "zh-CN")
	if tag == nil || *tag.Name != "Go" || *tag.Slug != "go" {
		t.Fatalf("unexpected mapped tag: %+v", tag)
	}

	// pagingRequest & helpers
	big := 999
	neg := -5
	pr := pagingRequest(&neg, &big)
	if pr.GetPage() != 1 || pr.GetPageSize() != 100 {
		t.Fatalf("expected clamped paging (1,100), got (%d,%d)", pr.GetPage(), pr.GetPageSize())
	}
	prDef := pagingRequest(nil, nil)
	if prDef.GetPage() != 1 || prDef.GetPageSize() != 20 {
		t.Fatalf("expected default paging (1,20), got (%d,%d)", prDef.GetPage(), prDef.GetPageSize())
	}
	if _, err := parseID("abc"); err == nil {
		t.Fatal("expected error for non-numeric id")
	}
	if clampInt(int64(math.MaxInt32)+10) != math.MaxInt32 {
		t.Fatal("expected clampInt to cap at MaxInt32")
	}
	if rfc3339(nil) != "" {
		t.Fatal("expected empty string for nil timestamp")
	}
}
