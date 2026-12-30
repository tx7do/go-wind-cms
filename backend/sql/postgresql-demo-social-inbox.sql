-- 社交收件箱演示数据（幂等：按 platform + external_id 避免重复插入）
-- 依赖：social_accounts (id 3, 4, 6)
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO social_inbox_items (
    tenant_id, platform, account_id, type, external_id,
    author_name, author_handle, content, url, occurred_at, read_at, created_at, updated_at
)
SELECT
    v.tenant_id, v.platform, v.account_id, v.type, v.external_id,
    v.author_name, v.author_handle, v.content, v.url, v.occurred_at, v.read_at, NOW(), NOW()
FROM (
    VALUES
        (1, 'PLATFORM_BLUESKY',  3, 'reply',   'demo-inbox-bsky-1', 'Alex Chen',      '@alexchen.bsky.social',  '这个 Go + React 19 的 Headless CMS 架构很清晰！请问有 Docker Compose 一键部署文档吗？', 'https://bsky.app/profile/alexchen.bsky.social/post/demo1',  NOW() - INTERVAL '35 minute', NULL),
        (1, 'PLATFORM_MASTODON', 4, 'mention', 'demo-inbox-mstn-1', '林小满',         '@linxm@mastodon.social', '刚体验了 @gowind 的 AI 编排工作流和内容日历，暗色模式质感很不错！',                     'https://mastodon.social/@linxm/10001',                      NOW() - INTERVAL '2 hour',    NULL),
        (1, 'PLATFORM_BLUESKY',  3, 'reply',   'demo-inbox-bsky-2', 'Sarah Lin',      '@sarahlin.dev',          'Does the multi-site setting also support independent navigation trees per locale?',       'https://bsky.app/profile/sarahlin.dev/post/demo2',          NOW() - INTERVAL '4 hour',    NULL),
        (1, 'PLATFORM_TELEGRAM', 6, 'reply',   'demo-inbox-tg-1',   '张伟',           '@zhangwei_go',           '新版本的 URL 重定向导出 nginx map 功能很实用，省了不少手工配置。',                       'https://t.me/gowind_cms_channel/101?comment=1',             NOW() - INTERVAL '6 hour',    NULL),
        (1, 'PLATFORM_MASTODON', 4, 'reply',   'demo-inbox-mstn-2', 'DevOps Weekly',  '@devops@fosstodon.org',  'Great write-up on Ent + Kratos wiring without Wire! Shared it in our weekly notes.',     'https://fosstodon.org/@devops/10002',                       NOW() - INTERVAL '1 day',     NOW() - INTERVAL '20 hour'),
        (1, 'PLATFORM_BLUESKY',  3, 'mention', 'demo-inbox-bsky-3', 'Kevin Wu',       '@kevinwu.bsky.social',   '推荐 @gowind.bsky.social，开源无头 CMS 里少见带协同编辑和 A/B 实验的。',                 'https://bsky.app/profile/kevinwu.bsky.social/post/demo3',   NOW() - INTERVAL '2 day',     NOW() - INTERVAL '1 day'),
        (1, 'PLATFORM_MASTODON', 4, 'reply',   'demo-inbox-mstn-3', '陈思远',         '@chensy@mastodon.online','请问评论管理支持自动识别垃圾评论吗？还是主要靠人工审核置顶？',                           'https://mastodon.online/@chensy/10003',                     NOW() - INTERVAL '3 day',     NOW() - INTERVAL '2 day'),
        (1, 'PLATFORM_TELEGRAM', 6, 'mention', 'demo-inbox-tg-2',   '王敏',           '@wangmin_fe',            '静态导出版的 Next.js C 端打包体积很小，直接丢 nginx 托管非常省心。',                     'https://t.me/gowind_cms_channel/98?comment=3',              NOW() - INTERVAL '4 day',     NOW() - INTERVAL '3 day')
) AS v(
    tenant_id, platform, account_id, type, external_id,
    author_name, author_handle, content, url, occurred_at, read_at
)
WHERE NOT EXISTS (
    SELECT 1
    FROM social_inbox_items i
    WHERE i.platform = v.platform
      AND i.external_id = v.external_id
      AND i.deleted_at IS NULL
);
