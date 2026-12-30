-- ============================================================================
-- postgresql-demo-testdata-fill.sql
-- 空表测试数据补齐脚本（2026-12-30）
--
-- 用途：为 23 张 CMS 在用但为空的表补造演示数据。**仅在对应表为空时执行一次**，
-- 脚本用显式 ID 插入、非幂等，重复执行会撞主键。
--
-- 数据口径（引用既有父表数据，勿改 ID）：
--   用户   user 1=admin(t0)  2=tenant_admin(t1)  6..14=SSO e2e 用户(t0)
--   文章   post 146..153（t1，其中 150/152 为草稿）
--   页面   page 48..56（t1）
--   评论   comment 1..17（t1，挂在 post 146/147/148）
--   媒体   media_asset 62..68（t0，file_id 10001..10007）
--   模型   content_model 2..4（t0），field_definition 2..10
--   租户   tenant 1=演示租户  2=e2e-plan-tenant
--   角色   role 1=platform:admin(t0)  2=template:tenant:manager(t1)  3=tenant:user(t1)
--   组织   org_unit 1..15（t1），position 1..20（t1）
--   AI     provider 1=Mock本地模型，knowledge_base 1=CMS 产品知识库(t0)
-- ============================================================================

BEGIN;

SET LOCAL search_path = public, pg_catalog;

-- ----------------------------
-- 1. post_likes 文章点赞（唯一键 tenant+user+post）
-- ----------------------------
INSERT INTO public.post_likes (id, created_at, updated_at, tenant_id, user_id, post_id) VALUES
    (1, now() - interval '9 days', now() - interval '9 days', 1, 1, 146),
    (2, now() - interval '8 days', now() - interval '8 days', 1, 2, 146),
    (3, now() - interval '7 days', now() - interval '7 days', 1, 6, 147),
    (4, now() - interval '6 days', now() - interval '6 days', 1, 7, 147),
    (5, now() - interval '5 days', now() - interval '5 days', 1, 8, 148),
    (6, now() - interval '4 days', now() - interval '4 days', 1, 9, 151),
    (7, now() - interval '3 days', now() - interval '3 days', 1, 10, 153),
    (8, now() - interval '2 days', now() - interval '2 days', 1, 11, 146)
;
SELECT setval('public.post_likes_id_seq', (SELECT MAX(id) FROM public.post_likes));

-- ----------------------------
-- 2. comment_likes 评论点赞（唯一键 tenant+user+comment）
-- ----------------------------
INSERT INTO public.comment_likes (id, created_at, updated_at, tenant_id, user_id, comment_id) VALUES
    (1, now() - interval '8 days', now() - interval '8 days', 1, 1, 1),
    (2, now() - interval '7 days', now() - interval '7 days', 1, 2, 1),
    (3, now() - interval '6 days', now() - interval '6 days', 1, 6, 2),
    (4, now() - interval '5 days', now() - interval '5 days', 1, 7, 3),
    (5, now() - interval '4 days', now() - interval '4 days', 1, 8, 11),
    (6, now() - interval '3 days', now() - interval '3 days', 1, 9, 12)
;
SELECT setval('public.comment_likes_id_seq', (SELECT MAX(id) FROM public.comment_likes));

-- ----------------------------
-- 3. post_watches 文章追更/收藏（唯一键 tenant+user+post）
-- ----------------------------
INSERT INTO public.post_watches (id, created_at, updated_at, tenant_id, user_id, post_id) VALUES
    (1, now() - interval '10 days', now() - interval '10 days', 1, 2, 146),
    (2, now() - interval '9 days', now() - interval '9 days', 1, 6, 147),
    (3, now() - interval '7 days', now() - interval '7 days', 1, 7, 153),
    (4, now() - interval '5 days', now() - interval '5 days', 1, 8, 146),
    (5, now() - interval '3 days', now() - interval '3 days', 1, 9, 151)
