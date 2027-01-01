package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notificationV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestMoreRepoErrorPaths_Phase154(t *testing.T) {
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())
	ec := newErrEntClient152(t, "simulated db failure 154")
	pg := &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}

	// CategoryRepo
	cat := NewCategoryRepo(bctx, ec, NewCategoryTranslationRepo(bctx, ec))
	_, err := cat.Get(sysCtx, &contentV1.GetCategoryRequest{QueryBy: &contentV1.GetCategoryRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = cat.Create(sysCtx, &contentV1.CreateCategoryRequest{Data: &contentV1.Category{}})
	require.Error(t, err)
	_, err = cat.Update(sysCtx, &contentV1.UpdateCategoryRequest{Id: 1, Data: &contentV1.Category{}})
	require.Error(t, err)
	require.Error(t, cat.Delete(sysCtx, &contentV1.DeleteCategoryRequest{QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: 1}}))

	// TagRepo
	tag := NewTagRepo(bctx, ec, NewTagTranslationRepo(bctx, ec))
	_, err = tag.Get(sysCtx, &contentV1.GetTagRequest{QueryBy: &contentV1.GetTagRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = tag.Create(sysCtx, &contentV1.CreateTagRequest{Data: &contentV1.Tag{}})
	require.Error(t, err)
	_, err = tag.Update(sysCtx, &contentV1.UpdateTagRequest{Id: 1, Data: &contentV1.Tag{}})
	require.Error(t, err)
	require.Error(t, tag.Delete(sysCtx, &contentV1.DeleteTagRequest{QueryBy: &contentV1.DeleteTagRequest_Id{Id: 1}}))

	// CommentRepo
	cmt := NewCommentRepo(bctx, ec)
	_, err = cmt.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = cmt.Get(sysCtx, &commentV1.GetCommentRequest{Id: 1})
	require.Error(t, err)
	_, err = cmt.Create(sysCtx, &commentV1.CreateCommentRequest{Data: &commentV1.Comment{}})
	require.Error(t, err)
	_, err = cmt.Update(sysCtx, &commentV1.UpdateCommentRequest{Id: 1, Data: &commentV1.Comment{}})
	require.Error(t, err)
	require.Error(t, cmt.Delete(sysCtx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 1}}))

	// DictTypeRepo & DictEntryRepo
	de := NewDictEntryRepo(bctx, ec, NewDictEntryI18nRepo(bctx, ec))
	dt := NewDictTypeRepo(bctx, ec, de)
	_, err = dt.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = dt.Get(sysCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, dt.Create(sysCtx, &dictV1.CreateDictTypeRequest{Data: &dictV1.DictType{}}))
	require.Error(t, dt.Delete(sysCtx, 1))

	_, err = de.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = de.Get(sysCtx, &dictV1.GetDictEntryRequest{QueryBy: &dictV1.GetDictEntryRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, de.Create(sysCtx, &dictV1.CreateDictEntryRequest{Data: &dictV1.DictEntry{}}))
	require.Error(t, de.Delete(sysCtx, 1))

	// FileRepo
	fr := NewFileRepo(bctx, ec)
	_, err = fr.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = fr.Get(sysCtx, &storageV1.GetFileRequest{QueryBy: &storageV1.GetFileRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = fr.Create(sysCtx, &storageV1.CreateFileRequest{Data: &storageV1.File{}})
	require.Error(t, err)
	require.Error(t, fr.Delete(sysCtx, &storageV1.DeleteFileRequest{QueryBy: &storageV1.DeleteFileRequest_Id{Id: 1}}))

	// LanguageRepo, MenuRepo, OrgUnitRepo, PositionRepo, TenantRepo
	lr := NewLanguageRepo(bctx, ec)
	_, err = lr.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = lr.List(sysCtx, pg)
	require.Error(t, err)

	mr := NewMenuRepo(bctx, ec)
	_, err = mr.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = mr.Get(sysCtx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, mr.Delete(sysCtx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: 1}}))

	or := NewOrgUnitRepo(bctx, ec)
	_, err = or.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = or.Get(sysCtx, &identityV1.GetOrgUnitRequest{QueryBy: &identityV1.GetOrgUnitRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, or.Delete(sysCtx, &identityV1.DeleteOrgUnitRequest{QueryBy: &identityV1.DeleteOrgUnitRequest_Id{Id: 1}}))

	pos := NewPositionRepo(bctx, ec)
	_, err = pos.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = pos.Get(sysCtx, &identityV1.GetPositionRequest{QueryBy: &identityV1.GetPositionRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, pos.Delete(sysCtx, &identityV1.DeletePositionRequest{QueryBy: &identityV1.DeletePositionRequest_Id{Id: 1}}))

	tr := NewTenantRepo(bctx, ec)
	_, err = tr.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = tr.Get(sysCtx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = tr.Create(sysCtx, &identityV1.Tenant{Name: trans.Ptr("t"), Code: trans.Ptr("t")})
	require.Error(t, err)
	require.Error(t, tr.Delete(sysCtx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 1}}))

	// SiteRepo, NavigationRepo, ConfigRepo, FlowRepo
	sr := NewSiteRepo(bctx, ec)
	_, err = sr.List(sysCtx, pg)
	require.Error(t, err)

	nr := NewNavigationRepo(bctx, ec, NewNavigationItemRepo(bctx, ec))
	_, err = nr.List(sysCtx, pg)
	require.Error(t, err)

	cfg := NewConfigRepo(bctx, ec, nil)
	_, err = cfg.List(sysCtx, pg)
	require.Error(t, err)
	_, err = cfg.Get(sysCtx, &configV1.GetConfigRequest{QueryBy: &configV1.GetConfigRequest_Id{Id: 1}})
	require.Error(t, err)

	flr := NewFlowRepo(bctx, ec)
	_, err = flr.ListEnabledCronRules(sysCtx)
	require.Error(t, err)
	_, err = flr.Create(sysCtx, &flowV1.FlowRule{Name: trans.Ptr("f")})
	require.Error(t, err)
	require.Error(t, flr.Delete(sysCtx, 1))

	// InternalMessage repos & Ai repos
	imr := NewInternalMessageRecipientRepo(bctx, ec)
	im := NewInternalMessageRepo(bctx, ec, imr)
	_, err = im.List(sysCtx, pg)
	require.Error(t, err)
	_, err = im.Get(sysCtx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, im.Delete(sysCtx, 1))

	imc := NewInternalMessageCategoryRepo(bctx, ec)
	_, err = imc.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = imc.List(sysCtx, pg)
	require.Error(t, err)

	np := NewNotificationPreferenceRepo(bctx, ec)
	_, err = np.GetByUserID(sysCtx, 1)
	require.Error(t, err)
	_, err = np.Upsert(sysCtx, 1, &notificationV1.UpdateNotificationPreferenceRequest{}, 1)
	require.Error(t, err)

	apr := NewAiProviderRepo(bctx, ec)
	_, err = apr.GetEnabledDefault(sysCtx)
	require.Error(t, err)
	_, err = apr.List(sysCtx, pg)
	require.Error(t, err)
	_, err = apr.Get(sysCtx, &aiV1.GetAiProviderRequest{QueryBy: &aiV1.GetAiProviderRequest_Id{Id: 1}})
	require.Error(t, err)

	acr := NewAiConversationRepo(bctx, ec)
	_, err = acr.List(sysCtx, pg, 0)
	require.Error(t, err)
	_, err = acr.Get(sysCtx, &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: 1}})
	require.Error(t, err)
}
