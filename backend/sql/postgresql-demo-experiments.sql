-- ============================================================
-- GoWind Content Hub — 内容实验（A/B 测试与受众定向）演示数据 (PostgreSQL)
-- 表：experiments + experiment_variants + experiment_participants
-- 幂等可重跑：按实验名称与 visitor_hash 避重
-- ============================================================

BEGIN;

-- 1. 创建 4 个不同状态与分配方式的示例实验（关联真实页面：home/about/docs/quick-start）
INSERT INTO experiments (tenant_id, name, page_id, status, assignment_type, description, created_at, updated_at)
SELECT v.tenant_id, v.name, p.id, v.status, v.assignment_type, v.description, NOW() - v.age, NOW() - v.age / 2
FROM (VALUES
  (1, '首页首屏 CTA 文案 A/B 测试', 'home',        'running', 'random', '对比「立即体验」与「5 分钟免费搭建」两种主按钮文案的注册转化率', INTERVAL '7 days'),
  (1, '文档页移动端导航定向实验',   'docs',        'running', 'rule',   '针对移动端访客展示精简目录头部，PC 端保持双栏导航',               INTERVAL '5 days'),
  (1, '快速上手页引导布局测试',     'quick-start', 'paused',  'random', '对比视频教程置顶与分步代码清单置顶两种布局的完成率',               INTERVAL '12 days'),
  (1, '关于我们页客户案例展示实验', 'about',       'ended',   'random', '验证在关于我们页加入企业 Logo 墙对联系表单提交率的影响',           INTERVAL '20 days')
) AS v(tenant_id, name, slug, status, assignment_type, description, age)
LEFT JOIN pages p ON p.slug = v.slug AND p.tenant_id = v.tenant_id AND p.deleted_at IS NULL
WHERE NOT EXISTS (
  SELECT 1 FROM experiments e WHERE e.name = v.name AND e.deleted_at IS NULL
);

-- 2. 为示例实验插入变体
INSERT INTO experiment_variants (tenant_id, experiment_id, name, weight, conditions, sections, sort_order, created_at, updated_at)
SELECT e.tenant_id, e.id, v.name, v.weight, v.conditions, v.sections, v.sort_order, NOW(), NOW()
FROM experiments e
JOIN (VALUES
  ('首页首屏 CTA 文案 A/B 测试', 'A - 对照组', 50, '', '', 1),
  ('首页首屏 CTA 文案 A/B 测试', 'B - 新文案', 50, '', '{"sections":[]}', 2),
  ('文档页移动端导航定向实验',   'PC 标准版',  50, '[{"field":"device","op":"eq","value":"desktop"}]', '', 1),
  ('文档页移动端导航定向实验',   '移动精简版', 50, '[{"field":"device","op":"eq","value":"mobile"}]', '{"sections":[]}', 2),
  ('快速上手页引导布局测试',     '清单置顶',   60, '', '', 1),
  ('快速上手页引导布局测试',     '视频置顶',   40, '', '{"sections":[]}', 2),
  ('关于我们页客户案例展示实验', '无案例墙',   50, '', '', 1),
  ('关于我们页客户案例展示实验', '有案例墙',   50, '', '{"sections":[]}', 2)
) AS v(exp_name, name, weight, conditions, sections, sort_order) ON e.name = v.exp_name
WHERE e.deleted_at IS NULL
  AND NOT EXISTS (
    SELECT 1 FROM experiment_variants ev WHERE ev.experiment_id = e.id AND ev.name = v.name AND ev.deleted_at IS NULL
  );

-- 3. 模拟访客参与与转化数据（便于直接查看统计弹窗）
INSERT INTO experiment_participants (tenant_id, experiment_id, visitor_hash, variant_name, converted, converted_at, created_at, updated_at)
SELECT e.tenant_id, e.id, v.visitor_hash, v.variant_name, v.converted,
       CASE WHEN v.converted THEN NOW() - (v.n || ' hours')::interval ELSE NULL END,
       NOW() - (v.n || ' hours')::interval,
       NOW() - (v.n || ' hours')::interval
FROM experiments e
CROSS JOIN LATERAL (
  SELECT g AS n,
         'demo_' || e.id || '_' || g AS visitor_hash,
         CASE
           WHEN e.name = '首页首屏 CTA 文案 A/B 测试' THEN CASE WHEN g % 2 = 0 THEN 'A - 对照组' ELSE 'B - 新文案' END
           WHEN e.name = '文档页移动端导航定向实验'   THEN CASE WHEN g % 2 = 0 THEN 'PC 标准版' ELSE '移动精简版' END
           WHEN e.name = '快速上手页引导布局测试'     THEN CASE WHEN g % 5 < 3 THEN '清单置顶' ELSE '视频置顶' END
           ELSE CASE WHEN g % 2 = 0 THEN '无案例墙' ELSE '有案例墙' END
         END AS variant_name,
         CASE
           WHEN g % 2 = 0 THEN (g % 10 = 0)
           ELSE (g % 4 = 1)
         END AS converted
  FROM generate_series(1, 40) AS g
) v
WHERE e.name IN (
  '首页首屏 CTA 文案 A/B 测试',
  '文档页移动端导航定向实验',
  '快速上手页引导布局测试',
  '关于我们页客户案例展示实验'
)
  AND e.deleted_at IS NULL
ON CONFLICT (experiment_id, visitor_hash) DO NOTHING;

COMMIT;
