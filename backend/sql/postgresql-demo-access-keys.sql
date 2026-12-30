-- OpenAPI 凭证（AK/SK）演示数据（幂等：按 access_key 唯一索引避免重复插入）
-- 说明：secret_hash 为 SHA-256 演示占位摘要（非真实可用密钥），如需真实调用请在管理页点「重置密钥」或新建。
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO sys_access_keys (
    tenant_id, name, access_key, secret_hash, status, expires_at, last_used_at, created_at, updated_at
)
SELECT
    v.tenant_id, v.name, v.access_key, v.secret_hash, v.status, v.expires_at, v.last_used_at, NOW(), NOW()
FROM (
    VALUES
        (1, 'CI/CD 自动化发布凭证', 'ak_demo_cicd_publish_001',   'e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855', 'ON',  NOW() + INTERVAL '180 day', NOW() - INTERVAL '2 hour'),
        (1, 'BI 数据看板同步凭证', 'ak_demo_bi_sync_002',        '2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824', 'ON',  NOW() - INTERVAL '7 day',   NOW() - INTERVAL '10 day'),
        (1, '历史迁移脚本（停用）', 'ak_demo_legacy_migrate_003', '486ea46224d1bb4fb680f34f7c9ad96a8f24ec88be73ea8e5a6c65260e9cb8a7', 'OFF', NULL,                       NOW() - INTERVAL '45 day')
) AS v(tenant_id, name, access_key, secret_hash, status, expires_at, last_used_at)
WHERE NOT EXISTS (
    SELECT 1
    FROM sys_access_keys k
    WHERE k.access_key = v.access_key
);
