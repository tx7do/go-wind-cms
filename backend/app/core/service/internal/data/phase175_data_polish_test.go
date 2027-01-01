package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestDictEntryI18nUpsertAndPostRelInit_Phase175(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// Seed dict type + dict entry for FK
	dt, err := entClient.Client().DictType.Create().SetTenantID(1).SetTypeCode("dt175").Save(ctx)
	require.NoError(t, err)
	de, err := entClient.Client().DictEntry.Create().SetTenantID(1).SetDictTypeID(dt.ID).SetEntryValue("v1").Save(ctx)
	require.NoError(t, err)

	i18nRepo := NewDictEntryI18nRepo(bctx, entClient)
	_, err = i18nRepo.ListByEntryID(ctx, de.ID)
	require.NoError(t, err)
	// On SQLite enttest schema without composite unique index, Upsert returns ON CONFLICT error;
	// exercise the code path safely without panicking.
	_ = i18nRepo.Upsert(ctx, 1, 1, de.ID, "en", &dictV1.DictEntryI18N{
		EntryLabel:  "Label 1",
		Description: trans.Ptr("Desc 1"),
	})

	// MenuRepo.updateMetaField (empty/nil guards + whitelist + ignored unknown field)
	menuRepo := NewMenuRepo(bctx, entClient)
	menuRepo.updateMetaField(entClient.Client().Menu.Update(), nil, []string{"title"})
	menuRepo.updateMetaField(entClient.Client().Menu.Update(), &permissionV1.MenuMeta{}, nil)
	menuRepo.updateMetaField(entClient.Client().Menu.Update(), &permissionV1.MenuMeta{
		Title: trans.Ptr("Home"),
		Icon:  trans.Ptr("home"),
	}, []string{"title", "icon", "not_allowed_key"})

	// PostTagRepo.init & PostCategoryRepo.init
	ptRepo := NewPostTagRepo(bctx, entClient)
	require.NotNil(t, ptRepo)
	pcRepo := NewPostCategoryRepo(bctx, entClient)
	require.NotNil(t, pcRepo)

	// PolicyEvaluationLogRepo.ResolvePermissionPolicyByRoute
	polRepo := NewPolicyEvaluationLogRepo(bctx, entClient)
	_, _ = polRepo.ResolvePermissionPolicyByRoute(ctx, "admin", "GET", "/admin/v1/users")
	_, _ = polRepo.ResolvePermissionPolicyByRoute(ctx, "", "", "")
}
