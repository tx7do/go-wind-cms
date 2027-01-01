package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent/fielddefinition"
	"go-wind-cms/app/core/service/internal/data/ent/schema"
	"go-wind-cms/app/core/service/internal/data/ent/usercredential"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestContentModelValidateValuesDeep_Phase163(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewContentModelRepo(bctx, entClient)

	// contentModelID == 0
	require.NoError(t, repo.ValidateValues(ctx, 0, nil, 1))
	require.Error(t, repo.ValidateValues(ctx, 0, map[string]string{"x": "1"}, 1))

	// Create model
	cm, err := entClient.Client().ContentModel.Create().
		SetName("m163").
		SetCode("m163").
		SetTenantID(1).
		Save(ctx)
	require.NoError(t, err)

	// Create media in tenant 1 and tenant 2
	m1, err := entClient.Client().MediaAsset.Create().
		SetTenantID(1).
		SetTitle("img1").
		SetURL("https://example.com/1.png").
		Save(ctx)
	require.NoError(t, err)
	m2, err := entClient.Client().MediaAsset.Create().
		SetTenantID(2).
		SetTitle("img2").
		SetURL("https://example.com/2.png").
		Save(ctx)
	require.NoError(t, err)

	// Create fields for all validation branches
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cm.ID).
		SetName("req_text").
		SetType(fielddefinition.TypeFIELD_TYPE_TEXT).
		SetIsRequired(true).
		SetValidationRegex("^[a-z]+$").
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cm.ID).
		SetName("bad_regex").
		SetType(fielddefinition.TypeFIELD_TYPE_TEXT).
		SetValidationRegex("[invalid").
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cm.ID).
		SetName("num").
		SetType(fielddefinition.TypeFIELD_TYPE_NUMBER).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cm.ID).
		SetName("img").
		SetType(fielddefinition.TypeFIELD_TYPE_IMAGE).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cm.ID).
		SetName("rel_no_cfg").
		SetType(fielddefinition.TypeFIELD_TYPE_RELATION).
		Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cm.ID).
		SetName("rel_post").
		SetType(fielddefinition.TypeFIELD_TYPE_RELATION).
		SetRelationConfig(&schema.RelationConfig{TargetEntityType: "post", AllowCrossTenant: false}).
		Save(ctx)
	require.NoError(t, err)

	// Extra undefined key
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"unknown": "v"}, 1))
	// Required missing
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{}, 1))
	// TEXT regex mismatch
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "123"}, 1))
	// TEXT invalid regex
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "bad_regex": "x"}, 1))
	// NUMBER invalid & valid
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "num": "nan-x"}, 1))
	require.NoError(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "num": "12.5"}, 1))
	// IMAGE invalid ref, missing media, cross-tenant media, valid media
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "img": "not-a-ref"}, 1))
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "img": mediaRefPrefix + "999999"}, 1))
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "img": mediaRefPrefix + itoa64(m2.ID)}, 1))
	require.NoError(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "img": mediaRefPrefix + itoa64(m1.ID)}, 1))
	// RELATION branches
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_no_cfg": "post:1"}, 1))
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_post": "badref"}, 1))
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_post": "invalid_entity:1"}, 1))
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_post": "page:1"}, 1))
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_post": "post:999999"}, 1))

	// Valid post in tenant 1 vs tenant 2
	p1, err := entClient.Client().Post.Create().SetTenantID(1).SetAuthorID(1).Save(ctx)
	require.NoError(t, err)
	p2, err := entClient.Client().Post.Create().SetTenantID(2).SetAuthorID(1).Save(ctx)
	require.NoError(t, err)
	require.Error(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_post": "post:" + itoa64(p2.ID)}, 1))
	require.NoError(t, repo.ValidateValues(ctx, cm.ID, map[string]string{"req_text": "abc", "rel_post": "post:" + itoa64(p1.ID)}, 1))
}

