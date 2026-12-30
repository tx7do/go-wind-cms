-- 搜索同义词演示数据（幂等：按 term 唯一索引避免重复插入）
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO sys_search_synonyms (tenant_id, term, synonyms, enabled, created_at, updated_at)
SELECT v.tenant_id, v.term, v.synonyms, v.enabled, NOW(), NOW()
FROM (
    VALUES
        (1, 'CMS',       '["内容管理系统","内容中台","无头CMS","Headless CMS"]', true),
        (1, 'AI',        '["人工智能","大模型","LLM","智能助手"]',               true),
        (1, '权限',      '["鉴权","RBAC","访问控制","角色权限"]',               true),
        (1, '部署',      '["上线","发布","Docker","容器化"]',                   true),
        (1, 'SEO',       '["搜索引擎优化","站点地图","sitemap","重定向"]',       true),
        (1, '前端',      '["React","Vue","Next.js","Nuxt","Flutter"]',          true),
        (1, '后端',      '["Go","Golang","Kratos","Ent","API"]',                true),
        (1, '备份',      '["恢复","归档","快照","容灾"]',                       true)
) AS v(tenant_id, term, synonyms, enabled)
WHERE NOT EXISTS (
    SELECT 1
    FROM sys_search_synonyms s
    WHERE s.term = v.term
);
