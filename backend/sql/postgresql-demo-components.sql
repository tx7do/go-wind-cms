-- ============================================================
-- GoWind Content Hub — 组件定义（Components）演示数据 (PostgreSQL)
-- 表：component_definitions + field_definitions (component_id 外键)
-- 幂等可重跑：使用 ON CONFLICT DO NOTHING
-- ============================================================

BEGIN;

INSERT INTO component_definitions (tenant_id, code, name, description, created_at, updated_at)
VALUES
  (0, 'seo_meta',     'SEO 元信息',   '通用 SEO 配置组件，用于页面/文章的搜索引擎与社交分享信息', NOW(), NOW()),
  (0, 'hero_banner',  '首屏横幅',     '落地页与首页顶部 Hero 展示区（标题、副标题、背景图与 CTA 按钮）', NOW(), NOW()),
  (0, 'cta_section',  '行动号召区',   '引导用户注册、咨询或下载的 Call-to-Action 区块', NOW(), NOW()),
  (0, 'feature_item', '特性卡片',     '产品优势或功能卖点的可重复卡片条目', NOW(), NOW()),
  (0, 'faq_item',     '常见问题项',   'FAQ 折叠问答条目，可按组重复配置', NOW(), NOW()),
  (0, 'social_link',  '社交链接',     '页脚或作者资料中的社交媒体外链条目', NOW(), NOW())
ON CONFLICT (code) DO NOTHING;

-- 1. seo_meta 字段
INSERT INTO field_definitions (tenant_id, component_id, name, type, label, description, placeholder, is_required, sort_order, created_at, updated_at)
SELECT 0, c.id, v.name, v.type, v.label, v.description, v.placeholder, v.is_required, v.sort_order, NOW(), NOW()
FROM component_definitions c
JOIN (VALUES
  ('seo_title',        'FIELD_TYPE_TEXT',  'SEO 标题',     '页面 <title> 标签内容',           '请输入 SEO 标题',     false, 1),
  ('meta_keywords',    'FIELD_TYPE_TEXT',  '关键词',       '以英文逗号分隔的 SEO 关键词',     'keyword1, keyword2',  false, 2),
  ('meta_description', 'FIELD_TYPE_TEXT',  'meta 描述',    '搜索引擎结果页摘要描述',           '请输入 160 字以内描述', false, 3),
  ('og_image',         'FIELD_TYPE_IMAGE', 'OG 分享图',    '社交平台分享时展示的封面图',       '',                    false, 4),
  ('canonical_url',    'FIELD_TYPE_TEXT',  '规范 URL',     '避免重复收录的 Canonical 地址',   'https://...',         false, 5)
) AS v(name, type, label, description, placeholder, is_required, sort_order) ON true
WHERE c.code = 'seo_meta'
ON CONFLICT (component_id, name) DO NOTHING;

-- 2. hero_banner 字段
INSERT INTO field_definitions (tenant_id, component_id, name, type, label, description, placeholder, is_required, sort_order, created_at, updated_at)
SELECT 0, c.id, v.name, v.type, v.label, v.description, v.placeholder, v.is_required, v.sort_order, NOW(), NOW()
FROM component_definitions c
JOIN (VALUES
  ('headline',         'FIELD_TYPE_TEXT',  '主标题',       '首屏核心展示标题',                '请输入主标题',        true,  1),
  ('subheadline',      'FIELD_TYPE_TEXT',  '副标题',       '主标题下方的补充说明文案',        '请输入副标题',        false, 2),
  ('background_image', 'FIELD_TYPE_IMAGE', '背景图片',     '横幅背景图（建议 1920x800）',     '',                    false, 3),
  ('button_label',     'FIELD_TYPE_TEXT',  '按钮文案',     '主操作按钮文字',                  '立即体验',            false, 4),
  ('button_url',       'FIELD_TYPE_TEXT',  '按钮链接',     '按钮点击跳转地址',                '/docs',               false, 5)
) AS v(name, type, label, description, placeholder, is_required, sort_order) ON true
WHERE c.code = 'hero_banner'
ON CONFLICT (component_id, name) DO NOTHING;