;
SELECT setval('public.post_watches_id_seq', (SELECT MAX(id) FROM public.post_watches));

-- ----------------------------
-- 4. media_variants 媒体变体（唯一键 media+file）
-- variant_name 三档：1=thumbnail 2=medium 3=large（与预生成 -thumbnail/-medium/-large 对应）
-- 变体派生文件引用 files 表既有行（e2e-transform 系列小图），演示口径
-- ----------------------------
INSERT INTO public.media_variants (id, created_at, tenant_id, media_id, file_id, variant_name) VALUES
    (1, now() - interval '20 days', 0, 62, 20, 1),
    (2, now() - interval '20 days', 0, 62, 21, 2),
    (3, now() - interval '20 days', 0, 62, 22, 3),
    (4, now() - interval '19 days', 0, 63, 23, 1),
    (5, now() - interval '19 days', 0, 63, 24, 2),
    (6, now() - interval '18 days', 0, 64, 25, 1),
    (7, now() - interval '18 days', 0, 64, 26, 2)
;
SELECT setval('public.media_variants_id_seq', (SELECT MAX(id) FROM public.media_variants));

-- ----------------------------
-- 5. content_references 内容引用边（唯一键 source三元组+target对+field）
-- 源 post/page（t1）→ 目标 media_asset；field=body 正文内嵌 / thumbnail 缩略图字段
-- ----------------------------
INSERT INTO public.content_references
    (id, created_at, updated_at, created_by, tenant_id, source_type, source_id, target_type, target_id, field) VALUES
    (1, now() - interval '12 days', now() - interval '12 days', 2, 1, 'post', 146, 'media_asset', 62, 'thumbnail'),
    (2, now() - interval '12 days', now() - interval '12 days', 2, 1, 'post', 146, 'media_asset', 63, 'body'),
    (3, now() - interval '11 days', now() - interval '11 days', 2, 1, 'post', 147, 'media_asset', 64, 'thumbnail'),
    (4, now() - interval '11 days', now() - interval '11 days', 2, 1, 'post', 147, 'media_asset', 65, 'body'),
    (5, now() - interval '10 days', now() - interval '10 days', 2, 1, 'post', 148, 'media_asset', 66, 'body'),
    (6, now() - interval '9 days', now() - interval '9 days', 2, 1, 'post', 151, 'media_asset', 67, 'body'),
    (7, now() - interval '8 days', now() - interval '8 days', 2, 1, 'post', 153, 'media_asset', 68, 'thumbnail'),
    (8, now() - interval '15 days', now() - interval '15 days', 2, 1, 'page', 48, 'media_asset', 62, 'body'),
    (9, now() - interval '14 days', now() - interval '14 days', 2, 1, 'page', 49, 'media_asset', 63, 'body')
;
SELECT setval('public.content_references_id_seq', (SELECT MAX(id) FROM public.content_references));

-- ----------------------------
-- 6. content_model_translations 内容模型多语言（唯一键 model+language）
-- ----------------------------
INSERT INTO public.content_model_translations
    (id, created_at, updated_at, created_by, content_model_id, language_code, name, description) VALUES
    (1, now() - interval '30 days', now() - interval '30 days', 1, 2, 'zh-CN', '产品展示模型', '用于产品类文章的结构化字段：价格、规格、封面'),
    (2, now() - interval '30 days', now() - interval '30 days', 1, 2, 'en-US', 'Product Model', 'Structured fields for product posts: price, spec, cover'),
    (3, now() - interval '30 days', now() - interval '30 days', 1, 3, 'zh-CN', '案例分析模型', '用于客户案例与解决方案文章'),
    (4, now() - interval '30 days', now() - interval '30 days', 1, 3, 'en-US', 'Case Study Model', 'Structured fields for case study posts'),
    (5, now() - interval '29 days', now() - interval '29 days', 1, 4, 'zh-CN', '新闻资讯模型', '用于新闻公告类文章：价格字段复用为发布时间戳占位'),
    (6, now() - interval '29 days', now() - interval '29 days', 1, 4, 'en-US', 'News Model', 'Structured fields for news and announcement posts')
