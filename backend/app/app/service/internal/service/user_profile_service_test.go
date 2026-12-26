package service

import (
	"context"
	"testing"

	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type auditProfileUserClient struct {
	identityV1.UserServiceClient
	lastUpdate *identityV1.UpdateUserRequest
}

func (f *auditProfileUserClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	f.lastUpdate = req
	return &emptypb.Empty{}, nil
}

func TestAppUserProfileUpdateStripsPrivilegedFields(t *testing.T) {
	cli := &auditProfileUserClient{}
	svc := &UserProfileService{userServiceClient: cli}
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   42,
		TenantId: trans.Ptr(int64(7)),
	})

	if _, err := svc.UpdateUser(ctx, nil); err == nil {
		t.Fatal("expected error for nil UpdateUserRequest")
	}

	// Attempt mass-assignment with nil UpdateMask and privileged fields.
	_, err := svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Id:       999,
		Password: trans.Ptr("hacked"),
		Data: &identityV1.User{
			Id:       trans.Ptr(int64(999)),
			TenantId: trans.Ptr(int64(0)),
			Username: trans.Ptr("admin"),
			RoleId:   trans.Ptr(int64(1)),
			RoleIds:  []int64{1},
			Status:   identityV1.User_NORMAL.Enum(),
			Nickname: trans.Ptr("Alice"),
		},
	})
	if err != nil {
		t.Fatalf("UpdateUser unexpected error: %v", err)
	}
	got := cli.lastUpdate
	if got.GetId() != 42 || got.Data.GetId() != 42 {
		t.Fatalf("expected forced self id=42, got req.Id=%d data.Id=%d", got.GetId(), got.Data.GetId())
	}
	if got.Password != nil || got.Data.TenantId != nil || got.Data.Username != nil ||
		got.Data.RoleId != nil || len(got.Data.RoleIds) != 0 || got.Data.Status != nil {
		t.Fatalf("privileged fields were not stripped: %+v", got)
	}
	if got.Data.GetNickname() != "Alice" {
		t.Fatalf("allowed nickname should be preserved, got %q", got.Data.GetNickname())
	}

	// Verify UpdateMask filtering strips disallowed paths.
	_, err = svc.UpdateUser(ctx, &identityV1.UpdateUserRequest{
		Data:       &identityV1.User{Nickname: trans.Ptr("Bob")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname", "role_ids", "tenant_id", "status"}},
	})
	if err != nil {
		t.Fatalf("UpdateUser with mask unexpected error: %v", err)
	}
	if len(cli.lastUpdate.UpdateMask.Paths) != 1 || cli.lastUpdate.UpdateMask.Paths[0] != "nickname" {
		t.Fatalf("expected only [nickname] in UpdateMask, got %v", cli.lastUpdate.UpdateMask.Paths)
	}
}
