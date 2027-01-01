package logging

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"errors"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"

	adminV1 "go-wind-cms/api/gen/go/admin/service/v1"
	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
)

func TestOptionsAndRedaction_WaveG(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	var op options
	WithWriteApiLogFunc(func(context.Context, *auditV1.ApiAuditLog) error { return nil })(&op)
	WithWriteLoginLogFunc(func(context.Context, *auditV1.LoginAuditLog) error { return nil })(&op)
	WithWriteOperationLogFunc(func(context.Context, *auditV1.OperationAuditLog) error { return nil })(&op)
	WithWritePermissionAuditLogFunc(func(context.Context, *auditV1.PermissionAuditLog) error { return nil })(&op)
	WithLoginOperation("custom.login")(&op)
	WithLogoutOperation("custom.logout")(&op)
	WithECPrivateKey(priv)(&op)
	WithECPublicKey(&priv.PublicKey)(&op)

	require.Equal(t, "custom.login", op.loginOperation)
	require.Equal(t, "custom.logout", op.logoutOperation)
	require.NotNil(t, op.ecPrivateKey)
	require.NotNil(t, op.ecPublicKey)

	// redactSensitiveBody
	require.Empty(t, redactSensitiveBody(nil))
	require.Equal(t, "plain-text", redactSensitiveBody([]byte("plain-text")))
	redacted := redactSensitiveBody([]byte(`{"username":"alice","password":"secret","nested":[{"access_token":"tok123"}]}`))
	require.Contains(t, redacted, `"username":"alice"`)
	require.Contains(t, redacted, `"[REDACTED]"`)
	require.NotContains(t, redacted, `"secret"`)
	require.NotContains(t, redacted, `"tok123"`)

	// operationActionByMethod
	act, ok := operationActionByMethod("POST")
	require.True(t, ok)
	require.Equal(t, auditV1.OperationAuditLog_CREATE, act)
	act, ok = operationActionByMethod("PUT")
	require.True(t, ok)
	require.Equal(t, auditV1.OperationAuditLog_UPDATE, act)
	act, ok = operationActionByMethod("PATCH")
	require.True(t, ok)
	require.Equal(t, auditV1.OperationAuditLog_UPDATE, act)
	act, ok = operationActionByMethod("DELETE")
	require.True(t, ok)
	require.Equal(t, auditV1.OperationAuditLog_DELETE, act)
	_, ok = operationActionByMethod("GET")
	require.False(t, ok)

	// extractResource
	rt, rid := extractResource("/admin/v1/users/{id}", "/admin/v1/users/42")
	require.Equal(t, "users", rt)
	require.Equal(t, "42", rid)
	rt, rid = extractResource("/admin/v1/users", "/admin/v1/users")
	require.Equal(t, "users", rt)
	require.Empty(t, rid)
	rt, rid = extractResource("", "/admin/v1/users")
	require.Empty(t, rt)
	require.Empty(t, rid)
}

