package service

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/oss"
)

type fakeFileCli140 struct {
	storageV1.FileServiceClient
	err error
}

func (f fakeFileCli140) Create(_ context.Context, req *storageV1.CreateFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	if f.err != nil {
		return nil, f.err
	}
	return req.GetData(), nil
}

type fakePermCli140 struct {
	permissionV1.PermissionServiceClient
	perm *permissionV1.Permission
	err  error
}

func (f fakePermCli140) Get(context.Context, *permissionV1.GetPermissionRequest, ...grpc.CallOption) (*permissionV1.Permission, error) {
	return f.perm, f.err
}

type fakeRolePermCli140 struct {
	permissionV1.RoleServiceClient
	ids []int64
	err error
}

func (f fakeRolePermCli140) ListPermissionIds(context.Context, *permissionV1.ListPermissionIdsRequest, ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: f.ids}, nil
}

func TestAdminFinalPush_Phase140(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// FileTransferService.recordFile (happy path with ext, without ext, error path)
	ft := &FileTransferService{
		log:               bctx.NewLoggerHelper("ft/test"),
		fileServiceClient: fakeFileCli140{},
	}
	f, err := ft.recordFile(ctx, 1, 2, "doc.pdf", minio.UploadInfo{Bucket: "docs", Key: "2027/abc.pdf", Size: 123}, "https://cdn/abc.pdf")
	require.NoError(t, err)
	require.Equal(t, "abc.pdf", f.GetSaveFileName())

	ftErr := &FileTransferService{
		log:               bctx.NewLoggerHelper("ft/test"),
		fileServiceClient: fakeFileCli140{err: errors.New("db down")},
	}
	_, err = ftErr.recordFile(ctx, 1, 2, "doc.pdf", minio.UploadInfo{Bucket: "docs", Key: "abc", Size: 10}, "")
	require.Error(t, err)

	// PermissionService.Get (tenant allowed, tenant denied, role RPC error, perm RPC error)
	tenantCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5)), Roles: []string{"editor"}})
	pSvc := &PermissionService{
		log:                     bctx.NewLoggerHelper("perm/test"),
		permissionServiceClient: fakePermCli140{perm: &permissionV1.Permission{Id: trans.Ptr(int64(42))}},
		roleServiceClient:       fakeRolePermCli140{ids: []int64{42}},
	}
	req := &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 42}}
	got, err := pSvc.Get(tenantCtx, req)
	require.NoError(t, err)
	require.Equal(t, int64(42), got.GetId())

	pSvc.roleServiceClient = fakeRolePermCli140{ids: []int64{99}}
	_, err = pSvc.Get(tenantCtx, req)
	require.Error(t, err)

	pSvc.roleServiceClient = fakeRolePermCli140{err: errors.New("role rpc down")}
	_, err = pSvc.Get(tenantCtx, req)
	require.Error(t, err)

	pSvc.permissionServiceClient = fakePermCli140{err: errors.New("perm rpc down")}
	_, err = pSvc.Get(tenantCtx, req)
	require.Error(t, err)
}

type fakeRouteWalker141 struct {
	routes []khttp.RouteInfo
	err    error
}

func (f fakeRouteWalker141) WalkRoute(fn khttp.WalkRouteFunc) error {
	if f.err != nil {
		return f.err
	}
	for _, r := range f.routes {
		if err := fn(r); err != nil {
			return err
		}
	}
	return nil
}

type fakeApiSyncCli141 struct {
	permissionV1.ApiServiceClient
	err error
}

func (f fakeApiSyncCli141) SyncApis(context.Context, *permissionV1.SyncApisRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}

