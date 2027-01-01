package data

import (
	"context"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	"github.com/tx7do/go-utils/jwtutil"
	"github.com/tx7do/go-utils/trans"

	authnEngine "github.com/tx7do/kratos-authn/engine"
	authnJwt "github.com/tx7do/kratos-authn/engine/jwt"

	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"

	"go-wind-cms/pkg/jwt"
)

const (
	// DefaultAccessTokenExpires  默认访问令牌过期时间
	DefaultAccessTokenExpires = time.Minute * 15

	// DefaultRefreshTokenExpires 默认刷新令牌过期时间
	DefaultRefreshTokenExpires = time.Hour * 24 * 7
)

func NewAuthenticatorConfig(ctx *bootstrap.Context) *authenticationV1.AuthenticatorOption {
	var cfg *authenticationV1.AuthenticatorOptionWrapper
	rawCfg, ok := ctx.GetCustomConfig("Authenticator")
	if ok {
		cfg = rawCfg.(*authenticationV1.AuthenticatorOptionWrapper)
	}
	if cfg == nil {
		return nil
	}
	return cfg.Authenticator
}

type Authenticator struct {
	log *log.Helper

	AdminAuthenticator authnEngine.Authenticator
	AppAuthenticator   authnEngine.Authenticator

	userTokenCache *UserTokenCache
	cfg            *authenticationV1.AuthenticatorOption
}

func NewAuthenticator(
	ctx *bootstrap.Context,
	cfg *authenticationV1.AuthenticatorOption,
	userTokenCache *UserTokenCache,
) *Authenticator {
	if cfg == nil {
		return nil
	}

	//log.Infof("Authenticator Config: %+v", cfg)

	a := Authenticator{
		log:            ctx.NewLoggerHelper("authenticator/data/core-service"),
		userTokenCache: userTokenCache,
		cfg:            cfg,
	}

	// 注意：初始化阶段必须 fail-fast，配置错误（如空 key、不支持的签名算法）时
	// NewAuthenticator 返回 nil + err。若用 _ 吞掉 err，后续 Authenticate 调用会在
	// AuthenticateToken 处空指针 panic，把整个登录/鉴权链路打挂。
	var err error
	a.AdminAuthenticator, err = authnJwt.NewAuthenticator(
		authnJwt.WithKey([]byte(cfg.Admin.GetKey())),
		authnJwt.WithSigningMethod(cfg.Admin.GetMethod()),
	)
	if err != nil {
		panic(fmt.Errorf("init admin authenticator failed: %w", err))
	}
	a.AppAuthenticator, err = authnJwt.NewAuthenticator(
		authnJwt.WithKey([]byte(cfg.App.GetKey())),
		authnJwt.WithSigningMethod(cfg.App.GetMethod()),
	)
	if err != nil {
		panic(fmt.Errorf("init app authenticator failed: %w", err))
	}

	return &a
}

// GetAccessTokenExpires 获取访问令牌过期时间
func (a *Authenticator) GetAccessTokenExpires(clientType authenticationV1.ClientType) time.Duration {
	switch clientType {
	case authenticationV1.ClientType_admin:
		return a.cfg.Admin.GetAccessTokenExpires().AsDuration()
	case authenticationV1.ClientType_app:
		return a.cfg.App.GetAccessTokenExpires().AsDuration()
	default:
		return DefaultAccessTokenExpires
	}
}

// GetRefreshTokenExpires 获取刷新令牌过期时间
func (a *Authenticator) GetRefreshTokenExpires(clientType authenticationV1.ClientType) time.Duration {
	switch clientType {
	case authenticationV1.ClientType_admin:
		return a.cfg.Admin.GetRefreshTokenExpires().AsDuration()
	case authenticationV1.ClientType_app:
		return a.cfg.App.GetRefreshTokenExpires().AsDuration()
	default:
		return DefaultRefreshTokenExpires
	}
}

