package service

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
)

type fakeTenantGetCli159 struct {
	identityV1.TenantServiceClient
	tenant *identityV1.Tenant
	err    error
}

func (f fakeTenantGetCli159) Get(context.Context, *identityV1.GetTenantRequest, ...grpc.CallOption) (*identityV1.Tenant, error) {
	return f.tenant, f.err
}

type fakeAuthRegCli159 struct {
	authenticationV1.AuthenticationServiceClient
	gotTenantCode string
	gotPassword   string
}

func (f *fakeAuthRegCli159) RegisterUser(_ context.Context, req *authenticationV1.RegisterUserRequest, _ ...grpc.CallOption) (*authenticationV1.RegisterUserResponse, error) {
	f.gotTenantCode = req.GetTenantCode()
	f.gotPassword = req.GetPassword()
	return &authenticationV1.RegisterUserResponse{UserId: 159}, nil
}

func TestAppAuthRegisterDeep_Phase159(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	authCli := &fakeAuthRegCli159{}
	tenCli := fakeTenantGetCli159{tenant: &identityV1.Tenant{Id: trans.Ptr(int64(7)), Code: trans.Ptr("acme"), Status: identityV1.Tenant_ON.Enum()}}
	svc := NewAuthenticationService(bctx, authCli, tenCli, fakeTenantResolver138{tid: 7}, nil, nil)

	// No HTTP host -> cannot resolve tenant
	_, err := svc.Register(context.Background(), &authenticationV1.RegisterUserRequest{Username: "alice", Password: "password123"})
	require.Error(t, err)

	runReg := func(req *authenticationV1.RegisterUserRequest) (*authenticationV1.RegisterUserResponse, error) {
		var resp *authenticationV1.RegisterUserResponse
		var rerr error
		srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
		srv.Route("/").POST("/reg", func(c khttp.Context) error {
			resp, rerr = svc.Register(c, req)
			return c.String(http.StatusOK, "ok")
		})
		hr := httptest.NewRequest(http.MethodPost, "http://acme.example.com/reg", nil)
		srv.ServeHTTP(httptest.NewRecorder(), hr)
		return resp, rerr
	}

	// Invalid base64 password
	_, err = runReg(&authenticationV1.RegisterUserRequest{Username: "alice", Password: "!!!notbase64!!!"})
	require.Error(t, err)

	// Valid base64 but invalid AES ciphertext
	_, err = runReg(&authenticationV1.RegisterUserRequest{Username: "alice", Password: base64.StdEncoding.EncodeToString([]byte("short-not-aes"))})
	require.Error(t, err)

	// Happy path: AES-encrypted password decrypted & tenant code enforced from server
	enc, err := crypto.AesEncrypt([]byte("MySecret123!"), crypto.DefaultAESKey, nil)
	require.NoError(t, err)
	resp, err := runReg(&authenticationV1.RegisterUserRequest{
		Username:   "alice",
		Password:   base64.StdEncoding.EncodeToString(enc),
		TenantCode: "spoofed-tenant",
	})
	require.NoError(t, err)
	require.Equal(t, int64(159), resp.GetUserId())
	require.Equal(t, "acme", authCli.gotTenantCode)
	require.Equal(t, "MySecret123!", authCli.gotPassword)

	// Disabled tenant -> error
	svc.tenantClient = fakeTenantGetCli159{tenant: &identityV1.Tenant{Id: trans.Ptr(int64(7)), Code: trans.Ptr("acme"), Status: identityV1.Tenant_OFF.Enum()}}
	_, err = runReg(&authenticationV1.RegisterUserRequest{Username: "alice", Password: base64.StdEncoding.EncodeToString(enc)})
	require.Error(t, err)
}
