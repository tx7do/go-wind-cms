package data

import (
	"fmt"
	"io"
	"testing"

	"github.com/go-kratos/kratos/v2/log"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

func TestRoleFieldPermissionValidateEntries(t *testing.T) {
	r := &RoleFieldPermissionRepo{log: log.NewHelper(log.NewStdLogger(io.Discard))}

	if err := r.validateEntries(nil); err != nil {
		t.Fatalf("nil entries should pass: %v", err)
	}
	if err := r.validateEntries([]*permissionV1.RoleFieldPermission{
		{Resource: "User", HiddenFields: []string{"email", "phone", "email"}},
	}); err != nil {
		t.Fatalf("valid entries with dupes should pass: %v", err)
	}
	if err := r.validateEntries([]*permissionV1.RoleFieldPermission{
		{Resource: "", HiddenFields: []string{"email"}},
	}); err == nil {
		t.Fatal("empty resource should fail")
	}
	if err := r.validateEntries([]*permissionV1.RoleFieldPermission{
		{Resource: "User", HiddenFields: []string{""}},
	}); err == nil {
		t.Fatal("empty field name should fail")
	}

	// Deduplicated count equal to cap should pass; exceeding cap should fail.
	atCap := make([]string, maxFieldPermissionsPerRole)
	for i := range atCap {
		atCap[i] = fmt.Sprintf("f%d", i)
	}
	if err := r.validateEntries([]*permissionV1.RoleFieldPermission{
		{Resource: "User", HiddenFields: atCap},
	}); err != nil {
		t.Fatalf("entries at exact cap should pass: %v", err)
	}
	overCap := append(append([]string(nil), atCap...), "overflow")
	if err := r.validateEntries([]*permissionV1.RoleFieldPermission{
		{Resource: "User", HiddenFields: overCap},
	}); err == nil {
		t.Fatal("entries exceeding cap should fail")
	}
}