func TestAdminApiWalkAndUploadGuards_Phase141(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// ApiService.syncWithWalkRoute: nil walker, walk error, sync error, happy path with sort
	aSvc := &ApiService{log: bctx.NewLoggerHelper("api/test")}
	require.Error(t, aSvc.syncWithWalkRoute(ctx))

	aSvc.routeWalker = fakeRouteWalker141{err: errors.New("walk fail")}
	require.Error(t, aSvc.syncWithWalkRoute(ctx))

	aSvc.routeWalker = fakeRouteWalker141{routes: []khttp.RouteInfo{
		{Path: "/b", Method: "POST"},
		{Path: "/a", Method: "POST"},
		{Path: "/a", Method: "GET"},
	}}
	aSvc.apiServiceClient = fakeApiSyncCli141{err: errors.New("sync fail")}
	require.Error(t, aSvc.syncWithWalkRoute(ctx))

	aSvc.apiServiceClient = fakeApiSyncCli141{}
	require.NoError(t, aSvc.syncWithWalkRoute(ctx))

	// FileTransferService.directUploadFile guards
	ft := &FileTransferService{log: bctx.NewLoggerHelper("ft/test")}
	_, err := ft.directUploadFile(ctx, nil)
	require.Error(t, err)
	_, err = ft.directUploadFile(ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)
	rCtx := oss.WithUploadReader(ctx, bytes.NewReader([]byte("abc")), 3)
	_, err = ft.directUploadFile(rCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)
	_, err = ft.directUploadFile(rCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}, Mime: trans.Ptr("text/plain")})
	require.Error(t, err)
	_, err = ft.directUploadFile(rCtx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
	})
	require.Error(t, err)

	// FileTransferService.downloadFileFromURL (invalid URL + SSRF guard)
	_, err = ft.downloadFileFromURL(ctx, "://bad-url")
	require.Error(t, err)
	_, err = ft.downloadFileFromURL(ctx, "http://127.0.0.1:1/secret")
	require.Error(t, err)

	// ApiService.GetWalkRouteData (nil walker, error walker, valid walker)
	_, err = (&ApiService{log: bctx.NewLoggerHelper("api/test")}).GetWalkRouteData(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = (&ApiService{log: bctx.NewLoggerHelper("api/test"), routeWalker: fakeRouteWalker141{err: errors.New("walk err")}}).GetWalkRouteData(ctx, &emptypb.Empty{})
	require.Error(t, err)
	wResp, err := (&ApiService{log: bctx.NewLoggerHelper("api/test"), routeWalker: fakeRouteWalker141{routes: []khttp.RouteInfo{{Path: "/ok", Method: http.MethodGet}}}}).GetWalkRouteData(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotEmpty(t, wResp)

	// Ensure httptest import stays used cleanly for local status verification
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	_, err = ft.downloadFileFromURL(ctx, srv.URL)
	require.Error(t, err)

	// Non-admin guards on PermissionService.Create/Update/Delete & ApiService.Create/Update/Delete
	pSvc := &PermissionService{log: bctx.NewLoggerHelper("perm/test")}
	nonAdminCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 2, TenantId: trans.Ptr(int64(5))})
	_, err = pSvc.Create(nonAdminCtx, &permissionV1.CreatePermissionRequest{})
	require.Error(t, err)
	_, err = pSvc.Update(nonAdminCtx, &permissionV1.UpdatePermissionRequest{})
	require.Error(t, err)
	_, err = pSvc.Delete(nonAdminCtx, &permissionV1.DeletePermissionRequest{})
	require.Error(t, err)

	// Nil req guards on ApiService
	apiNil := &ApiService{log: bctx.NewLoggerHelper("api/test")}
	_, err = apiNil.Create(nonAdminCtx, nil)
	require.Error(t, err)
	_, err = apiNil.Update(nonAdminCtx, nil)
	require.Error(t, err)
	_, err = apiNil.Delete(nonAdminCtx, nil)
	require.Error(t, err)
	_, err = apiNil.SyncApis(nonAdminCtx, &emptypb.Empty{})
	require.Error(t, err)
	adminCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})
	apiSyncErr := &ApiService{log: bctx.NewLoggerHelper("api/test"), apiServiceClient: fakeApiSyncCli141{err: errors.New("sync err")}}
	_, err = apiSyncErr.SyncApis(adminCtx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = (&ApiService{log: bctx.NewLoggerHelper("api/test"), routeWalker: fakeRouteWalker141{routes: []khttp.RouteInfo{{Path: "/p", Method: http.MethodGet}}}, apiServiceClient: fakeApiSyncCli141{}}).SyncApis(adminCtx, &emptypb.Empty{})
	require.NoError(t, err)
}