;
SELECT setval('public.content_model_translations_id_seq', (SELECT MAX(id) FROM public.content_model_translations));

-- ----------------------------
-- 7. field_definition_translations 字段多语言（唯一键 field+language）
-- 覆盖模型字段 2..10（price/spec/cover × 模型 2..4）
-- ----------------------------
INSERT INTO public.field_definition_translations
    (id, created_at, updated_at, created_by, field_definition_id, language_code, label, description, placeholder) VALUES
    (1, now() - interval '30 days', now() - interval '30 days', 1, 2, 'zh-CN', '价格', '产品售价（元）', '请输入价格'),
    (2, now() - interval '30 days', now() - interval '30 days', 1, 2, 'en-US', 'Price', 'Product price (CNY)', 'Enter price'),
    (3, now() - interval '30 days', now() - interval '30 days', 1, 3, 'zh-CN', '规格说明', '产品详细规格（富文本）', NULL),
    (4, now() - interval '30 days', now() - interval '30 days', 1, 3, 'en-US', 'Specification', 'Detailed product specification (rich text)', NULL),
    (5, now() - interval '30 days', now() - interval '30 days', 1, 4, 'zh-CN', '封面图', '产品主图', NULL),
    (6, now() - interval '30 days', now() - interval '30 days', 1, 4, 'en-US', 'Cover', 'Product cover image', NULL),
    (7, now() - interval '30 days', now() - interval '30 days', 1, 5, 'zh-CN', '价格', '案例项目金额（元）', '请输入金额'),
    (8, now() - interval '30 days', now() - interval '30 days', 1, 5, 'en-US', 'Price', 'Case project budget (CNY)', 'Enter amount'),
    (9, now() - interval '30 days', now() - interval '30 days', 1, 6, 'zh-CN', '方案详情', '解决方案技术细节（富文本）', NULL),
    (10, now() - interval '30 days', now() - interval '30 days', 1, 6, 'en-US', 'Solution Detail', 'Technical details of the solution (rich text)', NULL),
    (11, now() - interval '30 days', now() - interval '30 days', 1, 7, 'zh-CN', '案例配图', '客户现场图片', NULL),
    (12, now() - interval '30 days', now() - interval '30 days', 1, 7, 'en-US', 'Case Image', 'On-site customer photo', NULL),
    (13, now() - interval '30 days', now() - interval '30 days', 1, 8, 'zh-CN', '发布标记', '新闻发布标记位', NULL),
    (14, now() - interval '30 days', now() - interval '30 days', 1, 8, 'en-US', 'Publish Marker', 'News publish marker', NULL),
    (15, now() - interval '30 days', now() - interval '30 days', 1, 9, 'zh-CN', '资讯详情', '新闻正文补充内容（富文本）', NULL),
    (16, now() - interval '30 days', now() - interval '30 days', 1, 9, 'en-US', 'News Detail', 'Supplementary news content (rich text)', NULL),
    (17, now() - interval '30 days', now() - interval '30 days', 1, 10, 'zh-CN', '资讯封面', '新闻封面图', NULL),
    (18, now() - interval '30 days', now() - interval '30 days', 1, 10, 'en-US', 'News Cover', 'News cover image', NULL)
;
SELECT setval('public.field_definition_translations_id_seq', (SELECT MAX(id) FROM public.field_definition_translations));

