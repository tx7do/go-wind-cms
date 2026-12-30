-- Webhook 订阅与投递记录演示数据（幂等：按 tenant_id + url 避免重复插入）
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO webhooks (tenant_id, url, secret, events, enabled, description, created_at, updated_at)
SELECT v.tenant_id, v.url, v.secret, v.events::jsonb, v.enabled, v.description, NOW(), NOW()
FROM (
    VALUES
        (1, 'https://hooks.example.com/cms/posts',      'whsec_demo_posts_001',   '["post.created","post.updated","post.published"]', true,  '文章发布后通知站外搜索索引与缓存刷新服务'),
        (1, 'https://hooks.example.com/cms/pages',      'whsec_demo_pages_002',   '["page.published","page.updated"]',                 true,  '静态页面更新后触发 CDN 预热'),
        (1, 'https://hooks.example.com/cms/all-events', 'whsec_demo_all_003',     '[]',                                                true,  '全量内容事件审计归档（空数组 = 订阅全部）'),
        (1, 'https://hooks.example.com/cms/notify',     'whsec_demo_notify_004',  '["post.published","post.deleted"]',                 true,  '企业协作群机器人发布/删除播报'),
        (1, 'https://legacy.example.com/webhook',       'whsec_demo_legacy_005',  '["post.created"]',                                  false, '旧版回调端点已停用，保留作历史排查')
) AS v(tenant_id, url, secret, events, enabled, description)
WHERE NOT EXISTS (
    SELECT 1
    FROM webhooks w
    WHERE w.tenant_id = v.tenant_id
      AND w.url = v.url
      AND w.deleted_at IS NULL
);

-- 为已创建的演示 Webhook 写入投递记录（幂等：仅在该 webhook 无投递记录时插入）
INSERT INTO webhook_deliveries (tenant_id, webhook_id, event, entity_id, status, http_status, error, duration_ms, created_at, updated_at)
SELECT
    w.tenant_id,
    w.id,
    d.event,
    d.entity_id,
    d.status,
    d.http_status,
    d.error,
    d.duration_ms,
    NOW() - (d.hours_ago || ' hour')::interval,
    NOW() - (d.hours_ago || ' hour')::interval
FROM webhooks w
JOIN (
    VALUES
        ('https://hooks.example.com/cms/posts',      'post.published', 146, 'DELIVERY_STATUS_SUCCESS', 200, '',                                 128, 2),
        ('https://hooks.example.com/cms/posts',      'post.updated',   147, 'DELIVERY_STATUS_SUCCESS', 200, '',                                 95,  6),
        ('https://hooks.example.com/cms/posts',      'post.created',   153, 'DELIVERY_STATUS_SUCCESS', 202, '',                                 142, 14),
        ('https://hooks.example.com/cms/pages',      'page.published', 48,  'DELIVERY_STATUS_SUCCESS', 200, '',                                 83,  4),
        ('https://hooks.example.com/cms/pages',      'page.updated',   49,  'DELIVERY_STATUS_FAILED',  502, 'upstream gateway timeout (502)',   3004, 18),
        ('https://hooks.example.com/cms/all-events', 'post.published', 146, 'DELIVERY_STATUS_SUCCESS', 200, '',                                 64,  2),
        ('https://hooks.example.com/cms/all-events', 'page.published', 48,  'DELIVERY_STATUS_SUCCESS', 200, '',                                 71,  4),
        ('https://hooks.example.com/cms/notify',     'post.published', 148, 'DELIVERY_STATUS_SUCCESS', 200, '',                                 112, 8),
        ('https://hooks.example.com/cms/notify',     'post.deleted',   140, 'DELIVERY_STATUS_SUCCESS', 200, '',                                 104, 24),
        ('https://legacy.example.com/webhook',       'post.created',   146, 'DELIVERY_STATUS_FAILED',  0,   'connection refused: host offline', 5012, 36)
) AS d(url, event, entity_id, status, http_status, error, duration_ms, hours_ago)
  ON d.url = w.url
WHERE w.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM webhook_deliveries wd
      WHERE wd.webhook_id = w.id
        AND wd.deleted_at IS NULL
  );
