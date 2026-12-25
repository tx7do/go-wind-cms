import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Form, Input, Button, Checkbox, App } from 'antd';
import {
  UserOutlined,
  LockOutlined,
  SafetyOutlined,
  TeamOutlined,
} from '@ant-design/icons';
import { useAuthStore } from '@/stores';
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { fetchGenerateCaptcha } from '@/api';
import { fetchTenantBranding } from '@/api/hooks/tenant-branding';
import { apiClient } from '@/api/client';

/**
 * 验证码控件：输入框与图片盒同排，组成单一受控组件挂进 Form.Item。
 * value/onChange 由 Form.Item 注入后透传给 Input；校验错误渲染在整行下方，
 * 验证码图不会被错误行挤偏（旧结构嵌套 Form.Item + items-center 会在报错时下坠）。
 */
const CaptchaField: React.FC<{
  value?: string;
  onChange?: React.ChangeEventHandler<HTMLInputElement>;
  label?: string;
  placeholder?: string;
  imageEl?: React.ReactNode;
}> = ({ value, onChange, label, placeholder, imageEl }) => (
  <div className="flex items-center gap-2">
    <Input
      prefix={<SafetyOutlined />}
      aria-label={label}
      placeholder={placeholder}
      autoComplete="off"
      value={value}
      onChange={onChange}
    />
    {imageEl}
  </div>
);