-- 3. cta_section 字段
INSERT INTO field_definitions (tenant_id, component_id, name, type, label, description, placeholder, is_required, sort_order, created_at, updated_at)
SELECT 0, c.id, v.name, v.type, v.label, v.description, v.placeholder, v.is_required, v.sort_order, NOW(), NOW()
FROM component_definitions c
JOIN (VALUES
  ('title',        'FIELD_TYPE_TEXT', '标题',     'CTA 区块主标题',       '准备好开始了吗？', true,  1),
  ('description',  'FIELD_TYPE_TEXT', '说明文案', '标题下方的引导说明',   '请输入说明文字',   false, 2),
  ('action_label', 'FIELD_TYPE_TEXT', '按钮文字', '主行动按钮文案',       '免费试用',         true,  3),
  ('action_url',   'FIELD_TYPE_TEXT', '跳转地址', '点击后的目标链接',     'https://...',      true,  4)
) AS v(name, type, label, description, placeholder, is_required, sort_order) ON true
WHERE c.code = 'cta_section'
ON CONFLICT (component_id, name) DO NOTHING;

-- 4. feature_item 字段
INSERT INTO field_definitions (tenant_id, component_id, name, type, label, description, placeholder, is_required, sort_order, created_at, updated_at)
SELECT 0, c.id, v.name, v.type, v.label, v.description, v.placeholder, v.is_required, v.sort_order, NOW(), NOW()
FROM component_definitions c
JOIN (VALUES
  ('icon',        'FIELD_TYPE_TEXT',   '图标',     'Iconify 图标名称',     'lucide:sparkles', false, 1),
  ('title',       'FIELD_TYPE_TEXT',   '特性标题', '卡片标题',             '请输入特性标题',  true,  2),
  ('description', 'FIELD_TYPE_TEXT',   '特性描述', '简短卖点描述',         '请输入特性描述',  false, 3),
  ('weight',      'FIELD_TYPE_NUMBER', '排序权重', '数值越小越靠前',       '0',               false, 4)
) AS v(name, type, label, description, placeholder, is_required, sort_order) ON true
WHERE c.code = 'feature_item'
ON CONFLICT (component_id, name) DO NOTHING;

-- 5. faq_item 字段
INSERT INTO field_definitions (tenant_id, component_id, name, type, label, description, placeholder, is_required, sort_order, created_at, updated_at)
SELECT 0, c.id, v.name, v.type, v.label, v.description, v.placeholder, v.is_required, v.sort_order, NOW(), NOW()
FROM component_definitions c
JOIN (VALUES
  ('question', 'FIELD_TYPE_TEXT',     '问题', 'FAQ 问题标题',     '请输入问题', true, 1),
  ('answer',   'FIELD_TYPE_RICHTEXT', '回答', 'FAQ 详细回答内容', '请输入回答', true, 2)
) AS v(name, type, label, description, placeholder, is_required, sort_order) ON true
WHERE c.code = 'faq_item'
ON CONFLICT (component_id, name) DO NOTHING;

-- 6. social_link 字段
INSERT INTO field_definitions (tenant_id, component_id, name, type, label, description, placeholder, is_required, sort_order, created_at, updated_at)
SELECT 0, c.id, v.name, v.type, v.label, v.description, v.placeholder, v.is_required, v.sort_order, NOW(), NOW()
FROM component_definitions c
JOIN (VALUES
  ('platform', 'FIELD_TYPE_TEXT', '平台名称', '如 GitHub、X、微信公众号', 'GitHub',            true,  1),
  ('icon',     'FIELD_TYPE_TEXT', '图标',     'Iconify 图标名称',          'simple-icons:github', false, 2),
  ('url',      'FIELD_TYPE_TEXT', '链接地址', '社交媒体主页 URL',          'https://...',       true,  3)
) AS v(name, type, label, description, placeholder, is_required, sort_order) ON true
WHERE c.code = 'social_link'
ON CONFLICT (component_id, name) DO NOTHING;

COMMIT;