-- ----------------------------
-- 8. page_versions 页面历史版本（内容为页面 DTO 的 protojson 快照，仿 post_versions 口径）
-- ----------------------------
INSERT INTO public.page_versions
    (id, created_at, updated_at, created_by, tenant_id, page_id, version_number, content, comment) VALUES
    (1, now() - interval '16 days', now() - interval '16 days', 2, 1, 48, 1,
     '{"id":"48","tenantId":"1","status":"PAGE_STATUS_PUBLISHED","slug":"home","title":"风行内容中台 - 高性能Go语言多站点多租户 Headless CMS","publishedAt":"2026-11-02T00:00:00Z"}',
     '初始发布'),
    (2, now() - interval '10 days', now() - interval '10 days', 2, 1, 48, 2,
     '{"id":"48","tenantId":"1","status":"PAGE_STATUS_PUBLISHED","slug":"home","title":"风行内容中台 - 高性能Go语言多站点多租户 Headless CMS（新版首页）","publishedAt":"2026-12-08T00:00:00Z"}',
     '首页文案改版：突出多租户能力'),
    (3, now() - interval '15 days', now() - interval '15 days', 2, 1, 49, 1,
     '{"id":"49","tenantId":"1","status":"PAGE_STATUS_PUBLISHED","slug":"about","title":"关于我们 - 风行内容中台"}',
     '初始发布'),
    (4, now() - interval '14 days', now() - interval '14 days', 2, 1, 50, 1,
     '{"id":"50","tenantId":"1","status":"PAGE_STATUS_PUBLISHED","slug":"docs","title":"产品文档 - 风行内容中台"}',
     '初始发布')
;
SELECT setval('public.page_versions_id_seq', (SELECT MAX(id) FROM public.page_versions));

-- ----------------------------
-- 9. email_providers 邮件出站配置（SMTP 可视化配置优先于 env）
-- ----------------------------
INSERT INTO public.email_providers
    (id, created_at, updated_at, created_by, tenant_id, name, host, port, username, password, "from", tls_mode, enabled, description) VALUES
    (1, now() - interval '25 days', now() - interval '25 days', 1, 0, '本地开发 SMTP', '127.0.0.1', 1025, 'dev', 'dev-password', 'noreply@gowind.local', 'NONE', true, '本地开发联调用的假 SMTP（配合 MailHog/smtp4dev 使用）'),
    (2, now() - interval '25 days', now() - interval '25 days', 1, 0, '企业邮箱示例（未启用）', 'smtp.exmail.example.com', 465, 'cms@example.com', 'change-me', 'cms@example.com', 'SSL', false, '生产示例配置，启用前先改密码')
;
SELECT setval('public.email_providers_id_seq', (SELECT MAX(id) FROM public.email_providers));

-- ----------------------------
-- 10. email_templates 邮件模板（占位符 {{var}}，与 notification_template 同款渲染）
-- ----------------------------
INSERT INTO public.email_templates
    (id, created_at, updated_at, created_by, tenant_id, code, name, subject, body_html, enabled, description) VALUES
    (1, now() - interval '24 days', now() - interval '24 days', 1, 0, 'verification_code', '邮箱验证码',
     '【风行内容中台】你的验证码是 {{code}}',
     '<p>你好，</p><p>你正在进行邮箱验证，验证码为：<b style="font-size:20px;">{{code}}</b>，10 分钟内有效。</p><p>如非本人操作请忽略本邮件。</p>',
     true, '注册/换绑邮箱验证码邮件'),
    (2, now() - interval '24 days', now() - interval '24 days', 1, 0, 'password_reset', '找回密码',
     '【风行内容中台】重置密码链接',
     '<p>你好，</p><p>请点击以下链接重置密码（30 分钟内有效）：<a href="{{reset_url}}">{{reset_url}}</a></p><p>如非本人操作请忽略本邮件。</p>',
     true, '忘记密码重置链接邮件'),
    (3, now() - interval '23 days', now() - interval '23 days', 1, 0, 'post_published_notice', '文章发布通知',
     '【风行内容中台】新文章发布：{{post_title}}',
     '<p>文章《{{post_title}}》已由 {{author}} 发布。</p><p><a href="{{post_url}}">点击查看</a></p>',
     true, '订阅者的文章发布通知邮件')
;
SELECT setval('public.email_templates_id_seq', (SELECT MAX(id) FROM public.email_templates));