const Login: React.FC = () => {
  const { t } = useTranslation('auth');
  const { login, loginLoading } = useAuthStore();
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const { message } = App.useApp();

  // 验证码状态
  const [captchaId, setCaptchaId] = useState<string>('');
  // 渐进式验证码：初始不要求，后端对失败达阈值的登录投递
  // CAPTCHA_REQUIRED reason 才点亮输入与图片，图片拉取随之懒加载。
  const [captchaRequired, setCaptchaRequired] = useState(false);
  const [captchaImage, setCaptchaImage] = useState<string>('');
  const [captchaLoading, setCaptchaLoading] = useState(false);

  // OIDC SSO 状态
  const [ssoLoading, setSsoLoading] = useState(false);
  // StrictMode 下 effect 双跑，OIDC 回调只允许消费一次
  const ssoHandledRef = useRef(false);

  // 租户白标：租户编号失焦后拉取（blur 语义自带防抖），命中则替换站牌
  const [tenantBranding, setTenantBranding] = useState<{ found: boolean; name: string; logoUrl: string } | null>(null);
  const applyTenantBranding = useCallback(async (code: string) => {
    const trimmed = (code || '').trim();
    if (!trimmed) {
      setTenantBranding(null);
      return;
    }
    try {
      const branding = await fetchTenantBranding(trimmed);
      setTenantBranding(branding.found ? branding : null);
    } catch (brandingError) {
      // 白标是非关键路径：失败静默保持默认品牌，原始错误留控制台
      console.warn('fetch tenant branding failed', brandingError);
      setTenantBranding(null);
    }
  }, []);

  // 获取验证码
  const refreshCaptcha = useCallback(async () => {
    setCaptchaLoading(true);
    try {
      const resp = await fetchGenerateCaptcha();
      setCaptchaId(resp.captchaId ?? '');
      setCaptchaImage(resp.imageBase64 ?? '');
    } catch {
      // 验证码获取失败不阻断页面，登录时会再次校验
    } finally {
      setCaptchaLoading(false);
    }
  }, []);

  useEffect(() => {
    // 渐进式验证码：未要求时不预拉图片。
    if (!captchaRequired) return;
    // React 18 StrictMode 下 effect 会执行两次，导致两个并发的
    // fetchGenerateCaptcha 请求；后到的响应会覆盖先到的 captchaId，
    // 而后端通常一次性消费 captcha，登录时用的 captchaId 可能对应已被
    // 先到请求作废的 captcha。这里用 cancelled 标志位丢弃首次（被 double-invoke
    // 的第一次）请求的结果，确保 state 始终是最后一次请求的值。
    let cancelled = false;
    const run = async () => {
      setCaptchaLoading(true);
      try {
        const resp = await fetchGenerateCaptcha();
        if (cancelled) return;
        setCaptchaId(resp.captchaId ?? '');
        setCaptchaImage(resp.imageBase64 ?? '');
      } catch {
        // 验证码获取失败不阻断页面，登录时会再次校验
      } finally {
        if (!cancelled) setCaptchaLoading(false);
      }
    };
    run();
    return () => {
      cancelled = true;
    };
  }, [captchaRequired]);

  // ===== OIDC 授权码回调：IdP 携 code+state 跳回本页，直接换发本仓令牌 =====
  // 登录成功走 store 默认的整页跳 homePath：本页本就经整页跳转到达，
  // 全页加载让 createBrowserRouter 以最终地址重建，规避 SPA 导航竞态。
  useEffect(() => {
    const code = searchParams.get('code');
    const state = searchParams.get('state');
    if (!code || !state || ssoHandledRef.current) return;
    ssoHandledRef.current = true;

    // 消费掉地址栏中的 code/state（服务端 state 一次性，前端同步清理防重放观感）
    navigate(window.location.pathname, { replace: true });

    setSsoLoading(true);
    useAuthStore
      .getState()
      .login({
        grant_type: 'authorization_code',
        code,
        oidc_state: state,
      })
      .catch((error: unknown) => {
        console.error('OIDC login failed:', error);
        message.error(
          error instanceof Error && error.message
            ? error.message
            : t('ssoLoginFailed'),
        );
      })
      .finally(() => setSsoLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // 企业 SSO 登录：向后台换取授权跳转地址（state 由服务端生成暂存）后整页跳 IdP
  const handleSsoLogin = async () => {
    setSsoLoading(true);
    try {
      const resp = await apiClient.authenticationService.GetOidcAuthorizeUrl({
        redirect_uri: `${window.location.origin}/auth/login`,
      });
      if (resp.authorizeUrl) {
        window.location.href = resp.authorizeUrl;
        return; // 跳转中，保持 loading 态
      }
      setSsoLoading(false);
    } catch (error: unknown) {
      console.error('Get OIDC authorize url failed:', error);
      setSsoLoading(false);
      message.error(
        error instanceof Error && error.message
          ? error.message
          : t('ssoLoginFailed'),
      );
    }
  };

  const handleSubmit = async (values: {
    username: string;
    password: string;
    tenant_code?: string;
    remember?: boolean;
    captcha?: string;
  }) => {
    // 跳转目标：redirect 参数 → 用户 homePath → 首页。
    // 校验必须为同源相对路径，防止开放重定向（如 ?redirect=https://evil.com 或 //evil.com）
    const resolveSafeRedirect = () => {
      const rawRedirect =
        searchParams.get('redirect') || useAuthStore.getState().userInfo?.homePath || '/';
      return typeof rawRedirect === 'string' &&
        rawRedirect.startsWith('/') &&
        !rawRedirect.startsWith('//')
        ? rawRedirect
        : '/';
    };
    try {
      await login(
        {
          username: values.username,
          password: values.password,
          tenant_code: values.tenant_code,
          grant_type: 'password',
        },
        // onSuccess：store 检测到回调即跳过默认的 window.location.href 整页跳转，
        // 改由这里立即经 react-router 跳转。必须赶在 AppRouter 重建 router
        // （createBrowserRouter 以 window.location 为初始地址）之前完成。
        // 旧实现是 store 整页跳 homePath 与本页 300ms 定时器 navigate(redirect)
        // 赛跑：location.href 同步改写 window.location 使新 router 落在 homePath，
        // 定时器的 pushState 又把地址栏推回 redirect，两者各说各话——
        // 复现为"URL /content/posts 渲染着仪表盘"，手动刷新才恢复。
        () => navigate(resolveSafeRedirect()),
        // 渐进式验证码：未要求时不传——login 封装的 setCaptchaHeaders 无空值守卫，
        // 恒传会把空值头发给后端（后端空 header 即校验失败）。
        captchaRequired
          ? { id: captchaId, value: values.captcha ?? '' }
          : undefined,
      );

      message.success(t('loginSuccess'));
    } catch (error: unknown) {
      const err = error as { reason?: string; message?: string };
      // 渐进式验证码：CAPTCHA_REQUIRED 点亮输入与图片；已处于要求态的失败刷新图片。
      if (err?.reason === 'CAPTCHA_REQUIRED') {
        if (!captchaRequired) {
          setCaptchaRequired(true);
          refreshCaptcha();
          return;
        }
        refreshCaptcha();
      } else if (captchaRequired) {
        // 验证码错误/凭据错误等：要求态下的失败刷新图片防试猜
        refreshCaptcha();
      }
      console.error('login failed:', error);
      // 弹出错误提示（与 CRUD 页面统一模式：优先用后端 message，兜底走 i18n）
      message.error(err?.message || t('loginFailed'));
    }
  };

  /**
   * 验证码图片盒：与输入框等高（h-11=44px），宽 132px 与后端 240×80（3:1）等比，
   * img object-cover 满高填充无留白。点击刷新验证码。
   */
  const captchaImageEl = (
    <div
      className="flex items-center justify-center overflow-hidden w-[132px] h-11 shrink-0 rounded-lg cursor-pointer border border-solid bg-white light:border-black/10 light:bg-black/[0.03]"
      title={t('captchaRefresh')}
      onClick={() => !captchaLoading && refreshCaptcha()}
    >
      {captchaImage ? (
        <img
          src={captchaImage}
          alt="captcha"
          className="h-full w-full object-cover"
        />
      ) : (
        // 占位文案走 §2.1 的实底暗墨而非次要文字档：外层盒子两态都是浅底
        // （暗色 bg-white / 浅色 bg-black/[0.03]），实测次要档在浅底上只有 2.6:1。
        <span className="text-[color:var(--gowind-solid-ink)] text-xs">
          {captchaLoading ? '...' : t('captchaRefresh')}
        </span>
      )}
    </div>
  );

  return (
    <div className="w-full max-w-[420px]">
      {/* 标题（租户白标命中时替换为租户 Logo/名称） */}
      <div className="mb-11">
        {tenantBranding ? (
          <>
            {tenantBranding.logoUrl && (
              <img
                src={tenantBranding.logoUrl}
                alt={tenantBranding.name}
                className="h-12 mb-3 object-contain"
              />
            )}
            <h2 className="text-[34px] font-extrabold tracking-[-0.5px] mb-2.5 text-[color:var(--ant-color-text)]">
              {tenantBranding.name}
            </h2>
            <p className="text-[15px] leading-relaxed text-[color:var(--gowind-secondary-text)]">
              {t('welcomeBack')}
            </p>
          </>
        ) : (
          <>
            <h2 className="text-[34px] font-extrabold tracking-[-0.5px] mb-2.5 text-[color:var(--ant-color-text)]">
              {t('welcomeBack')}
            </h2>
            <p className="text-[15px] leading-relaxed text-[color:var(--gowind-secondary-text)]">
              {t('loginDescription')}
            </p>
          </>
        )}
      </div>

      {/* 登录表单卡片 —— 实底表面色 + 24px 大圆角 + 主色柔影（对齐 vben 认证面板） */}
      <div className="rounded-3xl border border-[color:var(--ant-color-border-secondary)] bg-[color:var(--ant-color-bg-container)] p-8 shadow-[0_12px_40px_-8px_rgba(0,107,230,0.18)]">
        <Form
          name="login"
          onFinish={handleSubmit}
          size="large"
          initialValues={{ remember: true }}
          className="login-form"
        >
          <Form.Item name="tenant_code" className="login-form-item">
            <Input
              prefix={<UserOutlined />}
              aria-label={t('tenantCodeLabel')}
              placeholder={t('tenantCodePlaceholder')}
              autoComplete="off"
              onBlur={(e) => applyTenantBranding(e.target.value)}
            />
          </Form.Item>

          <Form.Item
            name="username"
            className="login-form-item"
            rules={[
              {
                required: true,
                message: t('usernameRequired'),
              },
            ]}
          >
            <Input
              prefix={<UserOutlined />}
              aria-label={t('usernameLabel')}
              placeholder={t('usernamePlaceholder')}
              autoComplete="username"
            />
          </Form.Item>

          <Form.Item
            name="password"
            className="login-form-item"
            rules={[
              {
                required: true,
                message: t('passwordRequired'),
              },
            ]}
          >
            <Input.Password
              prefix={<LockOutlined />}
              aria-label={t('passwordLabel')}
              placeholder={t('passwordPlaceholder')}
              autoComplete="current-password"
            />
          </Form.Item>

          {/* 验证码 —— 输入框与图片盒组成单一受控组件（CaptchaField），
              校验错误渲染在整行下方，图片盒与输入框始终保持等高对齐。
              渐进式：初始不渲染，后端投递 CAPTCHA_REQUIRED 后点亮 */}
          {captchaRequired && (
            <Form.Item
              name="captcha"
              rules={[
                {
                  required: true,
                  message: t('captchaRequired'),
                },
              ]}
              className="login-form-item"
            >
              <CaptchaField
                label={t('captchaLabel')}
                placeholder={t('captchaPlaceholder')}
                imageEl={captchaImageEl}
              />
            </Form.Item>
          )}

          <Form.Item className="login-remember-item">
            <Form.Item name="remember" valuePropName="checked" noStyle>
              <Checkbox>{t('rememberAccount')}</Checkbox>
            </Form.Item>
          </Form.Item>

          <Form.Item className="login-form-item">
            <Button
              type="primary"
              htmlType="submit"
              loading={loginLoading}
              block
              className="login-submit-btn"
            >
              {loginLoading ? t('loggingIn') : t('loginButton')}
            </Button>
          </Form.Item>

          {/* 企业 SSO 入口：OIDC 配置未启用时点击会有后端错误提示，不影响密码登录。
              my-5 与表单 20px 行距同档（顶部经边距折叠维持 20px，底部补齐，
              此前 mt-1 时分隔行下面是 0px、贴死 SSO 按钮） */}
          <div className="my-5 flex items-center gap-3">
            <div className="h-px flex-1 bg-[color:var(--ant-color-border-secondary)]" />
            <span className="text-xs text-[color:var(--ant-color-text-quaternary)]">
              {t('ssoOrDivider')}
            </span>
            <div className="h-px flex-1 bg-[color:var(--ant-color-border-secondary)]" />
          </div>

          <Form.Item className="login-form-item mb-0">
            <Button
              block
              size="large"
              icon={<TeamOutlined />}
              loading={ssoLoading}
              disabled={loginLoading}
              onClick={handleSsoLogin}
            >
              {t('ssoLogin')}
            </Button>
          </Form.Item>
        </Form>
      </div>

      {/* 底部链接 */}
      <div className="mt-6 text-center text-[13px]">
        <span className="text-[color:var(--ant-color-text-secondary)]">
          {t('noAccount')}{' '}
        </span>
        {/* 忘记密码：邮件重置验证码两步流（/admin/v1/forgot-password 免鉴权） */}
        <Link
          to="/auth/forgot-password"
          className="text-[color:var(--ant-color-text-secondary)] hover:text-[color:var(--ant-color-primary)]"
          style={{ fontSize: 13 }}
        >
          {t('forgotPassword')}
        </Link>
      </div>
    </div>
  );
};

export default Login;