// Authenticate 根据不同的客户端类型验证 Token
func (a *Authenticator) Authenticate(ctx context.Context, req *authenticationV1.ValidateTokenRequest) (*authenticationV1.ValidateTokenResponse, error) {
	if req == nil {
		return nil, authenticationV1.ErrorBadRequest("validate token request is nil")
	}

	if req.GetToken() == "" {
		return nil, authenticationV1.ErrorBadRequest("token is empty")
	}

	authenticator, err := a.getAuthenticator(req.GetClientType())
	if err != nil {
		return nil, err
	}

	switch req.GetTokenCategory() {
	case authenticationV1.TokenCategory_ACCESS:
		// Authenticate Token
		var claims *authnEngine.AuthClaims
		claims, err = authenticator.AuthenticateToken(req.GetToken())
		if err != nil {
			return nil, authenticationV1.ErrorUnauthorized("authenticate token failed: [%v]", err)
		}

		// Check Token Expiration
		if jwt.IsTokenExpired(claims) {
			return &authenticationV1.ValidateTokenResponse{
				IsValid: false,
			}, authenticationV1.ErrorUnauthorized("access token is expired")
		}

		// Check Token Validity
		//if !jwt.IsTokenNotValidYet(claims) {
		//	return &authenticationV1.ValidateTokenResponse{
		//		IsValid: false,
		//	}, authenticationV1.ErrorUnauthorized("access token is not valid yet")
		//}

		// Parse Token Payload
		var payload *authenticationV1.UserTokenPayload
		payload, err = jwt.NewUserTokenPayloadWithClaims(claims)
		if err != nil {
			return &authenticationV1.ValidateTokenResponse{
				IsValid: false,
			}, err
		}

		// Check token validity in cache
		if !req.GetSkipRedis() {
			var valid bool
			if valid, err = a.userTokenCache.IsValidAccessToken(ctx, req.GetClientType(), payload.GetUserId(), payload.GetJti(), req.GetToken()); err != nil {
				return &authenticationV1.ValidateTokenResponse{
					IsValid: false,
				}, authenticationV1.ErrorUnauthorized("invalid access token: [%v]", err)
			}
			if !valid {
				return &authenticationV1.ValidateTokenResponse{
					IsValid: false,
				}, authenticationV1.ErrorUnauthorized("access token is revoked or expired")
			}
		}

		// Check if token is blocked
		if !req.GetSkipBlacklist() {
			if a.userTokenCache.IsBlockedAccessToken(ctx, payload.GetJti()) {
				return &authenticationV1.ValidateTokenResponse{
					IsValid: false,
				}, authenticationV1.ErrorUnauthorized("access token is blocked")
			}
		}

		return &authenticationV1.ValidateTokenResponse{
			IsValid: true,
			Payload: payload,
		}, nil

	case authenticationV1.TokenCategory_REFRESH:
		var exist bool
		if exist, _, err = a.userTokenCache.IsExistRefreshToken(ctx, req.GetClientType(), req.GetUserId(), req.GetToken()); err != nil || !exist {
			return &authenticationV1.ValidateTokenResponse{
				IsValid: false,
			}, authenticationV1.ErrorUnauthorized("refresh token not found for user")
		}

		return &authenticationV1.ValidateTokenResponse{
			IsValid: true,
		}, nil

	default:
		return nil, authenticationV1.ErrorBadRequest("invalid token category")
	}
}

// GetSessionMeta 读取单个会话元数据（在线会话/刷新继承用）；不存在返回 nil。
func (a *Authenticator) GetSessionMeta(ctx context.Context, clientType authenticationV1.ClientType, userId int64, jti string) (*SessionMeta, error) {
	return a.userTokenCache.GetSessionMeta(ctx, clientType, userId, jti)
}

// UpdateSessionLoginAt 回写会话元数据的登录时间（刷新轮换继承首次登录时间）。
func (a *Authenticator) UpdateSessionLoginAt(ctx context.Context, clientType authenticationV1.ClientType, userId int64, jti string, loginAt int64) error {
	meta, err := a.userTokenCache.GetSessionMeta(ctx, clientType, userId, jti)
	if err != nil || meta == nil {
		return err
	}
	meta.LoginAt = loginAt
	// TTL 未知（refresh TTL 随签发已定），这里按剩余 refresh 有效期近似不划算——
	// 直接以原键重写并沿用原 TTL 会丢精度；取 refresh 过期时长即可（与签发同源）。
	return a.userTokenCache.SaveSessionMeta(ctx, clientType, userId, jti, meta, a.GetRefreshTokenExpires(clientType))
}

