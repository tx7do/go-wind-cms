package logging

import (
	"bytes"
	"context"
	"io"
	nethttp "net/http"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	"github.com/go-kratos/kratos/v2/transport/http"

	adminV1 "go-wind-cms/api/gen/go/admin/service/v1"
)

// reqBodyKey 携带 post-handler 读取的请求体快照，供权限审计取目标名称。
type reqBodyKey struct{}

// sessionOnlyOperations 是会话维护类端点：虽为 POST 但不构成业务/权限变更。
// refresh-token 会被前端定时刷新器周期触发、login 已有专门的登录审计，
// 记入操作/权限审计只是持续噪音。
var sessionOnlyOperations = map[string]bool{
	adminV1.OperationAuthenticationServiceLogin:        true,
	adminV1.OperationAuthenticationServiceRefreshToken: true,
	adminV1.OperationAuthenticationServiceLogout:       true,
	adminV1.OperationMFAServiceVerifyMFAChallenge:      true,
}

// maxBodySnapshot 请求体读取上限：CRUD JSON 体远小于此。
const maxBodySnapshot = 64 << 10

// bodySnapshotFromContext 取 post-handler 读到的请求体（无则 nil）。
func bodySnapshotFromContext(ctx context.Context) []byte {
	b, _ := ctx.Value(reqBodyKey{}).([]byte)
	return b
}

// readRequestBodyOnce 在 post-handler 阶段把请求体读一次：快照放进 ctx
//（权限审计取目标名称），并把 body 重置为可重放流——api 日志中间件随后
// 还要从 htr.Request().Body 再读一次，两处消费同一份字节。
func readRequestBodyOnce(ctx context.Context, req *nethttp.Request) (context.Context, []byte) {
	if req == nil || req.Body == nil {
		return ctx, nil
	}
	buf := make([]byte, maxBodySnapshot)
	n, _ := io.ReadFull(req.Body, buf)
	snap := buf[:n]
	req.Body = io.NopCloser(bytes.NewReader(snap))
	return context.WithValue(ctx, reqBodyKey{}, snap), snap
}

// Server is an server logging middleware.
func Server(opts ...Option) middleware.Middleware {
	op := options{
		loginOperation:  adminV1.OperationAuthenticationServiceLogin,
		logoutOperation: adminV1.OperationAuthenticationServiceLogout,
	}
	for _, o := range opts {
		o(&op)
	}

	if op.ecPrivateKey == nil || op.ecPublicKey == nil {
		op.ecPrivateKey, op.ecPublicKey, _ = generateECDSAKeyPair()
	}

	loginAuditLogMiddleware := NewLoginAuditLogMiddleware(&op)
	apiAuditLogMiddleware := NewApiAuditLogMiddleware(&op)
	operationAuditLogMiddleware := NewOperationAuditLogMiddleware(&op)
	permissionAuditLogMiddleware := NewPermissionAuditLogMiddleware(&op)

	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (reply interface{}, err error) {
			startTime := time.Now()

			reply, err = handler(ctx, req)

			// 统计耗时
			latencyMs := time.Since(startTime).Milliseconds()

			if tr, ok := transport.FromServerContext(ctx); ok {
				var htr *http.Transport
				if htr, ok = tr.(*http.Transport); ok {
					// 请求体读一次、放回 ctx + 重置可重放流（api 日志与权限审计同源）
					ctx, _ = readRequestBodyOnce(ctx, htr.Request())

					loginAuditLogMiddleware.Handle(ctx, htr, err)
					apiAuditLogMiddleware.Handle(ctx, htr, err, latencyMs)
					operationAuditLogMiddleware.Handle(ctx, htr, err)
					permissionAuditLogMiddleware.Handle(ctx, htr, err)
				}
			}

			return
		}
	}
}
