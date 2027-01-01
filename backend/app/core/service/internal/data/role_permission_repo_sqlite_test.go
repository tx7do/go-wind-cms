package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	entCrud "github.com/tx7do/go-crud/entgo"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/rolepermission"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

// newRolePermissionRepoSqlite 在给定 enttest client 上白盒构造
// RolePermissionRepo，逐字段复刻 NewRolePermissionRepo 的 mapper/converter
// 初始化，再调用 init()。
func newRolePermissionRepoSqlite(t *testing.T, entClient *entCrud.EntClient[*ent.Client]) *RolePermissionRepo {
	t.Helper()
	repo := &RolePermissionRepo{
		log:       testNopLogHelper(),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[permissionV1.RolePermission, ent.RolePermission](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.RolePermission_Status, rolepermission.Status](
			permissionV1.RolePermission_Status_name,
			permissionV1.RolePermission_Status_value,
		),
		effectConverter: mapper.NewEnumTypeConverter[permissionV1.RolePermission_EffectiveStatus, rolepermission.Effect](
			permissionV1.RolePermission_EffectiveStatus_name,
			permissionV1.RolePermission_EffectiveStatus_value,
		),
	}
	repo.init()
	return repo
}

// TestRolePermissionRepoSqlite_EnumReadViewBackfill 验证角色权限关联的
// status/effect 枚举字段在 ListPermissionsByRoleID 读视图中的如实回显：
//   - BatchCreate 显式指定的枚举值（行 A/B）按写入值回显；
//   - AssignPermissions 未指定枚举的行（行 C）按列默认（ON/ALLOW）落库并回显。
//
// 历史缺陷：DTO 侧 status/effect 均为可选指针字段，mapper 的枚举转换对
// （值↔值）无法赋入指针字段而直接丢弃，读视图恒呈零值——行内实际存储的
// 生效方式对读方完全不可见；仓内现经 backfillEnumsFrom 统一回填。
func TestRolePermissionRepoSqlite_EnumReadViewBackfill(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newRolePermissionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const roleID int64 = 7001

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	// 无论断言成败都释放事务连接：Commit 成功后 Rollback 返回 ErrTxDone 被忽略；
	// 断言失败（Goexit）时回滚，避免残留写锁阻塞后续测试。
	defer func() { _ = tx.Rollback() }()

	// 行 A/B：经 BatchCreate 显式指定 status/effect 两个枚举的不同取值组合。
	err = repo.BatchCreate(ctx, tx, []*permissionV1.RolePermission{
		{
			RoleId:       trans.Ptr(roleID),
			PermissionId: trans.Ptr(int64(8001)),
			Status:       permissionV1.RolePermission_ON.Enum(),
			Effect:       permissionV1.RolePermission_ALLOW.Enum(),
		},
		{
			RoleId:       trans.Ptr(roleID),
			PermissionId: trans.Ptr(int64(8002)),
			Status:       permissionV1.RolePermission_OFF.Enum(),
			Effect:       permissionV1.RolePermission_DENY.Enum(),
		},
	})
	require.NoError(t, err, "BatchCreate 写入两行显式枚举应成功")

	// 行 C：经 AssignPermissions 只落关联三元组，status/effect 走列默认
	//（ON/ALLOW，由 ent 的列默认机制在插入时应用）。
	err = repo.AssignPermissions(ctx, tx, 0, 1, roleID, []int64{8003})
	require.NoError(t, err, "AssignPermissions 写入默认枚举行应成功")

	require.NoError(t, tx.Commit())

	// 读路径：ListPermissionsByRoleID 返回该角色全部关联行的 DTO 视图。
	rows, err := repo.ListPermissionsByRoleID(ctx, roleID)
	require.NoError(t, err)
	require.Len(t, rows, 3, "该角色应关联 3 行权限")

	// 期望读视图按 permission_id 区分：A/B 为写入值，C 为列默认。
	expect := map[int64]struct {
		status permissionV1.RolePermission_Status
		effect permissionV1.RolePermission_EffectiveStatus
	}{
		8001: {permissionV1.RolePermission_ON, permissionV1.RolePermission_ALLOW},
		8002: {permissionV1.RolePermission_OFF, permissionV1.RolePermission_DENY},
		8003: {permissionV1.RolePermission_ON, permissionV1.RolePermission_ALLOW},
	}
	viewByPermID := map[int64]*permissionV1.RolePermission{}
	for _, row := range rows {
		viewByPermID[row.GetPermissionId()] = row
	}
	require.Len(t, viewByPermID, 3, "读视图应覆盖全部 3 行")
	for permID, exp := range expect {
		row := viewByPermID[permID]
		require.NotNil(t, row, "读视图应包含权限 %d 的关联行", permID)
		require.Equal(t, exp.status, row.GetStatus(), "权限 %d 关联行的读视图应回显 status", permID)
		require.Equal(t, exp.effect, row.GetEffect(), "权限 %d 关联行的读视图应回显 effect", permID)
	}
}