-- ----------------------------
-- 11. notification_templates 通知模板（code 唯一；占位符 {{var}})
-- ----------------------------
INSERT INTO public.notification_templates
    (id, created_at, updated_at, created_by, is_enabled, remark, name, code, title_template, content_template) VALUES
    (1, now() - interval '22 days', now() - interval '22 days', 1, true, '监控告警站内信模板', '监控告警通知', 'monitor_alert',
     '【告警】{{rule_name}}',
     '指标 {{metric}} 当前值 {{value}}（阈值 {{threshold}}），请及时处理。'),
    (2, now() - interval '22 days', now() - interval '22 days', 1, true, '文章发布站内信模板', '文章发布通知', 'post_published',
     '新文章发布：{{post_title}}',
     '作者 {{author}} 发布了文章《{{post_title}}》，快去看看吧。'),
    (3, now() - interval '21 days', now() - interval '21 days', 1, true, '租户配额水位告警模板', '配额用量告警', 'quota_exceeded',
     '配额用量达到 {{usage}}/{{limit}}',
     '租户的 {{quota_type}} 配额用量已达 {{usage}}/{{limit}}（水位 {{percent}}%），请关注。')
;
SELECT setval('public.notification_templates_id_seq', (SELECT MAX(id) FROM public.notification_templates));

-- ----------------------------
-- 12. monitor_alert_rules 监控告警规则
-- metric 枚举 GO_GOROUTINES/GO_MEM_ALLOC_MB/DB_OPEN_CONNECTIONS/DB_PING_FAIL/REDIS_DB_SIZE
-- op 枚举 GE/LE；channel 枚举 EMAIL/WEBHOOK；target=邮箱或回调 URL
-- ----------------------------
INSERT INTO public.monitor_alert_rules
    (id, created_at, updated_at, created_by, remark, name, metric, op, threshold, cooldown_minutes, channel, target, is_enabled, last_firing) VALUES
    (1, now() - interval '20 days', now() - interval '20 days', 1, 'goroutine 数量异常增长时告警到运维群机器人', 'Go 协程数告警', 'GO_GOROUTINES', 'GE', 1000, 30, 'WEBHOOK', 'http://127.0.0.1:9501/alerts/goroutines', true, false),
    (2, now() - interval '20 days', now() - interval '20 days', 1, '数据库探活失败立即邮件告警（DB_PING_FAIL 忽略阈值列）', '数据库探活失败', 'DB_PING_FAIL', NULL, NULL, 10, 'EMAIL', 'ops@example.com', true, false),
    (3, now() - interval '19 days', now() - interval '19 days', 1, 'Redis 键数量过大时提醒（演示阈值按 keyspace size 口径）', 'Redis 容量告警', 'REDIS_DB_SIZE', 'GE', 100000, 60, 'EMAIL', 'ops@example.com', true, false)
;
SELECT setval('public.monitor_alert_rules_id_seq', (SELECT MAX(id) FROM public.monitor_alert_rules));

