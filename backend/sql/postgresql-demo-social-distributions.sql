-- 内容分发演示数据（幂等：按 tenant_id + account_id + post_id + platform 避免重复插入）
-- 依赖：social_accounts (id 3..8) 与 posts (id 146..153)
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO social_distributions (
    tenant_id, platform, account_id, post_id, title, override_text, status,
    publish_time, published_at, external_uri, external_id, error_message,
    likes, replies, reposts, publish_attempts, created_at, updated_at
)
SELECT
    v.tenant_id, v.platform, v.account_id, v.post_id, v.title, v.override_text, v.status,
    v.publish_time, v.published_at, v.external_uri, v.external_id, v.error_message,
    v.likes, v.replies, v.reposts, v.publish_attempts, NOW(), NOW()
FROM (
    VALUES
        (1, 'PLATFORM_BLUESKY',   3, 146, NULL, 'GoWind Content Hub 新版本发布：支持多站点、多语言与 AI 编排工作流。', 'STATUS_PUBLISHED', NOW() - INTERVAL '1 day',  NOW() - INTERVAL '1 day',  'https://bsky.app/profile/gowind.bsky.social/post/demo1', 'demo-bsky-1', NULL, 42, 8, 15, 1),
        (1, 'PLATFORM_MASTODON',  4, 147, NULL, '从零搭建无头内容中枢：Go + Kratos + Ent 架构实践分享。',           'STATUS_PUBLISHED', NOW() - INTERVAL '2 day',  NOW() - INTERVAL '2 day',  'https://mastodon.social/@gowind/100001',                 'demo-mstn-1', NULL, 28, 6, 11, 1),
        (1, 'PLATFORM_DEVTO',     5, 148, 'Building a Headless CMS with Go and React 19', 'A deep dive into building GoWind Content Hub with Go 1.26, Kratos, Ent, and React 19.', 'STATUS_PUBLISHED', NOW() - INTERVAL '3 day', NOW() - INTERVAL '3 day', 'https://dev.to/gowind-dev/demo-article-148', 'demo-devto-1', NULL, 67, 14, 22, 1),
        (1, 'PLATFORM_TELEGRAM',  6, 149, NULL, '📢 本周更新摘要：内容日历、重定向管理与暗色主题细节全面升级。',       'STATUS_PUBLISHED', NOW() - INTERVAL '4 day',  NOW() - INTERVAL '4 day',  'https://t.me/gowind_cms_channel/101',                    'demo-tg-1',   NULL, 19, 3, 5,  1),
        (1, 'PLATFORM_WORDPRESS', 7, 151, NULL, '已同步最新技术博客文章至备份站点。',                                 'STATUS_PUBLISHED', NOW() - INTERVAL '6 day',  NOW() - INTERVAL '6 day',  'https://blog.example.com/?p=151',                        'demo-wp-1',   NULL, 11, 2, 1,  1),
        (1, 'PLATFORM_BLUESKY',   3, 153, NULL, '预告：下周分享 A/B 内容实验与表单转化归因的实现思路。',             'STATUS_SCHEDULED', NOW() + INTERVAL '1 day',  NULL, NULL, NULL, NULL, 0, 0, 0, 0),
        (1, 'PLATFORM_TELEGRAM',  6, 146, NULL, '定时推送：GoWind Content Hub 核心特性速览。',                       'STATUS_SCHEDULED', NOW() + INTERVAL '2 day',  NULL, NULL, NULL, NULL, 0, 0, 0, 0),
        (1, 'PLATFORM_MASTODON',  4, 150, NULL, '草稿文案：关于 TipTap 与 ygo 协同编辑踩坑记录。',                   'STATUS_DRAFT',     NULL,                      NULL, NULL, NULL, NULL, 0, 0, 0, 0),
        (1, 'PLATFORM_DEVTO',     5, 152, 'Draft: Collaborative Editing in Go', 'Working draft for upcoming technical post on ygo CRDT.', 'STATUS_DRAFT', NULL, NULL, NULL, NULL, NULL, 0, 0, 0, 0),
        (1, 'PLATFORM_WECHAT_OA', 8, 149, NULL, '公众号同步任务（演示失败态）。',                                     'STATUS_FAILED',    NOW() - INTERVAL '5 hour', NULL, NULL, NULL, '演示错误：公众号 AppSecret 未配置或已失效，请在社交账号中更新凭据', 0, 0, 0, 3)
) AS v(
    tenant_id, platform, account_id, post_id, title, override_text, status,
    publish_time, published_at, external_uri, external_id, error_message,
    likes, replies, reposts, publish_attempts
)
WHERE NOT EXISTS (
    SELECT 1
    FROM social_distributions d
    WHERE d.tenant_id = v.tenant_id
      AND d.account_id = v.account_id
      AND d.post_id = v.post_id
      AND d.platform = v.platform
      AND d.deleted_at IS NULL
);

-- 互动趋势快照演示数据（为 5 条已发布记录生成递增时间序列，幂等：仅在该分发记录无快照时插入）
INSERT INTO social_stats_history (distribution_id, likes, replies, reposts, created_at, updated_at)
SELECT d.id,
       ROUND(d.likes * s.ratio)::bigint,
       ROUND(d.replies * s.ratio)::bigint,
       ROUND(d.reposts * s.ratio)::bigint,
       NOW() - (s.hours_ago || ' hour')::interval,
       NOW() - (s.hours_ago || ' hour')::interval
FROM social_distributions d
CROSS JOIN (
    VALUES
        (24, 0.25),
        (18, 0.42),
        (12, 0.60),
        (6,  0.78),
        (3,  0.90),
        (0,  1.00)
) AS s(hours_ago, ratio)
WHERE d.status = 'STATUS_PUBLISHED'
  AND d.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM social_stats_history h
      WHERE h.distribution_id = d.id
        AND h.deleted_at IS NULL
  );
