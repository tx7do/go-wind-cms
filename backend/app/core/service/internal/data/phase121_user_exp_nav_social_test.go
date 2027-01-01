package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserExpNavSocialDeep_Phase121(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. userRepo relation intersection queries (both 1:1 and 1:N)
	urRepo := NewUserRoleRepo(bctx, entClient)
	uoRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	mrRepo := NewMembershipRoleRepo(bctx, entClient)
	mpRepo := NewMembershipPositionRepo(bctx, entClient)
	moRepo := NewMembershipOrgUnitRepo(bctx, entClient)
	memRepo := NewMembershipRepo(bctx, entClient, mrRepo, mpRepo, moRepo)
	uRepo := NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo).(*userRepo)

	u1, err := uRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("u121"),
			RoleIds:     []int64{10},
			OrgUnitIds:  []int64{20},
			PositionIds: []int64{30},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, u1)

	ids, err := uRepo.queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx, []int64{10}, []int64{20}, []int64{30})
	require.NoError(t, err)
	require.Contains(t, ids, u1.GetId())

	ids, err = uRepo.queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	ids, err = uRepo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, []int64{10}, []int64{20}, []int64{30})
	require.NoError(t, err)
	require.NotNil(t, ids)

	ids, err = uRepo.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	// List with relation filter conditions
	listResp, err := uRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "role_id", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "10"}},
					{Field: "org_unit_id", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "20"}},
					{Field: "position_id", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "30"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())

	// 2. ExperimentRepo full CRUD + SetStatus + Delete
	expRepo := NewExperimentRepo(bctx, entClient)
	_, _, err = expRepo.List(ctx, nil)
	require.NoError(t, err)
	require.Error(t, expRepo.Delete(ctx, 99999))
	require.NotEmpty(t, statusToEntOrDefault(contentV1.Experiment_EXPERIMENT_STATUS_UNSPECIFIED))

	exp, err := expRepo.Create(ctx, &contentV1.Experiment{
		Name:   trans.Ptr("Exp 121"),
		PageId: trans.Ptr(int64(1)),
		Variants: []*contentV1.ExperimentVariant{
			{Name: trans.Ptr("A"), Weight: trans.Ptr(int32(50))},
			{Name: trans.Ptr("B"), Weight: trans.Ptr(int32(50))},
		},
	})
	require.NoError(t, err)
	_, err = expRepo.Update(ctx, exp.GetId(), &contentV1.Experiment{
		Name: trans.Ptr("Exp 121 U"),
		Variants: []*contentV1.ExperimentVariant{
			{Name: trans.Ptr("A"), Weight: trans.Ptr(int32(100))},
		},
	}, true)
	require.NoError(t, err)
	_, err = expRepo.SetStatus(ctx, exp.GetId(), contentV1.Experiment_EXPERIMENT_STATUS_RUNNING)
	require.NoError(t, err)
	require.NoError(t, expRepo.Delete(ctx, exp.GetId()))

	// 3. NavigationItemRepo
	niRepo := NewNavigationItemRepo(bctx, entClient)
	_, err = niRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = niRepo.Create(ctx, nil)
	require.Error(t, err)
	_, err = niRepo.Update(ctx, nil)
	require.Error(t, err)
	ni, err := niRepo.Create(ctx, &siteV1.NavigationItem{
		NavigationId: trans.Ptr(int64(1)),
		Title:        trans.Ptr("Home 121"),
		Url:          trans.Ptr("/"),
	})
	require.NoError(t, err)
	_, err = niRepo.Get(ctx, &siteV1.GetNavigationItemRequest{QueryBy: &siteV1.GetNavigationItemRequest_Id{Id: ni.GetId()}})
	require.NoError(t, err)
	_, err = niRepo.Update(ctx, &siteV1.UpdateNavigationItemRequest{
		Id:         ni.GetId(),
		Data:       &siteV1.NavigationItem{Title: trans.Ptr("Home 121 U")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, niRepo.CleanItems(ctx, tx, 1))
	require.NoError(t, tx.Commit())

	// 4. SocialDistributionRepo
	sdRepo := NewSocialDistributionRepo(bctx, entClient)
	_, err = sdRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = sdRepo.GetByID(ctx, 99999)
	require.Error(t, err)
	_, err = sdRepo.Update(ctx, nil)
	require.Error(t, err)
	sd, err := sdRepo.Create(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			AccountId:    trans.Ptr(int64(1)),
			Platform:     socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			OverrideText: trans.Ptr("hello 121"),
		},
	})
	require.NoError(t, err)
	_, err = sdRepo.Get(ctx, &socialV1.GetSocialDistributionRequest{Id: sd.GetId()})
	require.NoError(t, err)
	_, err = sdRepo.GetByID(ctx, sd.GetId())
	require.NoError(t, err)
	_, err = sdRepo.Update(ctx, &socialV1.UpdateSocialDistributionRequest{
		Id:         sd.GetId(),
		Data:       &socialV1.SocialDistribution{OverrideText: trans.Ptr("hello 121 u")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"override_text"}},
	})
	require.NoError(t, err)
}