-- ----------------------------
-- 13. sys_ai_agent_apps AI Agent 编排应用（graph 为画布 DSL JSON）
-- 形状对齐 ai_agent 静态校验：唯一 start / ≥1 end / 边引用有效 / condition 双分支 / 全节点可达
-- ----------------------------
INSERT INTO public.sys_ai_agent_apps
    (id, created_at, updated_at, created_by, tenant_id, name, description, graph, enabled) VALUES
    (1, now() - interval '18 days', now() - interval '18 days', 1, 0, '内容摘要助手',
     '输入主题与语言，由 LLM 生成一段文章摘要（演示线性图）',
     '{"nodes":[{"id":"start","type":"start","position":{"x":280,"y":60},"data":{"inputVars":[{"name":"topic","required":true},{"name":"language","required":false}]}},{"id":"llm1","type":"llm","position":{"x":280,"y":190},"data":{"providerId":1,"systemPrompt":"你是内容中台的摘要助手，输出 100 字以内的摘要。","userPrompt":"请用 {{start.language}} 为主题《{{start.topic}}》写一段文章摘要。"}},{"id":"end","type":"end","position":{"x":280,"y":320},"data":{"output":"{{llm1.output}}"}}],"edges":[{"source":"start","target":"llm1"},{"source":"llm1","target":"end"}]}',
     true),
    (2, now() - interval '17 days', now() - interval '17 days', 1, 0, '知识库问答（带条件分支）',
     '检索 CMS 产品知识库，命中则基于上下文回答，未命中回退通用提示（演示 knowledge+condition）',
     '{"nodes":[{"id":"start","type":"start","position":{"x":300,"y":60},"data":{"inputVars":[{"name":"q","required":true}]}},{"id":"kb1","type":"knowledge","position":{"x":300,"y":180},"data":{"baseId":1,"topK":3,"query":"{{start.q}}"}},{"id":"cond","type":"condition","position":{"x":300,"y":300},"data":{"expression":"kb1.hits > 0"}},{"id":"llm2","type":"llm","position":{"x":440,"y":430},"data":{"providerId":1,"systemPrompt":"你是 GoWind Content Hub 的产品支持助手，仅依据给定上下文回答。","userPrompt":"上下文：{{kb1.context}}\n\n问题：{{start.q}}"}},{"id":"end_hit","type":"end","position":{"x":440,"y":560},"data":{"output":"{{llm2.output}}"}},{"id":"end_miss","type":"end","position":{"x":160,"y":430},"data":{"output":"知识库暂未收录该问题，请联系管理员补充文档。"}}],"edges":[{"source":"start","target":"kb1"},{"source":"kb1","target":"cond"},{"source":"cond","target":"llm2","branch":"true"},{"source":"cond","target":"end_miss","branch":"false"},{"source":"llm2","target":"end_hit"}]}',
     true)
;
SELECT setval('public.sys_ai_agent_apps_id_seq', (SELECT MAX(id) FROM public.sys_ai_agent_apps));

-- ----------------------------
-- 14. sys_memberships 租户成员主档（唯一键 tenant+user）
-- ----------------------------
INSERT INTO public.sys_memberships
    (id, created_at, updated_at, created_by, tenant_id, remark, user_id, org_unit_id, position_id, role_id,
     is_primary, start_at, assigned_at, assigned_by, joined_at, status) VALUES
    (1, now() - interval '60 days', now() - interval '60 days', 1, 1, '演示租户管理员', 2, 1, 1, 2,
     true, now() - interval '60 days', now() - interval '60 days', 1, now() - interval '60 days', 'ACTIVE'),
    (2, now() - interval '60 days', now() - interval '60 days', 1, 0, '平台超级管理员', 1, NULL, NULL, 1,
     true, now() - interval '60 days', now() - interval '60 days', 1, now() - interval '60 days', 'ACTIVE')
;
SELECT setval('public.sys_memberships_id_seq', (SELECT MAX(id) FROM public.sys_memberships));

-- ----------------------------
-- 15. sys_membership_positions 成员-职位（唯一键 tenant+membership+position）
-- ----------------------------
INSERT INTO public.sys_membership_positions
    (id, created_at, updated_at, created_by, tenant_id, remark, membership_id, position_id, is_primary,
     start_at, assigned_at, assigned_by, status) VALUES
    (1, now() - interval '60 days', now() - interval '60 days', 1, 1, '主职：技术总监', 1, 1, true,
     now() - interval '60 days', now() - interval '60 days', 1, 'ACTIVE'),
    (2, now() - interval '55 days', now() - interval '55 days', 1, 1, '兼任：前端负责人', 1, 3, false,
     now() - interval '55 days', now() - interval '55 days', 1, 'ACTIVE')
;
SELECT setval('public.sys_membership_positions_id_seq', (SELECT MAX(id) FROM public.sys_membership_positions));