func TestLoggingMiddleware_ServerAndAuditHandlers(t *testing.T) {
	var apiLogs []*auditV1.ApiAuditLog
	var loginLogs []*auditV1.LoginAuditLog
	var opLogs []*auditV1.OperationAuditLog
	var permLogs []*auditV1.PermissionAuditLog

	mw := Server(
		WithWriteApiLogFunc(func(_ context.Context, d *auditV1.ApiAuditLog) error {
			apiLogs = append(apiLogs, d)
			return nil
		}),
		WithWriteLoginLogFunc(func(_ context.Context, d *auditV1.LoginAuditLog) error {
			loginLogs = append(loginLogs, d)
			return nil
		}),
		WithWriteOperationLogFunc(func(_ context.Context, d *auditV1.OperationAuditLog) error {
			opLogs = append(opLogs, d)
			return nil
		}),
		WithWritePermissionAuditLogFunc(func(_ context.Context, d *auditV1.PermissionAuditLog) error {
			permLogs = append(permLogs, d)
			return nil
		}),
	)

	// Helper to run middleware through a real Kratos HTTP route so http.Transport & operation are authentic
	runReq := func(method, pattern, targetPath, opName, body string, handlerErr error) {
		srv := khttp.NewServer(khttp.Middleware(mw))
		rt := srv.Route("/")
		h := func(ctx khttp.Context) error {
			khttp.SetOperation(ctx, opName)
			wrapped := ctx.Middleware(func(_ context.Context, _ any) (any, error) {
				if handlerErr != nil {
					return nil, handlerErr
				}
				return map[string]any{"ok": true}, nil
			})
			_, err := wrapped(ctx, nil)
			if err != nil {
				return err
			}
			return ctx.Result(nethttp.StatusOK, map[string]any{"ok": true})
		}
		switch method {
		case nethttp.MethodPost:
			rt.POST(pattern, h)
		case nethttp.MethodPut:
			rt.PUT(pattern, h)
		case nethttp.MethodDelete:
			rt.DELETE(pattern, h)
		default:
			rt.GET(pattern, h)
		}
		req := httptest.NewRequest(method, targetPath, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Request-Id", "req-test-1")
		req.Header.Set("X-Forwarded-For", "1.2.3.4")
		req.Header.Set("User-Agent", "Mozilla/5.0 Chrome/120.0")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
	}

	// Verify Name() methods
	op := &options{}
	require.Equal(t, "ApiAuditLogMiddleware", NewApiAuditLogMiddleware(op).Name())
	require.Equal(t, "LoginAuditLogMiddleware", NewLoginAuditLogMiddleware(op).Name())
	require.Equal(t, "OperationAuditLogMiddleware", NewOperationAuditLogMiddleware(op).Name())
	require.Equal(t, "PermissionAuditLogMiddleware", NewPermissionAuditLogMiddleware(op).Name())

	// Nil-safe Handle calls
	NewApiAuditLogMiddleware(nil).Handle(context.Background(), nil, nil, 0)
	NewLoginAuditLogMiddleware(nil).Handle(context.Background(), nil, nil)
	NewOperationAuditLogMiddleware(nil).Handle(context.Background(), nil, nil)
	NewPermissionAuditLogMiddleware(nil).Handle(context.Background(), nil, nil)

	// Test direct middleware wrapper without HTTP transport
	h := mw(func(_ context.Context, _ any) (any, error) { return "ok", nil })
	res, err := h(context.Background(), "req")
	require.NoError(t, err)
	require.Equal(t, "ok", res)

	// Test readRequestBodyOnce preserves replayable body
	req := httptest.NewRequest(nethttp.MethodPost, "/admin/v1/roles", bytes.NewBufferString(`{"name":"editor"}`))
	ctx, snap := readRequestBodyOnce(context.Background(), req)
	require.Equal(t, `{"name":"editor"}`, string(snap))
	require.Equal(t, snap, bodySnapshotFromContext(ctx))

	ctxNil, snapNil := readRequestBodyOnce(context.Background(), nil)
	require.NotNil(t, ctxNil)
	require.Nil(t, snapNil)

	// Exercise Kratos HTTP handler routes through ALL 4 audit middlewares
	runReq(nethttp.MethodPost, "/admin/v1/users", "/admin/v1/users", adminV1.OperationUserServiceCreate, `{"data":{"username":"bob","password":"secret"}}`, nil)
	runReq(nethttp.MethodPut, "/admin/v1/roles/{id}", "/admin/v1/roles/9", adminV1.OperationRoleServiceUpdate, `{"data":{"name":"editor"}}`, nil)
	runReq(nethttp.MethodDelete, "/admin/v1/users/{id}", "/admin/v1/users/9", adminV1.OperationUserServiceDelete, ``, nil)
	runReq(nethttp.MethodPost, "/admin/v1/login", "/admin/v1/login", adminV1.OperationAuthenticationServiceLogin, `{"username":"bob","password":"wrong"}`, errors.New("bad password"))
	runReq(nethttp.MethodPost, "/admin/v1/logout", "/admin/v1/logout", adminV1.OperationAuthenticationServiceLogout, `{}`, nil)
	runReq(nethttp.MethodGet, "/admin/v1/users", "/admin/v1/users", adminV1.OperationUserServiceList, ``, nil)

	require.NotEmpty(t, apiLogs)
	require.NotEmpty(t, loginLogs)
	require.NotEmpty(t, opLogs)
	_ = permLogs
}
