package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestMoreCoreServiceErrorPaths_Phase161(t *testing.T) {
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())
	ec := newErrEntClient160(t)
	pg := &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}

	// FlowService
	fSvc := NewFlowService(bctx, data.NewFlowRepo(bctx, ec), nil, nil, nil, nil)
	_, err := fSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = fSvc.Get(sysCtx, &flowV1.GetFlowRuleRequest{Id: 1})
	require.Error(t, err)
	_, err = fSvc.Create(sysCtx, &flowV1.CreateFlowRuleRequest{Data: &flowV1.FlowRule{Name: trans.Ptr("f"), TriggerEvent: trans.Ptr("post.published"), Actions: trans.Ptr(`[]`)}})
	require.Error(t, err)
	_, err = fSvc.Update(sysCtx, &flowV1.UpdateFlowRuleRequest{Id: 1, Data: &flowV1.FlowRule{Name: trans.Ptr("f"), TriggerEvent: trans.Ptr("post.published"), Actions: trans.Ptr(`[]`)}})
	require.Error(t, err)
	_, err = fSvc.Delete(sysCtx, &flowV1.DeleteFlowRuleRequest{Id: 1})
	require.Error(t, err)
	require.Error(t, fSvc.ScheduleTickWorker("flow.schedule.tick", &task.FlowScheduleTickPayload{}))
	require.Error(t, fSvc.ExecuteWorker("flow.execute", &task.FlowExecutePayload{Event: "post.published"}))

	// MonitorAlertService
	maSvc := NewMonitorAlertService(bctx, data.NewMonitorAlertRuleRepo(bctx, ec), ec, nil)
	_, err = maSvc.ListMonitorAlertRule(sysCtx, pg)
	require.Error(t, err)
	_, err = maSvc.GetMonitorAlertRule(sysCtx, &monitorAlertV1.GetMonitorAlertRuleRequest{Id: 1})
	require.Error(t, err)
	_, err = maSvc.CreateMonitorAlertRule(sysCtx, &monitorAlertV1.CreateMonitorAlertRuleRequest{Data: &monitorAlertV1.MonitorAlertRule{
		Name: trans.Ptr("m"), Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(), Op: monitorAlertV1.AlertOp_GE.Enum(),
		Threshold: trans.Ptr(10.0), CooldownMinutes: trans.Ptr(uint32(5)), Channel: notifyV1.Channel_EMAIL.Enum(), Target: trans.Ptr("a@b.com"),
	}})
	require.Error(t, err)
	_, err = maSvc.DeleteMonitorAlertRule(sysCtx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{Id: 1})
	require.Error(t, err)

	// NotificationService & channel/rule/template
	ncSvc := NewNotificationChannelService(bctx, data.NewNotificationChannelRepo(bctx, ec), nil)
	_, err = ncSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = ncSvc.Get(sysCtx, &notifyV1.GetNotificationChannelRequest{Id: 1})
	require.Error(t, err)
	_, err = ncSvc.Delete(sysCtx, &notifyV1.DeleteNotificationChannelRequest{Id: 1})
	require.Error(t, err)

	nrSvc := NewNotificationRuleService(bctx, data.NewNotificationRuleRepo(bctx, ec), data.NewNotificationChannelRepo(bctx, ec), nil)
	_, err = nrSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = nrSvc.Get(sysCtx, &notifyV1.GetNotificationRuleRequest{Id: 1})
	require.Error(t, err)
	_, err = nrSvc.Delete(sysCtx, &notifyV1.DeleteNotificationRuleRequest{Id: 1})
	require.Error(t, err)

	ntSvc := NewNotificationTemplateService(bctx, data.NewNotificationTemplateRepo(bctx, ec))
	_, err = ntSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = ntSvc.Get(sysCtx, &notifyV1.GetNotificationTemplateRequest{Id: 1})
	require.Error(t, err)
	_, err = ntSvc.Delete(sysCtx, &notifyV1.DeleteNotificationTemplateRequest{Id: 1})
	require.Error(t, err)

	// AiKnowledgeService & AiAgentService
	kbSvc := NewAiKnowledgeService(bctx, data.NewAiKnowledgeRepo(bctx, ec), data.NewAiProviderRepo(bctx, ec), data.NewAiUsageLogRepo(bctx, ec), nil)
	_, err = kbSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = kbSvc.ListDocs(sysCtx, &aiV1.ListAiDocsRequest{BaseId: 1})
	require.Error(t, err)
	_, err = kbSvc.DeleteDoc(sysCtx, &aiV1.DeleteAiDocRequest{Id: 1})
	require.Error(t, err)

	// Category, Tag, Config, Dict, Language, Menu, OrgUnit, Position, Tenant, Site, Navigation
	catSvc := NewCategoryService(bctx, data.NewCategoryRepo(bctx, ec, data.NewCategoryTranslationRepo(bctx, ec)), nil)
	_, err = catSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = catSvc.Get(sysCtx, &contentV1.GetCategoryRequest{QueryBy: &contentV1.GetCategoryRequest_Id{Id: 1}})
	require.Error(t, err)

	tagSvc := NewTagService(bctx, data.NewTagRepo(bctx, ec, data.NewTagTranslationRepo(bctx, ec)))
	_, err = tagSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = tagSvc.Get(sysCtx, &contentV1.GetTagRequest{QueryBy: &contentV1.GetTagRequest_Id{Id: 1}})
	require.Error(t, err)

	cfgSvc := NewConfigService(bctx, data.NewConfigRepo(bctx, ec, nil))
	_, err = cfgSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = cfgSvc.Get(sysCtx, &configV1.GetConfigRequest{QueryBy: &configV1.GetConfigRequest_Id{Id: 1}})
	require.Error(t, err)

	deRepo := data.NewDictEntryRepo(bctx, ec, data.NewDictEntryI18nRepo(bctx, ec))
	dtSvc := NewDictTypeService(bctx, data.NewDictTypeRepo(bctx, ec, deRepo))
	_, err = dtSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = dtSvc.Get(sysCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 1}})
	require.Error(t, err)

	deSvc := NewDictEntryService(bctx, deRepo)
	_, err = deSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = deSvc.Delete(sysCtx, &dictV1.DeleteDictEntryRequest{})
	require.Error(t, err)

	mSvc := NewMenuService(bctx, data.NewMenuRepo(bctx, ec))
	_, err = mSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = mSvc.Get(sysCtx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: 1}})
	require.Error(t, err)

	oSvc := NewOrgUnitService(bctx, data.NewOrgUnitRepo(bctx, ec), nil)
	_, err = oSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = oSvc.Get(sysCtx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: 1}})
	require.Error(t, err)

	pSvc := NewPositionService(bctx, data.NewPositionRepo(bctx, ec), nil)
	_, err = pSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = pSvc.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: 1}})
	require.Error(t, err)

	siteSvc := NewSiteService(bctx, data.NewSiteRepo(bctx, ec))
	_, err = siteSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = siteSvc.Get(sysCtx, &siteV1.GetSiteRequest{Id: 1})
	require.Error(t, err)

	// InternalMessage repos
	imrRepo := data.NewInternalMessageRecipientRepo(bctx, ec)
	imSvc := NewInternalMessageService(bctx, data.NewInternalMessageRepo(bctx, ec, imrRepo), data.NewInternalMessageCategoryRepo(bctx, ec), imrRepo, nil, nil, nil)
	_, err = imSvc.ListMessage(sysCtx, pg)
	require.Error(t, err)
	_, err = imSvc.GetMessage(sysCtx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: 1}})
	require.Error(t, err)
}