-- ----------------------------
-- 16. sys_membership_roles 成员-角色（唯一键 tenant+membership+role）
-- ----------------------------
INSERT INTO public.sys_membership_roles
    (id, created_at, updated_at, created_by, tenant_id, membership_id, role_id, is_primary,
     start_at, assigned_at, assigned_by, status) VALUES
    (1, now() - interval '60 days', now() - interval '60 days', 1, 1, 1, 2, true,
     now() - interval '60 days', now() - interval '60 days', 1, 'ACTIVE'),
    (2, now() - interval '60 days', now() - interval '60 days', 1, 0, 2, 1, true,
     now() - interval '60 days', now() - interval '60 days', 1, 'ACTIVE')
;
SELECT setval('public.sys_membership_roles_id_seq', (SELECT MAX(id) FROM public.sys_membership_roles));

-- ----------------------------
-- 17. sys_membership_org_units 成员-组织（唯一键 tenant+membership+org+pos+role；每成员唯一 primary）
-- ----------------------------
INSERT INTO public.sys_membership_org_units
    (id, created_at, updated_at, created_by, tenant_id, remark, membership_id, org_unit_id, position_id, role_id,
     start_at, assigned_at, assigned_by, is_primary, status) VALUES
    (1, now() - interval '60 days', now() - interval '60 days', 1, 1, '总部技术总监岗', 1, 1, 1, 2,
     now() - interval '60 days', now() - interval '60 days', 1, true, 'ACTIVE'),
    (2, now() - interval '55 days', now() - interval '55 days', 1, 1, '技术部前端负责人（兼任）', 1, 2, 3, 2,
     now() - interval '55 days', now() - interval '55 days', 1, false, 'ACTIVE')
;
SELECT setval('public.sys_membership_org_units_id_seq', (SELECT MAX(id) FROM public.sys_membership_org_units));

-- ----------------------------
-- 18. sys_user_org_units 用户-组织（唯一键 tenant+user+org+position；每用户唯一 primary）
-- ----------------------------
INSERT INTO public.sys_user_org_units
    (id, created_at, updated_at, created_by, tenant_id, remark, user_id, org_unit_id, position_id,
     start_at, assigned_at, assigned_by, is_primary, status) VALUES
    (1, now() - interval '60 days', now() - interval '60 days', 1, 1, '租户管理员挂集团总部', 2, 1, 1,
     now() - interval '60 days', now() - interval '60 days', 1, true, 'ACTIVE'),
    (2, now() - interval '55 days', now() - interval '55 days', 1, 1, '兼任技术部前端负责人', 2, 2, 3,
     now() - interval '55 days', now() - interval '55 days', 1, false, 'ACTIVE')
;
SELECT setval('public.sys_user_org_units_id_seq', (SELECT MAX(id) FROM public.sys_user_org_units));

-- ----------------------------
-- 19. sys_user_positions 用户-职位（唯一键 tenant+user+position）
-- ----------------------------
INSERT INTO public.sys_user_positions
    (id, created_at, updated_at, created_by, tenant_id, remark, user_id, position_id, is_primary,
     start_at, assigned_at, assigned_by, status) VALUES
    (1, now() - interval '60 days', now() - interval '60 days', 1, 1, '技术总监（主职）', 2, 1, true,
     now() - interval '60 days', now() - interval '60 days', 1, 'ACTIVE'),
    (2, now() - interval '55 days', now() - interval '55 days', 1, 1, '前端负责人（兼任）', 2, 3, false,
     now() - interval '55 days', now() - interval '55 days', 1, 'ACTIVE')
;
SELECT setval('public.sys_user_positions_id_seq', (SELECT MAX(id) FROM public.sys_user_positions));

