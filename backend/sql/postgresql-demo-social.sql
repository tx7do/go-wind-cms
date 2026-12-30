-- 社交账号演示数据（幂等：按 tenant_id + platform + handle 避免重复插入）
-- 说明：凭据字段仅存放脱敏演示占位值，真实发布前请在管理页重新填入有效凭据。
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO social_accounts (tenant_id, platform, name, handle, credentials, credential_hint, is_enabled, remark, created_at, updated_at)
SELECT v.tenant_id, v.platform, v.name, v.handle, v.credentials, v.credential_hint, v.is_enabled, v.remark, NOW(), NOW()
FROM (
    VALUES
        (1, 'PLATFORM_BLUESKY',   'GoWind 官方 Bluesky',   'gowind.bsky.social',           '{}', '****-demo-bsky', true,  '官方英文社区动态同步账号'),
        (1, 'PLATFORM_MASTODON',  'GoWind Mastodon',       'https://mastodon.social',      '{}', '****-demo-mstn', true,  '开源社区长文与版本发布同步'),
        (1, 'PLATFORM_DEVTO',     'GoWind Dev.to 专栏',    'gowind-dev',                   '{}', '****-demo-devt', true,  '技术博客文章跨平台分发'),
        (1, 'PLATFORM_TELEGRAM',  'GoWind 发布通知频道',   '@gowind_cms_channel',          '{}', '****-demo-tgbt', true,  '重要更新自动推送 Telegram 频道'),
        (1, 'PLATFORM_WORDPRESS', 'GoWind 备份博客站点',   'https://blog.example.com',     '{}', '****-demo-wpap', true,  'WordPress 镜像站内容同步'),
        (1, 'PLATFORM_WECHAT_OA', 'GoWind 微信公众号',     'wx_demo_app_id',               '{}', '****-demo-wxoa', false, '演示占位，待接入真实公众号 AppSecret 后启用')
) AS v(tenant_id, platform, name, handle, credentials, credential_hint, is_enabled, remark)
WHERE NOT EXISTS (
    SELECT 1
    FROM social_accounts s
    WHERE s.tenant_id = v.tenant_id
      AND s.platform = v.platform
      AND s.handle = v.handle
      AND s.deleted_at IS NULL
);
