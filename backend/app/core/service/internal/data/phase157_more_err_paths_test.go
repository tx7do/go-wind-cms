package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestMoreHelperErrorPaths_Phase157(t *testing.T) {
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())
	t5Ctx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 5, 0, "", identityV1.DataScope_ALL))
	ec := newErrEntClient152(t, "simulated db failure 157")

	// PermissionRepo helpers
	rpRepo := NewRolePermissionRepo(bctx, ec)
	pm := NewPermissionRepo(bctx, ec, NewPermissionApiRepo(bctx, ec), NewPermissionMenuRepo(bctx, ec), rpRepo)
	_, err := pm.ListPermissionCodesByIds(sysCtx, []int64{1})
	require.Error(t, err)
	require.Error(t, pm.UpdateForSync(sysCtx, 1, &permissionV1.Permission{Name: trans.Ptr("p"), Code: trans.Ptr("p")}))
	require.Error(t, pm.DeleteByIDs(sysCtx, []int64{1}))
	require.Error(t, pm.CleanPermissionsByCodes(sysCtx, []string{"p"}))

	// RoleRepo helpers
	rr := NewRoleRepo(bctx, ec, rpRepo, pm, NewRoleMetadataRepo(bctx, ec), NewUserRoleRepo(bctx, ec))
	_, err = rr.ListPermissionIDsByRoleIDs(sysCtx, []int64{1})
	require.Error(t, err)
	_, err = rr.ListPermissionIDsByRoleCodes(t5Ctx, []string{"r"})
	require.Error(t, err)
	_, err = rr.ListPermissionIDsByUserID(sysCtx, 1)
	require.Error(t, err)
	_, err = rr.ListRolesByRoleCodes(t5Ctx, []string{"r"})
	require.Error(t, err)
	_, err = rr.ListRolesByRoleIds(sysCtx, []int64{1})
	require.Error(t, err)
	_, err = rr.ListRoleIDsByRoleCodes(t5Ctx, []string{"r"})
	require.Error(t, err)

	// UserRepo relation helpers
	mr := NewMembershipRepo(bctx, ec, NewMembershipRoleRepo(bctx, ec), NewMembershipPositionRepo(bctx, ec), NewMembershipOrgUnitRepo(bctx, ec))
	ur := NewUserRepo(bctx, ec, NewUserRoleRepo(bctx, ec), NewUserOrgUnitRepo(bctx, ec), NewUserPositionRepo(bctx, ec), mr)
	_, err = ur.ListRoleIDsByUserID(sysCtx, 1)
	require.Error(t, err)
	_, err = ur.ListPositionIDsByUserID(sysCtx, 1)
	require.Error(t, err)
	_, err = ur.ListOrgUnitIDsByUserID(sysCtx, 1)
	require.Error(t, err)
	_, _, _, err = ur.ListUserRelationIDs(sysCtx, 1)
	require.Error(t, err)
	_, err = ur.ListUserIDsByOrgUnitIDs(sysCtx, []int64{1}, true)
	require.Error(t, err)
	_, err = ur.ListUserIDsByPositionIDs(sysCtx, []int64{1}, true)
	require.Error(t, err)
	_, err = ur.ListUserIDsByRoleIDs(sysCtx, []int64{1}, true)
	require.Error(t, err)

	// PostRepo / PageRepo extra helpers
	pr := NewPostRepo(bctx, ec, NewPostTranslationRepo(bctx, ec), NewPostCategoryRepo(bctx, ec), NewPostTagRepo(bctx, ec))
	_, err = pr.GetReindexDocuments(sysCtx, 1)
	require.Error(t, err)
}