-- ----------------------------
-- 20. sys_user_mfa_factors 用户 MFA 因子（唯一键 tenant+user+method）
-- secret_hash 为演示占位（真实启用走 TOTP 绑定流程生成）
-- ----------------------------
INSERT INTO public.sys_user_mfa_factors
    (id, created_at, updated_at, tenant_id, user_id, method, secret_hash, display_name, status, last_used_at) VALUES
    (1, now() - interval '40 days', now() - interval '2 days', 0, 1, 'TOTP', 'demo-totp-secret-admin', '管理员 iPhone Authenticator', 'ENABLED', now() - interval '2 days'),
    (2, now() - interval '38 days', now() - interval '5 days', 1, 2, 'TOTP', 'demo-totp-secret-tenant-admin', '租户管理员小米手环', 'ENABLED', now() - interval '5 days')
;
SELECT setval('public.sys_user_mfa_factors_id_seq', (SELECT MAX(id) FROM public.sys_user_mfa_factors));

-- ----------------------------
-- 21. role_field_permissions 角色字段级权限（唯一键 role+resource+field）
-- resource 为实体 PascalCase 名；tenant:user 角色隐藏敏感字段
-- ----------------------------
INSERT INTO public.role_field_permissions
    (id, created_at, updated_at, created_by, role_id, resource, field_name) VALUES
    (1, now() - interval '35 days', now() - interval '35 days', 1, 3, 'Post', 'price'),
    (2, now() - interval '35 days', now() - interval '35 days', 1, 3, 'Post', 'spec'),
    (3, now() - interval '35 days', now() - interval '35 days', 1, 3, 'User', 'email'),
    (4, now() - interval '35 days', now() - interval '35 days', 1, 3, 'User', 'phone')
;
SELECT setval('public.role_field_permissions_id_seq', (SELECT MAX(id) FROM public.role_field_permissions));

-- ----------------------------
-- 22. sys_permission_policies 权限策略（definition 动态 JSON；引擎现为 noop，策略仅存档展示）
-- ----------------------------
INSERT INTO public.sys_permission_policies
    (id, created_at, updated_at, created_by, status, tenant_id, permission_id, policy_engine, definition, version, eval_order, cache_ttl) VALUES
    (1, now() - interval '30 days', now() - interval '30 days', 1, 'ON', 0, 209, 'CASBIN',
     '{"model":"rbac","effect":"allow","description":"post:view 仅限同租户","rule":"subject.tenant_id == resource.tenant_id"}',
     1, 0, 300),
    (2, now() - interval '30 days', now() - interval '30 days', 1, 'ON', 1, 177, 'CASBIN',
     '{"model":"rbac","effect":"allow","description":"post:edit 限本租户且非已发布终态","rule":"subject.tenant_id == resource.tenant_id && resource.status != PUBLISHED"}',
     1, 1, 300)
;
SELECT setval('public.sys_permission_policies_id_seq', (SELECT MAX(id) FROM public.sys_permission_policies));

-- ----------------------------
-- 23. sys_quota_plans 配额套餐模板（name 唯一；items=[{quotaType,limit}]）
-- quotaType 复用 TenantQuota 枚举：USER_LIMIT/STORAGE/API_CALL
-- ----------------------------
INSERT INTO public.sys_quota_plans
    (id, created_at, updated_at, tenant_id, name, description, items) VALUES
    (1, now() - interval '28 days', now() - interval '28 days', 0, '标准版',
     '中小团队标准配额：20 用户 / 10GB 存储 / 每月 10 万次 API',
     '[{"quotaType":"USER_LIMIT","limit":20},{"quotaType":"STORAGE","limit":10737418240},{"quotaType":"API_CALL","limit":100000}]'),
    (2, now() - interval '28 days', now() - interval '28 days', 0, '旗舰版',
     '大型组织旗舰配额：200 用户 / 100GB 存储 / 每月 200 万次 API',
     '[{"quotaType":"USER_LIMIT","limit":200},{"quotaType":"STORAGE","limit":107374182400},{"quotaType":"API_CALL","limit":2000000}]')
;
SELECT setval('public.sys_quota_plans_id_seq', (SELECT MAX(id) FROM public.sys_quota_plans));

COMMIT;
