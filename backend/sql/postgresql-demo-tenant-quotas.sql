-- 租户配额演示数据（幂等：按 tenant_id + quota_type 唯一索引避免重复插入）
-- 依赖：sys_tenants (id = 1 演示租户)
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO sys_tenant_quotas (tenant_id, quota_type, quota_value, created_at, updated_at)
SELECT v.tenant_id, v.quota_type, v.quota_value, NOW(), NOW()
FROM (
    VALUES
        (1, 'USER_LIMIT', 50::bigint),
        (1, 'STORAGE',    10737418240::bigint), -- 10 GB
        (1, 'API_CALL',   100000::bigint),
        (1, 'AI_TOKENS',  2000000::bigint)
) AS v(tenant_id, quota_type, quota_value)
WHERE EXISTS (SELECT 1 FROM sys_tenants t WHERE t.id = v.tenant_id)
  AND NOT EXISTS (
      SELECT 1
      FROM sys_tenant_quotas q
      WHERE q.tenant_id = v.tenant_id
        AND q.quota_type = v.quota_type
        AND q.deleted_at IS NULL
  );
