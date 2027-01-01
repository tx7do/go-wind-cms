package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestFlowScheduleAndEnrich_Phase152(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	flowRepo := data.NewFlowRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	fSvc := NewFlowService(bctx, flowRepo, postRepo, pageRepo, nil, nil)

	// Empty cron rules -> nil
	require.NoError(t, fSvc.ScheduleTickWorker("flow.schedule.tick", &task.FlowScheduleTickPayload{}))

	// Create 2 cron rules: one bad cron, one every-minute cron ("* * * * *")
	_, err := flowRepo.Create(sysCtx, &flowV1.FlowRule{
		Name:         trans.Ptr("bad-cron"),
		TriggerEvent: trans.Ptr("schedule.tick"),
		TriggerCron: trans.Ptr("not a cron"),
		Enabled:      trans.Ptr(true),
		Actions:      trans.Ptr(`[]`),
	})
	require.NoError(t, err)
	_, err = flowRepo.Create(sysCtx, &flowV1.FlowRule{
		Name:         trans.Ptr("every-min"),
		TriggerEvent: trans.Ptr("schedule.tick"),
		TriggerCron: trans.Ptr("* * * * *"),
		Enabled:      trans.Ptr(true),
		Actions:      trans.Ptr(`[]`),
	})
	require.NoError(t, err)
	// taskService == nil returns nil cleanly after matching "* * * * *"
	require.NoError(t, fSvc.ScheduleTickWorker("flow.schedule.tick", &task.FlowScheduleTickPayload{}))

	// enrichSnapshot: already complete, post.published (real post), page.published (real page)
	snap := fSvc.enrichSnapshot(sysCtx, "post.published", 1, map[string]string{"title": "T", "slug": "S"})
	require.Equal(t, "T", snap["title"])

	p, err := postRepo.Create(sysCtx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:         trans.Ptr("post-152"),
			Status:       contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			EditorType:   contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("PostTitle152"), Slug: trans.Ptr("post-152")}},
		},
	})
	require.NoError(t, err)
	snap = fSvc.enrichSnapshot(sysCtx, "post.published", p.GetId(), nil)
	require.Equal(t, "PostTitle152", snap["title"])
	require.Equal(t, "post-152", snap["slug"])

	pg, err := pageRepo.Create(sysCtx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:         trans.Ptr("page-152"),
			Status:       contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			EditorType:   contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("PageTitle152"), Slug: trans.Ptr("page-152")}},
		},
	})
	require.NoError(t, err)
	snap = fSvc.enrichSnapshot(sysCtx, "page.published", pg.GetId(), nil)
	require.Equal(t, "PageTitle152", snap["title"])
	require.Equal(t, "page-152", snap["slug"])

	// entityStatus helper for post/page/unknown
	st, err := fSvc.entityStatus(sysCtx, "post.published", p.GetId())
	require.NoError(t, err)
	require.NotEmpty(t, st)
	st, err = fSvc.entityStatus(sysCtx, "page.published", pg.GetId())
	require.NoError(t, err)
	require.NotEmpty(t, st)
	st, _ = fSvc.entityStatus(sysCtx, "unknown.event", 1)
	require.Empty(t, st)
}
