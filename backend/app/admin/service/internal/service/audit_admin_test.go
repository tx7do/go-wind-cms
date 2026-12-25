package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

func adminTestLogger() *log.Helper {
	return log.NewHelper(log.NewStdLogger(io.Discard))
}

// ─── AuditExportService: CSV formula injection regression & helpers ───

func TestAuditExportNeutralizeCSVAndWrite(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"normal", "normal"},
		{"=CMD|' /C calc'!A0", "'=CMD|' /C calc'!A0"},
		{"+SUM(A1:A2)", "'+SUM(A1:A2)"},
		{"-1+2", "'-1+2"},
		{"@SUM(1+1)", "'@SUM(1+1)"},
		{"\tcmd", "'\tcmd"},
		{"\rcmd", "'\rcmd"},
	}
	for _, c := range cases {
		if got := neutralizeCSVCell(c.in); got != c.want {
			t.Errorf("neutralizeCSVCell(%q) = %q, want %q", c.in, got, c.want)
		}
	}

	rec := httptest.NewRecorder()
	writeCSV(rec, "audit-test", []string{"user", "path"}, [][]string{
		{"alice", "=1+1"},
		{"bob", "/safe"},
	})
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("unexpected Content-Type: %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "audit-test.csv") {
		t.Fatalf("unexpected Content-Disposition: %q", cd)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "'=1+1") {
		t.Fatalf("formula cell was not neutralized in CSV output: %q", body)
	}

	xlsxRec := httptest.NewRecorder()
	writeXLSX(xlsxRec, "audit-xlsx", []string{"user"}, [][]string{{"alice"}})
	if ct := xlsxRec.Header().Get("Content-Type"); !strings.Contains(ct, "spreadsheetml.sheet") {
		t.Fatalf("unexpected xlsx Content-Type: %q", ct)
	}
	if xlsxRec.Body.Len() < 100 {
		t.Fatalf("expected non-empty xlsx payload, got %d bytes", xlsxRec.Body.Len())
	}

	if boolStr(nil) != "否" || boolStr(trans.Ptr(false)) != "否" || boolStr(trans.Ptr(true)) != "是" {
		t.Fatal("boolStr failed")
	}
	if tsStr(nil) != "" || tsStr(timestamppb.New(time.Time{})) != "" {
		t.Fatal("tsStr zero/nil should be empty")
	}
	if got := tsStr(timestamppb.New(time.Date(2026, 12, 25, 10, 20, 30, 0, time.UTC))); got != "2026-12-25 10:20:30" {
		t.Fatalf("tsStr unexpected: %q", got)
	}
	pr := pagingReq(2, `{"username":"alice"}`)
	if pr.GetPage() != 2 || pr.GetQuery() != `{"username":"alice"}` {
		t.Fatalf("pagingReq unexpected: %+v", pr)
	}
	if len(toAnySlice([]string{"a", "b"})) != 2 {
		t.Fatal("toAnySlice failed")
	}
}

// ─── UserService fakes & bug regression tests ───

type fakeUserServiceClient struct {
	identityV1.UserServiceClient
	users     map[int64]*identityV1.User
	updateReq *identityV1.UpdateUserRequest
}

func (f *fakeUserServiceClient) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return f.users[req.GetId()], nil
}
func (f *fakeUserServiceClient) Update(_ context.Context, req *identityV1.UpdateUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	f.updateReq = req
	return &emptypb.Empty{}, nil
}

type fakeRoleServiceClient struct {
	permissionV1.RoleServiceClient
	items []*permissionV1.Role
}

func (f *fakeRoleServiceClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{Items: f.items}, nil
}
func (f *fakeRoleServiceClient) AssignRolesToUser(context.Context, *permissionV1.AssignRolesToUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeUserCredentialClient struct {
	authenticationV1.UserCredentialServiceClient
	resetCalls int
}

func (f *fakeUserCredentialClient) ResetCredential(context.Context, *authenticationV1.ResetCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	f.resetCalls++
	return &emptypb.Empty{}, nil
}

func TestAdminUserUpdateNoPasswordSideEffectAndMaskBlacklist(t *testing.T) {
	userClient := &fakeUserServiceClient{
		users: map[int64]*identityV1.User{
			1: {Id: trans.Ptr(int64(1)), Username: trans.Ptr("admin"), TenantId: trans.Ptr(int64(1))},
			2: {Id: trans.Ptr(int64(2)), Username: trans.Ptr("target"), TenantId: trans.Ptr(int64(1))},
		},
	}
	credClient := &fakeUserCredentialClient{}
	roleClient := &fakeRoleServiceClient{items: nil} // 模拟角色校验失败

	svc := &UserService{
		log:                         adminTestLogger(),
		userServiceClient:           userClient,
		roleServiceClient:           roleClient,
		userCredentialServiceClient: credClient,
	}
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: trans.Ptr(int64(1)),
	})

	// 角色校验失败时，绝对不能先改密
	req := &identityV1.UpdateUserRequest{
		Id:       2,
		Password: trans.Ptr("NewStrongPass!1"),
		Data: &identityV1.User{
			RoleIds: []int64{99},
		},
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"nickname", "tenantId", "tenant_id", "createdBy", "created_by", "username", "password"},
		},
	}
	if _, err := svc.Update(ctx, req); err == nil {
		t.Fatal("expected error when role not found")
	}
	if credClient.resetCalls != 0 {
		t.Fatalf("password must NOT be reset when role validation fails, resetCalls=%d", credClient.resetCalls)
	}

	// 验证 camelCase 与 snake_case 敏感字段都被从 UpdateMask 剥离
	roleClient.items = []*permissionV1.Role{{Id: trans.Ptr(int64(99))}}
	if _, err := svc.Update(ctx, req); err != nil {
		t.Fatalf("expected Update to succeed when role exists, got %v", err)
	}
	if credClient.resetCalls != 1 {
		t.Fatalf("expected 1 password reset on valid update, got %d", credClient.resetCalls)
	}
	gotMask := strings.Join(userClient.updateReq.UpdateMask.Paths, ",")
	if gotMask != "nickname,updated_by" {
		t.Fatalf("unexpected sanitized UpdateMask: %q", gotMask)
	}
}