// ListSessionEntries 扫描全部在线会话（平台管理员视图）。
func (a *Authenticator) ListSessionEntries(ctx context.Context) ([]SessionEntry, error) {
	return a.userTokenCache.ListSessionEntries(ctx)
}

// CreateUserToken 创建用户令牌对（访问令牌和刷新令牌）
func (a *Authenticator) CreateUserToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	tokenPayload *authenticationV1.UserTokenPayload,
) (accessToken, refreshToken, jti string, err error) {
	if tokenPayload == nil {
		return "", "", "", authenticationV1.ErrorBadRequest("token payload is nil")
	}

	if jti = a.newJwtId(); jti == "" {
		return "", "", "", authenticationV1.ErrorServiceUnavailable("create jwt id failed")
	}

	tokenPayload.Jti = trans.Ptr(jti)

	// CreateTranslation Access Token
	if accessToken, err = a.newAccessToken(clientType, tokenPayload); accessToken == "" || err != nil {
		return "", "", "", authenticationV1.ErrorServiceUnavailable("create access token failed")
	}

	// CreateTranslation Refresh Token
	if refreshToken, err = a.newRefreshToken(); refreshToken == "" || err != nil {
		return "", "", "", authenticationV1.ErrorServiceUnavailable("create refresh token failed")
	}

	// Store tokens in cache
	if err = a.userTokenCache.AddTokenPair(
		ctx,
		clientType,
		tokenPayload.GetUserId(),
		jti,
		accessToken,
		refreshToken,
		a.GetAccessTokenExpires(clientType),
		a.GetRefreshTokenExpires(clientType),
	); err != nil {
		return "", "", "", err
	}

	// 会话元数据随签发写入，TTL 与 refresh token 一致（在线会话列表数据源）
	if metaErr := a.userTokenCache.SaveSessionMeta(ctx, clientType, tokenPayload.GetUserId(), jti, &SessionMeta{
		Username:  tokenPayload.GetUsername(),
		TenantId:  tokenPayload.GetTenantId(),
		Ip:        tokenPayload.GetIp(),
		UserAgent: tokenPayload.GetUserAgent(),
		DeviceId:  tokenPayload.GetDeviceId(),
	}, a.GetRefreshTokenExpires(clientType)); metaErr != nil {
		// 元数据写失败不阻断发令牌：会话列表缺一条的代价远小于登录失败的代价
		a.log.Errorf("save session meta failed for user [%d]: [%v]", tokenPayload.GetUserId(), metaErr)
	}

	return
}

// CreateMachineToken 签发机器令牌（AK/SK 令牌交换专用）：
// 仅签发 access token（短期、无 refresh、不写会话元数据——机器令牌无对应用户行，
// 不出现在在线会话列表，走 CreateUserToken 的 userId 缓存键与 refresh 链路都不适用）。
func (a *Authenticator) CreateMachineToken(
	ctx context.Context,
	tokenPayload *authenticationV1.UserTokenPayload,
) (accessToken string, expires time.Duration, err error) {
	if tokenPayload == nil {
		return "", 0, authenticationV1.ErrorBadRequest("token payload is nil")
	}

	var jti string
	if jti = a.newJwtId(); jti == "" {
		return "", 0, authenticationV1.ErrorServiceUnavailable("create jwt id failed")
	}
	tokenPayload.Jti = trans.Ptr(jti)

	if accessToken, err = a.newAccessToken(authenticationV1.ClientType_admin, tokenPayload); accessToken == "" || err != nil {
		return "", 0, authenticationV1.ErrorServiceUnavailable("create access token failed")
	}

	// 访问令牌必须进 Redis 缓存：auth 中间件的校验器会核对缓存中的令牌，
	// 未入缓存的令牌会被判为"已吊销/过期"。机器令牌 userId=0、admin 面签名。
	expires = a.GetAccessTokenExpires(authenticationV1.ClientType_admin)
	if err = a.userTokenCache.AddAccessToken(ctx, authenticationV1.ClientType_admin, tokenPayload.GetUserId(), jti, accessToken, expires); err != nil {
		return "", 0, authenticationV1.ErrorServiceUnavailable("cache machine token failed")
	}

	return accessToken, expires, nil
}

