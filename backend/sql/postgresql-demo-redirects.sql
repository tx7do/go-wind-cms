-- URL 重定向演示数据（幂等：按 tenant_id + from_path 避免重复插入）
-- 适用数据库：PostgreSQL (gwc)

INSERT INTO redirects (tenant_id, from_path, to_url, status_code, enabled, description, created_at, updated_at)
SELECT v.tenant_id, v.from_path, v.to_url, v.status_code, v.enabled, v.description, NOW(), NOW()
FROM (
    VALUES
        (1, '/old-blog',           '/posts',                                  301, true,  '旧版博客入口永久迁移至文章列表'),
        (1, '/blog/index.html',    '/posts',                                  301, true,  '静态博客首页兼容跳转'),
        (1, '/docs/v1',            '/docs',                                   301, true,  'v1 文档路径合并至新版文档中心'),
        (1, '/guide/quickstart',   '/quick-start',                            301, true,  '历史快速上手链接 SEO 迁移'),
        (1, '/about-us',           '/about',                                  301, true,  '旧版关于我们页面别名跳转'),
        (1, '/promo',              '/campaigns/spring-2026',                  302, true,  '2026 春季活动短链（临时跳转）'),
        (1, '/download',           'https://github.com/tx7do/go-wind-cms',    302, true,  '下载短链临时跳转至 GitHub 仓库'),
        (1, '/legacy-api/submit',  '/app/v1/form-submissions',                307, true,  '保留 HTTP 方法的临时表单接口跳转'),
        (1, '/v2/home',            '/',                                       308, true,  '保留 HTTP 方法的永久首页迁移'),
        (1, '/winter-sale-2025',   '/campaigns/winter-2025',                  302, false, '2025 冬季活动已下线，规则暂存禁用')
) AS v(tenant_id, from_path, to_url, status_code, enabled, description)
WHERE NOT EXISTS (
    SELECT 1
    FROM redirects r
    WHERE r.tenant_id = v.tenant_id
      AND r.from_path = v.from_path
      AND r.deleted_at IS NULL
);