// seedRoleBinding 直建一条角色授权绑定（绕过 service 层），返回绑定行 id。
func seedRoleBinding(t *testing.T, client *ent.Client, ctx context.Context,
	roleID, tenantID, permissionID int64) int {
	t.Helper()
	row, err := client.RolePermission.Create().
		SetRoleID(roleID).
		SetTenantID(tenantID).
		SetPermissionID(permissionID).
		Save(ctx)
	require.NoError(t, err, "直建角色授权绑定应成功")
	return int(row.ID)
}

func countRolePermissionBindingsByPerm(t *testing.T, client *ent.Client, ctx context.Context, permissionID int64) int {
	t.Helper()
	cnt, err := client.RolePermission.Query().
		Where(rolepermission.PermissionIDEQ(permissionID)).
		Count(ctx)
	require.NoError(t, err)
	return cnt
}



func TestRolePermissionRepoSqlite_UpsertReplaceListRemove(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := newRolePermissionRepoSqlite(t, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const (
		tenantID   int64 = 1
		operatorID int64 = 99
		roleA      int64 = 5001
		roleB      int64 = 5002
	)

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	// Empty BatchCreate / AssignPermissions are no-ops
	require.NoError(t, repo.BatchCreate(ctx, tx, nil))
	require.NoError(t, repo.AssignPermissions(ctx, tx, tenantID, operatorID, roleA, nil))

	// Upsert without operatorID fails
	err = repo.Upsert(ctx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(tenantID),
		RoleId:       trans.Ptr(roleA),
		PermissionId: trans.Ptr(int64(101)),
	})
	require.Error(t, err)

	// Upsert insert then conflict update
	err = repo.Upsert(ctx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(tenantID),
		RoleId:       trans.Ptr(roleA),
		PermissionId: trans.Ptr(int64(101)),
		Status:       permissionV1.RolePermission_ON.Enum(),
		Effect:       permissionV1.RolePermission_ALLOW.Enum(),
		Priority:     trans.Ptr(int32(1)),
		CreatedBy:    trans.Ptr(operatorID),
	})
	require.NoError(t, err)

	err = repo.Upsert(ctx, tx, &permissionV1.RolePermission{
		TenantId:     trans.Ptr(tenantID),
		RoleId:       trans.Ptr(roleA),
		PermissionId: trans.Ptr(int64(101)),
		Status:       permissionV1.RolePermission_OFF.Enum(),
		Effect:       permissionV1.RolePermission_DENY.Enum(),
		Priority:     trans.Ptr(int32(5)),
		UpdatedBy:    trans.Ptr(operatorID + 1),
	})
	require.NoError(t, err)

	// ReplacePermissions on roleA: swaps [101] -> [201, 202]
	require.NoError(t, repo.ReplacePermissions(ctx, tx, tenantID, operatorID, roleA, []int64{201, 202}))
	// AssignPermissions on roleB
	require.NoError(t, repo.AssignPermissions(ctx, tx, tenantID, operatorID, roleB, []int64{301}))
	require.NoError(t, tx.Commit())

	idsA, err := repo.ListPermissionIDs(ctx, roleA)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{201, 202}, idsA)

	idsAB, err := repo.ListPermissionIDsByRoleIDs(ctx, []int64{roleA, roleB})
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{201, 202, 301}, idsAB)

	// RemovePermissions removes only 201 from roleA
	require.NoError(t, repo.RemovePermissions(ctx, tenantID, roleA, []int64{201}))
	idsA, err = repo.ListPermissionIDs(ctx, roleA)
	require.NoError(t, err)
	require.Equal(t, []int64{202}, idsA)

	// ReplacePermissions with empty slice clears roleA
	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx2.Rollback() }()
	require.NoError(t, repo.ReplacePermissions(ctx, tx2, tenantID, operatorID, roleA, nil))
	require.NoError(t, tx2.Commit())

	idsA, err = repo.ListPermissionIDs(ctx, roleA)
	require.NoError(t, err)
	require.Empty(t, idsA)
}