// RevokeUserToken 撤销用户令牌
func (a *Authenticator) RevokeUserToken(ctx context.Context, clientType authenticationV1.ClientType, userId int64) error {
	if a.userTokenCache == nil {
		a.log.Error("userTokenCache is nil")
		return authenticationV1.ErrorServiceUnavailable("token cache unavailable")
	}

	if userId == 0 {
		return authenticationV1.ErrorBadRequest("invalid user id")
	}

	if _, err := a.getAuthenticator(clientType); err != nil {
		return err
	}

	if err := a.userTokenCache.RevokeToken(ctx, clientType, userId); err != nil {
		a.log.Errorf("revoke user token failed: %v", err)
		return err
	}

	return nil
}

func (a *Authenticator) RevokeTokenByJti(ctx context.Context, clientType *authenticationV1.ClientType, userId int64, jti string) error {
	if clientType != nil {
		if _, err := a.getAuthenticator(*clientType); err != nil {
			return err
		}
		return a.userTokenCache.RevokeTokenByJti(ctx, *clientType, userId, jti)
	}

	if err := a.userTokenCache.RevokeTokenByJti(ctx, authenticationV1.ClientType_admin, userId, jti); err != nil {
		return err
	}
	return a.userTokenCache.RevokeTokenByJti(ctx, authenticationV1.ClientType_app, userId, jti)
}

// VerifyRefreshToken 验证刷新令牌，并原子地吊销旧令牌对。
// 使用 Lua 脚本保证「验证 RT → 删除 RT → 删除 AT」的原子性，避免 TOCTOU 竞态。
func (a *Authenticator) VerifyRefreshToken(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId int64,
	jti string,
	refreshToken string,
) (err error) {
	if a.userTokenCache == nil {
		a.log.Error("userTokenCache is nil")
		return authenticationV1.ErrorServiceUnavailable("token cache unavailable")
	}
	if userId == 0 {
		return authenticationV1.ErrorBadRequest("invalid user id")
	}
	if jti == "" || refreshToken == "" {
		return authenticationV1.ErrorBadRequest("jti or refresh token is empty")
	}
	if _, err = a.getAuthenticator(clientType); err != nil {
		return err
	}

	// 原子验证并吊销旧令牌对（Lua 脚本保证原子性）
	var valid bool
	if valid, err = a.userTokenCache.VerifyAndRevokeTokenPair(ctx, clientType, userId, jti, refreshToken); err != nil {
		a.log.Errorf("verify refresh token failed for user [%d]: [%s]", userId, err)
		return authenticationV1.ErrorServiceUnavailable("verify refresh token failed")
	}
	if !valid {
		a.log.Errorf("invalid refresh token for user [%d]", userId)
		return authenticationV1.ErrorIncorrectRefreshToken("invalid refresh token")
	}

	return nil
}

// GetAccessTokens 获取用户的所有访问令牌
func (a *Authenticator) GetAccessTokens(
	ctx context.Context,
	clientType authenticationV1.ClientType,
	userId int64,
) []string {
	return a.userTokenCache.GetAccessTokens(ctx, clientType, userId)
}

// BlockToken 封禁访问令牌
func (a *Authenticator) BlockToken(
	ctx context.Context,
	req *authenticationV1.BlockTokenRequest,
) (err error) {
	var jti string
	switch req.Target.(type) {
	case *authenticationV1.BlockTokenRequest_Token:
		var exist bool
		exist, jti, err = a.userTokenCache.IsExistAccessToken(ctx, req.GetClientType(), req.GetUserId(), req.GetToken())
		if err != nil {
			a.log.Errorf("check access token existence failed: [%v]", err)
			return authenticationV1.ErrorServiceUnavailable("check access token existence failed")
		}
		if !exist {
			a.log.Warnf("access token not found for user [%d]", req.GetUserId())
			return authenticationV1.ErrorAccessTokenNotFound("access token not found")
		}

	case *authenticationV1.BlockTokenRequest_Jti:
		var exist bool
		exist, err = a.userTokenCache.IsExistAccessTokenByJti(ctx, req.GetClientType(), req.GetUserId(), req.GetJti())
		if err != nil {
			a.log.Errorf("check access token existence by jti failed: [%v]", err)
			return authenticationV1.ErrorServiceUnavailable("check access token existence failed")
		}
		if !exist {
			a.log.Warnf("access token not found for user [%d] by jti", req.GetUserId())
			return authenticationV1.ErrorAccessTokenNotFound("access token not found")
		}
		jti = req.GetJti()

	default:
		a.log.Error("invalid block token request target")
		return authenticationV1.ErrorBadRequest("invalid block token request target")
	}

	return a.userTokenCache.AddBlockedAccessToken(ctx, jti, req.GetReason(), req.GetDuration().AsDuration())
}

