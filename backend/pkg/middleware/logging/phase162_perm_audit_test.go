package logging

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
)

func TestPermissionAuditHelpers_Phase162(t *testing.T) {
	// parseTargetAndAction full matrix
	cases := []struct {
		op     string
		target string
		action auditV1.PermissionAuditLog_ActionType
	}{
		{"invalid", "", auditV1.PermissionAuditLog_ACTION_TYPE_UNSPECIFIED},
		{"/nodot/Create", "", auditV1.PermissionAuditLog_ACTION_TYPE_UNSPECIFIED},
		{"/pkg.RoleService/Create", "role", auditV1.PermissionAuditLog_CREATE},
		{"/pkg.RoleService/BatchCreate", "role", auditV1.PermissionAuditLog_CREATE},
		{"/pkg.RoleService/Update", "role", auditV1.PermissionAuditLog_UPDATE},
		{"/pkg.RoleService/Delete", "role", auditV1.PermissionAuditLog_DELETE},
		{"/pkg.RoleService/BatchDelete", "role", auditV1.PermissionAuditLog_DELETE},
		{"/pkg.RoleService/Assign", "role", auditV1.PermissionAuditLog_ASSIGN},
		{"/pkg.RoleService/Unassign", "role", auditV1.PermissionAuditLog_UNASSIGN},
		{"/pkg.RoleService/CustomOp", "role", auditV1.PermissionAuditLog_OTHER},
	}
	for _, tc := range cases {
		gotT, gotA := parseTargetAndAction(tc.op)
		require.Equal(t, tc.target, gotT, tc.op)
		require.Equal(t, tc.action, gotA, tc.op)
	}

	// Name + nil Handle guards
	mw := NewPermissionAuditLogMiddleware(nil)
	require.Equal(t, "PermissionAuditLogMiddleware", mw.Name())
	mw.Handle(context.Background(), nil, nil)
	mw2 := NewPermissionAuditLogMiddleware(&options{})
	mw2.Handle(context.Background(), nil, nil)
}