func TestUserCredentialAcrossTenantsAndVerify_Phase163(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := enttest.NewSystemContext(context.Background())

	pwCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	repo := NewUserCredentialRepo(bctx, entClient, pwCrypto, nil)

	// verifyCredential branches
	require.False(t, repo.verifyCredential(nil, "pw", "hash"))
	pt := usercredential.CredentialTypePasswordHash
	require.False(t, repo.verifyCredential(&pt, "", "hash"))
	require.False(t, repo.verifyCredential(&pt, "pw", "not-a-bcrypt-hash"))
	st := usercredential.CredentialTypeAccessToken
	require.True(t, repo.verifyCredential(&st, "tok", "tok"))
	require.False(t, repo.verifyCredential(&st, "tok", "other"))

	// FindUserCredentialAcrossTenants: decrypt errors
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "ghost", "!!!not-base64!!!", true)
	require.Error(t, err)
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "ghost", "YWJj", true)
	require.Error(t, err)

	// 0 matched
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "ghost163", "pw", false)
	require.Error(t, err)

	// Seed 1 enabled credential in tenant 10
	hashed, err := repo.passwordCrypto.Encrypt("Secret123!")
	require.NoError(t, err)
	_, err = entClient.Client().UserCredential.Create().
		SetTenantID(10).
		SetUserID(101).
		SetIdentityType(usercredential.IdentityTypeUsername).
		SetIdentifier("shared163").
		SetCredentialType(usercredential.CredentialTypePasswordHash).
		SetCredential(hashed).
		SetStatus(usercredential.StatusEnabled).
		Save(ctx)
	require.NoError(t, err)

	// Wrong password
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "shared163", "wrong", false)
	require.Error(t, err)

	// Success
	uid, tid, err := repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "shared163", "Secret123!", false)
	require.NoError(t, err)
	require.Equal(t, int64(101), uid)
	require.Equal(t, int64(10), tid)

	// Ambiguous (second enabled credential in tenant 20)
	_, err = entClient.Client().UserCredential.Create().
		SetTenantID(20).
		SetUserID(202).
		SetIdentityType(usercredential.IdentityTypeUsername).
		SetIdentifier("shared163").
		SetCredentialType(usercredential.CredentialTypePasswordHash).
		SetCredential(hashed).
		SetStatus(usercredential.StatusEnabled).
		Save(ctx)
	require.NoError(t, err)
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "shared163", "Secret123!", false)
	require.Error(t, err)
}

func TestUserRepoErrorPaths_Phase163(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase163")
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, errClient)
	uoRepo := NewUserOrgUnitRepo(bctx, errClient)
	upRepo := NewUserPositionRepo(bctx, errClient)
	memRepo := NewMembershipRepo(bctx, errClient, nil, nil, nil)
	repo := NewUserRepo(bctx, errClient, urRepo, uoRepo, upRepo, memRepo)

	require.Error(t, repo.AssignUserRoles(ctx, 1, []*permissionV1.UserRole{{UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(1))}}))
	require.Error(t, repo.AssignUserOrgUnit(ctx, &identityV1.UserOrgUnit{UserId: trans.Ptr(int64(1)), OrgUnitId: trans.Ptr(int64(1))}))
	require.Error(t, repo.AssignUserOrgUnits(ctx, 1, []*identityV1.UserOrgUnit{{UserId: trans.Ptr(int64(1)), OrgUnitId: trans.Ptr(int64(1))}}))
	require.Error(t, repo.AssignUserPositions(ctx, 1, []*identityV1.UserPosition{{UserId: trans.Ptr(int64(1)), PositionId: trans.Ptr(int64(1))}}))
	_, err := repo.ListRoleIDsByUserID(ctx, 1)
	require.Error(t, err)
	_, err = repo.ListPositionIDsByUserID(ctx, 1)
	require.Error(t, err)
	_, err = repo.ListOrgUnitIDsByUserID(ctx, 1)
	require.Error(t, err)
	_, _, _, err = repo.ListUserRelationIDs(ctx, 1)
	require.Error(t, err)
	_, err = repo.ListUserIDsByOrgUnitIDs(ctx, []int64{1}, false)
	require.Error(t, err)
	_, err = repo.ListUserIDsByPositionIDs(ctx, []int64{1}, false)
	require.Error(t, err)
	_, err = repo.ListUserIDsByRoleIDs(ctx, []int64{1}, false)
	require.Error(t, err)
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	_, err = repo.BeginTx(canceledCtx)
	require.Error(t, err)
	tx, err := errClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = repo.CreateWithTx(ctx, tx, &identityV1.User{Username: trans.Ptr("u")})
	require.Error(t, err)
}

func itoa64(v int64) string {
	const digits = "0123456789"
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = digits[v%10]
		v /= 10
	}
	return string(buf[i:])
}