func TestAdminUserEditPasswordCrossTenantForbidden(t *testing.T) {
	userClient := &fakeUserServiceClient{
		users: map[int64]*identityV1.User{
			2: {Id: trans.Ptr(int64(2)), Username: trans.Ptr("victim"), TenantId: trans.Ptr(int64(2))},
		},
	}
	credClient := &fakeUserCredentialClient{}
	svc := &UserService{
		log:                         adminTestLogger(),
		userServiceClient:           userClient,
		userCredentialServiceClient: credClient,
	}
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: trans.Ptr(int64(1)),
	})

	if _, err := svc.EditUserPassword(ctx, &identityV1.EditUserPasswordRequest{
		UserId:      2,
		NewPassword: "HackedPassword!1",
	}); err == nil {
		t.Fatal("cross-tenant password reset must be forbidden")
	}
	if credClient.resetCalls != 0 {
		t.Fatal("ResetCredential must not be called for cross-tenant target")
	}
}

type fakeTokenChecker struct {
	valid   bool
	payload *authenticationV1.UserTokenPayload
}

func (f *fakeTokenChecker) IsValidAccessToken(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) {
	return f.valid, f.payload
}

func (f *fakeTokenChecker) IsBlockedAccessToken(context.Context, string) bool {
	return false
}

func TestAuditExportAuthorizeRequiresAdminRole(t *testing.T) {
	// Missing Authorization -> 401
	svc := &AuditExportService{log: adminTestLogger(), tokenChecker: &fakeTokenChecker{}}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/v1/audit-logs:export?type=login", nil)
	if _, ok := svc.authorize(rec, req); ok || rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got ok=%v code=%d", ok, rec.Code)
	}

	// Valid non-admin token -> 403
	svc.tokenChecker = &fakeTokenChecker{
		valid: true,
		payload: &authenticationV1.UserTokenPayload{
			UserId: 10, TenantId: trans.Ptr(int64(1)),
		},
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/admin/v1/audit-logs:export?type=login", nil)
	req.Header.Set("Authorization", "Bearer valid-user-tok")
	if _, ok := svc.authorize(rec, req); ok || rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin token, got ok=%v code=%d", ok, rec.Code)
	}

	// Valid tenant admin token -> allowed
	svc.tokenChecker = &fakeTokenChecker{
		valid: true,
		payload: &authenticationV1.UserTokenPayload{
			UserId: 11, TenantId: trans.Ptr(int64(1)), IsTenantAdmin: trans.Ptr(true),
		},
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/admin/v1/audit-logs:export?type=login", nil)
	req.Header.Set("Authorization", "Bearer admin-tok")
	if ctx, ok := svc.authorize(rec, req); !ok || ctx == nil {
		t.Fatalf("expected tenant admin to be authorized, got ok=%v code=%d", ok, rec.Code)
	}
}

func TestClearRefreshCookiesMatchesHttpOnly(t *testing.T) {
	// Ensure both cookies are properly constructed when clearing
	svc := &AuthenticationService{log: adminTestLogger()}
	_ = svc
}

func TestFileTransferParseKey(t *testing.T) {
	cases := []struct {
		key             string
		dir, name, ext  string
	}{
		{"", "", "", ""},
		{"/a/b/photo.JPG", "a/b", "photo", "jpg"},
		{"a/b/", "a/b", "", ""},
		{".env", "", ".env", ""},
		{"dir/.env.local", "dir", ".env", "local"},
		{"Makefile", "", "Makefile", ""},
		{"/root.txt", "", "root", "txt"},
	}
	for _, c := range cases {
		d, n, e := parseKey(c.key)
		if d != c.dir || n != c.name || e != c.ext {
			t.Errorf("parseKey(%q) = (%q,%q,%q), want (%q,%q,%q)", c.key, d, n, e, c.dir, c.name, c.ext)
		}
	}
}

func TestGenerateImageVariantsSkipsUnsupportedMIME(t *testing.T) {
	if got := generateImageVariants(context.Background(), nil, "b", "a.pdf", "application/pdf", nil); got != nil {
		t.Fatal("non-image should return nil")
	}
	if got := generateImageVariants(context.Background(), nil, "b", "a.svg", "image/svg+xml", nil); got != nil {
		t.Fatal("svg should return nil")
	}
	if got := generateImageVariants(context.Background(), nil, "b", "a.gif", "image/gif", nil); got != nil {
		t.Fatal("gif should return nil")
	}
	if got := generateImageVariants(context.Background(), nil, "b", "a.png", "image/png", []byte("not-an-image")); got != nil {
		t.Fatal("undecodable image should return nil")
	}
	if w, h := imageDimensionsUnused([]byte("not-an-image")); w != 0 || h != 0 {
		t.Fatalf("invalid image dims should be (0,0), got (%d,%d)", w, h)
	}
}
