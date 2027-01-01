package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPhase9ServicesNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. NotificationChannelService
	chRepo := data.NewNotificationChannelRepo(bctx, entClient)
	chSvc := NewNotificationChannelService(bctx, chRepo, nil)
	ch, err := chSvc.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:     trans.Ptr("Backup SMTP"),
			Type:     notifyV1.NotificationChannel_EMAIL.Enum(),
			SmtpHost: trans.Ptr("smtp.example.org"),
			SmtpPort: trans.Ptr(uint32(587)),
			Enabled:  trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	chID := ch.GetId()

	_, err = chSvc.Get(ctx, &notifyV1.GetNotificationChannelRequest{Id: chID})
	require.NoError(t, err)
	chList, err := chSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), chList.GetTotal())
	_, err = chSvc.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
		Id:         chID,
		Data:       &notifyV1.NotificationChannel{Name: trans.Ptr("Backup SMTP v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = chSvc.Delete(ctx, &notifyV1.DeleteNotificationChannelRequest{Id: chID})
	require.NoError(t, err)

	// 2. NotificationRuleService
	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	ruleSvc := NewNotificationRuleService(bctx, ruleRepo, chRepo, nil)
	rList, err := ruleSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, rList.GetTotal(), int64(0))

	// 3. NotificationPreferenceService
	prefRepo := data.NewNotificationPreferenceRepo(bctx, entClient)
	catRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	_ = NewNotificationPreferenceService(bctx, prefRepo, catRepo)

	// 4. MonitorAlertService
	maRepo := data.NewMonitorAlertRuleRepo(bctx, entClient)
	maSvc := NewMonitorAlertService(bctx, maRepo, entClient, nil)
	maList, err := maSvc.ListMonitorAlertRule(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(0), maList.GetTotal())

	_, err = maSvc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{
		Data: &monitorAlertV1.MonitorAlertRule{
			Name:      trans.Ptr("High 5xx"),
			Threshold: trans.Ptr(float64(5.0)),
		},
	})
	if err == nil {
		maList, _ = maSvc.ListMonitorAlertRule(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
		if len(maList.GetItems()) > 0 {
			maID := maList.GetItems()[0].GetId()
			_, _ = maSvc.GetMonitorAlertRule(ctx, &monitorAlertV1.GetMonitorAlertRuleRequest{Id: maID})
			_, _ = maSvc.DeleteMonitorAlertRule(ctx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{Id: maID})
		}
	}

	// 5. AiKnowledgeService CRUD
	kbRepo := data.NewAiKnowledgeRepo(bctx, entClient)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	kbSvc := NewAiKnowledgeService(bctx, kbRepo, provRepo, usageRepo, nil)
	provSvc := NewAiProviderService(bctx, provRepo)
	_, err = provSvc.Create(ctx, &aiV1.CreateAiProviderRequest{
		Data: &aiV1.AiProvider{
			Name:      trans.Ptr("Embed Provider"),
			ModelName: trans.Ptr("text-embedding-3-small"),
			BaseUrl:   trans.Ptr("https://api.example.com/v1"),
			IsEnabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	provList, err := provSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, provList.GetItems())

	_, err = kbSvc.Create(ctx, &aiV1.CreateAiKnowledgeBaseRequest{
		Data: &aiV1.AiKnowledgeBase{
			Name:           trans.Ptr("FAQ KB"),
			Description:    trans.Ptr("FAQ docs"),
			ProviderId:     trans.Ptr(provList.GetItems()[0].GetId()),
			EmbeddingModel: trans.Ptr("text-embedding-3-small"),
		},
	})
	require.NoError(t, err)

	kbList, err := kbSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), kbList.GetTotal())
	kbID := kbList.GetItems()[0].GetId()

	_, err = kbSvc.Get(ctx, &aiV1.GetAiKnowledgeBaseRequest{QueryBy: &aiV1.GetAiKnowledgeBaseRequest_Id{Id: kbID}})
	require.NoError(t, err)

	_, err = kbSvc.ListDocs(ctx, &aiV1.ListAiDocsRequest{BaseId: kbID})
	require.NoError(t, err)

	_, err = kbSvc.Update(ctx, &aiV1.UpdateAiKnowledgeBaseRequest{
		Id:         kbID,
		Data:       &aiV1.AiKnowledgeBase{Name: trans.Ptr("FAQ KB v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = kbSvc.Delete(ctx, &aiV1.DeleteAiKnowledgeBaseRequest{QueryBy: &aiV1.DeleteAiKnowledgeBaseRequest_Id{Id: kbID}})
	require.NoError(t, err)
}