func (a *Authenticator) UnblockToken(
	ctx context.Context,
	req *authenticationV1.UnblockTokenRequest,
) (err error) {
	var jti string
	switch req.Target.(type) {
	case *authenticationV1.UnblockTokenRequest_Token:
		var exist bool
		exist, jti, err = a.userTokenCache.IsExistAccessToken(ctx, req.GetClientType(), req.GetUserId(), req.GetToken())
		if err != nil {
			a.log.Errorf("check access token existence failed: [%v]", err)
			return authenticationV1.ErrorServiceUnavailable("check access token existence failed")
		}
		if !exist {
			a.log.Warnf("access token not found for user [%d]", req.GetUserId())
			return authenticationV1.ErrorAccessTokenNotFound("access token not found")
		}

	case *authenticationV1.UnblockTokenRequest_Jti:
		var exist bool
		exist, err = a.userTokenCache.IsExistAccessTokenByJti(ctx, req.GetClientType(), req.GetUserId(), req.GetJti())
		if err != nil {
			a.log.Errorf("check access token existence by jti failed: [%v]", err)
			return authenticationV1.ErrorServiceUnavailable("check access token existence failed")
		}
		if !exist {
			a.log.Warnf("access token not found for user [%d] by jti", req.GetUserId())
			return authenticationV1.ErrorAccessTokenNotFound("access token not found")
		}
		jti = req.GetJti()

	default:
		a.log.Error("invalid block token request target")
		return authenticationV1.ErrorBadRequest("invalid block token request target")
	}

	return a.userTokenCache.RevokeTokenByJti(ctx, req.GetClientType(), req.GetUserId(), jti)
}

// getAuthenticator 根据客户端类型获取认证器
func (a *Authenticator) getAuthenticator(clientType authenticationV1.ClientType) (authnEngine.Authenticator, error) {
	var authenticator authnEngine.Authenticator
	switch clientType {
	case authenticationV1.ClientType_admin:
		authenticator = a.AdminAuthenticator
	case authenticationV1.ClientType_app:
		authenticator = a.AppAuthenticator
	default:
		a.log.Error("invalid client type: [%v]", clientType)
		return nil, authenticationV1.ErrorBadRequest("invalid client type")
	}
	return authenticator, nil
}

// newAccessToken 创建访问令牌
func (a *Authenticator) newAccessToken(
	clientType authenticationV1.ClientType,
	tokenPayload *authenticationV1.UserTokenPayload,
) (accessToken string, err error) {
	if tokenPayload == nil {
		a.log.Error("token payload is nil")
		return "", authenticationV1.ErrorBadRequest("token payload is nil")
	}

	expTime := time.Now().Add(a.GetAccessTokenExpires(clientType))
	authClaims := jwt.NewUserTokenAuthClaims(tokenPayload, &expTime)

	authenticator, err := a.getAuthenticator(clientType)
	if err != nil {
		return "", err
	}

	accessToken, err = authenticator.CreateIdentity(*authClaims)
	if err != nil {
		a.log.Error("create access token failed: [%v]", err)
		return "", authenticationV1.ErrorServiceUnavailable("create access token failed")
	}

	return accessToken, nil
}

// newRefreshToken 创建刷新令牌
func (a *Authenticator) newRefreshToken() (refreshToken string, err error) {
	refreshToken, err = jwtutil.NewRefreshToken()
	if err != nil {
		a.log.Error("create refresh token failed: [%v]", err)
		return "", authenticationV1.ErrorServiceUnavailable("create refresh token failed")
	}
	return refreshToken, nil
}

// newJwtId 创建 JWT ID
func (a *Authenticator) newJwtId() string {
	return jwtutil.NewJWTId()
}
