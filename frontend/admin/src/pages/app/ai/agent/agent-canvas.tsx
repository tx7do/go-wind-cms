import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
// ReactFlow 样式必须引入：handle/controls/minimap 全靠它——漏引时 handle 塌成 0 高，
// 连线的命中判定永远失败（e2e 实证：真实鼠标在 handle 中心 down/move/up 仍连不出边）
import '@xyflow/react/dist/style.css';
import {
  Background,
  Controls,
  Handle,
  MiniMap,
  Position,
  ReactFlow,
  type Connection,
  type Edge,
  type Node,
  type NodeProps,
  useEdgesState,
  useNodesState,
} from '@xyflow/react';
import { Drawer, Button, Space, Form, Input, InputNumber, Select, Switch, App, Tag, Timeline, Descriptions, Popconfirm } from 'antd';
import { SaveOutlined, PlayCircleOutlined, PlusOutlined, ThunderboltOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type { aiservicev1_AiAgentApp as AiAgentApp } from '@/api/generated/admin/service/v1';
import { useListAiKnowledgeBases } from '@/api/hooks/ai-knowledge';
import { useListAiProviders } from '@/api/hooks/ai-provider';
import { useRunAiAgentApp, useUpdateAiAgentApp } from '@/api/hooks/ai-agent';
import { useAgentRunStream } from './agent-runs-drawer';
import { PaginationQuery } from '@/core';
import { usePreferencesStore } from '@/core/preferences/store';

/**
 * Agent 画布编辑器（M1）：
 * - 图 DSL 与后端 docs/ai_agent_orchestration.md §2 逐字对齐：node{id,type,position,data} +
 *   edge{id,source,target,branch?}；节点 id 必须是合法标识符（条件表达式的变量名就是它）。
 * - 出度规则在连线时就地拦（condition 恰两条带 true/false 分支、其余至多一条），
 *   全图校验（唯一 start/可达/无环）交给保存时后端强校验——一处真理源，前端不复制第二份。
 * - 试运行面板就地展示 output + trace 时间线 + token 用量；运行台账浏览归 M2。
 */

type AgentNodeType = 'start' | 'knowledge' | 'llm' | 'condition' | 'http' | 'loop' | 'approval' | 'end';

const NODE_TYPE_ORDER: AgentNodeType[] = ['start', 'knowledge', 'llm', 'condition', 'http', 'loop', 'approval', 'end'];

// 节点色走 styles/semantic-text.css 的主题档：原先写死的 #52c41a/#1677ff/#8c8c8c
// 是"填充档"，当图标文字用在暗色节点底上只有 2~3:1，且 #1677ff 是已退役的旧主色。
const NODE_META: Record<AgentNodeType, { color: string; icon: string }> = {
  start: { color: 'var(--gowind-node-start)', icon: '▶' },
  knowledge: { color: 'var(--gowind-node-knowledge)', icon: '📚' },
  llm: { color: 'var(--gowind-primary-text)', icon: '✦' },
  condition: { color: 'var(--gowind-node-condition)', icon: '⑃' },
  http: { color: 'var(--gowind-node-http)', icon: ' ⇄' },
  loop: { color: 'var(--gowind-node-loop)', icon: '↻' },
  approval: { color: 'var(--gowind-node-approval)', icon: '✓' },
  end: { color: 'var(--gowind-node-end)', icon: '■' },
};

/** 画布节点 data：nodeType + 图节点的 data 原文（配置抽屉直接编辑它）。 */
type CanvasNodeData = {
  nodeType: AgentNodeType;
  label: string;
  config: Record<string, unknown>;
};

/** 轨迹回放当前高亮的节点 id（空串=无）。经 Context 下发避免逐节点回写 data。 */
const ReplayContext = createContext<string>('');

function AgentFlowNode({ data, selected }: NodeProps) {
  const d = data as CanvasNodeData;
  const meta = NODE_META[d.nodeType] ?? NODE_META.llm;
  const replayActive = useContext(ReplayContext) === d.label;
  return (
    <div
      style={{
        minWidth: 150,
        padding: '8px 12px',
        borderRadius: 8,
        border: `2px solid ${replayActive || selected ? meta.color : 'transparent'}`,
        background: 'var(--ant-color-bg-container, #fff)',
        boxShadow: replayActive
          ? `0 0 0 4px ${meta.color}33, 0 1px 4px rgba(0,0,0,.12)`
          : '0 1px 4px rgba(0,0,0,.12)',
      }}
    >
      <Handle type="target" position={Position.Top} />
      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
        <span style={{ color: meta.color }}>{meta.icon}</span>
        <span style={{ fontWeight: 600 }}>{d.label}</span>
      </div>
      <div style={{ fontSize: 12, color: 'var(--ant-color-text-secondary, #888)', marginTop: 4 }}>
        {configSummary(d.nodeType, d.config)}
      </div>
      <Handle type="source" position={Position.Bottom} />
    </div>
  );
}

function configSummary(nodeType: AgentNodeType, config: Record<string, unknown> | undefined): string {
  if (!config) return '';
  switch (nodeType) {
    case 'start':
      return ((config.inputVars as Array<{ name?: string }> | undefined) ?? []).map((v) => v.name ?? '').join(', ');
    case 'knowledge':
      return config.baseId ? `kb#${String(config.baseId)} topK=${String(config.topK ?? 4)}` : '';
    case 'llm':
      return String(config.model || (config.providerId ? `provider#${String(config.providerId)}` : ''));
    case 'condition':
      return String(config.expression || '');
    case 'http':
      return [config.method || 'POST', config.url].filter(Boolean).join(' ');
    case 'loop':
      return config.items ? String(config.items).slice(0, 40) : '';
    case 'approval':
      return String(config.label || String(config.description || '').slice(0, 30));
    case 'end':
      return config.output ? String(config.output).slice(0, 40) : '';
    default:
      return '';
  }
}

const nodeTypes = { agent: AgentFlowNode };

/**
 * 兜底分层布局（BFS）：种子数据或手工导入的图 JSON 可能不含 position，
 * 全节点会堆叠在 (0, 0)。仅当节点数 > 1 且全部坐标重合时触发，不覆盖用户已保存的排版。
 */
function autoLayoutNodes(nodes: Node[], edges: Edge[]): Node[] {
  if (nodes.length <= 1) return nodes;
  const distinct = new Set(nodes.map((n) => `${n.position.x},${n.position.y}`));
  if (distinct.size > 1) return nodes;

  const children = new Map<string, string[]>();
  const inDegree = new Map<string, number>();
  for (const n of nodes) {
    children.set(n.id, []);
    inDegree.set(n.id, 0);
  }
  for (const e of edges) {
    if (children.has(e.source) && inDegree.has(e.target)) {
      children.get(e.source)?.push(e.target);
      inDegree.set(e.target, (inDegree.get(e.target) ?? 0) + 1);
    }
  }

  const level = new Map<string, number>();
  const queue: string[] = [];
  for (const n of nodes) {
    if ((n.data as CanvasNodeData).nodeType === 'start' || (inDegree.get(n.id) ?? 0) === 0) {
      level.set(n.id, 0);
      queue.push(n.id);
    }
  }
  while (queue.length > 0) {
    const id = queue.shift();
    if (!id) continue;
    const nextLv = (level.get(id) ?? 0) + 1;
    for (const childId of children.get(id) ?? []) {
      const prev = level.get(childId);
      if (prev === undefined || nextLv > prev) {
        level.set(childId, nextLv);
        if (nextLv <= nodes.length) queue.push(childId);
      }
    }
  }

  const maxLv = Math.max(0, ...level.values());
  const layers = new Map<number, Node[]>();
  for (const n of nodes) {
    const lv = level.get(n.id) ?? maxLv + 1;
    const bucket = layers.get(lv) ?? [];
    bucket.push(n);
    layers.set(lv, bucket);
  }

  const colGap = 240;
  const rowGap = 130;
  const centerX = 320;
  const posMap = new Map<string, { x: number; y: number }>();
  for (const [lv, bucket] of layers.entries()) {
    const totalW = (bucket.length - 1) * colGap;
    bucket.forEach((n, idx) => {
      posMap.set(n.id, {
        x: Math.round(centerX - totalW / 2 + idx * colGap),
        y: 60 + lv * rowGap,
      });
    });
  }

  return nodes.map((n) => ({
    ...n,
    position: posMap.get(n.id) ?? n.position,
  }));
}

/** 图 DSL ↔ ReactFlow 状态的互转（唯一两处，别处不得各写一份）。 */
function graphToFlow(graphJson: string): { nodes: Node[]; edges: Edge[] } {
  if (!graphJson) return { nodes: [], edges: [] };
  try {
    const g = JSON.parse(graphJson);
    const rawNodes: Node[] = ((g.nodes ?? []) as Array<{ id: string; type: AgentNodeType; position?: { x: number; y: number }; data?: Record<string, unknown> }>).map((n) => ({
      id: n.id,
      type: 'agent',
      position: n.position ?? { x: 0, y: 0 },
      data: {
        nodeType: n.type,
        label: `${n.id}`,
        config: n.data ?? {},
      } satisfies CanvasNodeData,
    }));
    const rawEdges: Edge[] = ((g.edges ?? []) as Array<{ id?: string; source: string; target: string; branch?: string }>).map((e, i: number) => ({
      id: e.id ?? `edge_${i}`,
      source: e.source,
      target: e.target,
      label: e.branch,
      animated: e.branch === 'true',
    }));
    return {
      nodes: autoLayoutNodes(rawNodes, rawEdges),
      edges: rawEdges,
    };
  } catch {
    // 画布 JSON 解析失败时兜底为空画布
    return { nodes: [], edges: [] };
  }
}

function flowToGraph(nodes: Node[], edges: Edge[]): string {
  return JSON.stringify({
    nodes: nodes.map((n) => ({
      id: n.id,
      type: (n.data as CanvasNodeData).nodeType,
      position: { x: n.position.x, y: n.position.y },
      data: (n.data as CanvasNodeData).config,
    })),
    edges: edges.map((e, i) => ({
      id: e.id ?? `edge_${i}`,
      source: e.source,
      target: e.target,
      ...(e.label ? { branch: String(e.label) } : {}),
    })),
  });
}

export interface AgentCanvasProps {
  open: boolean;
  app: AiAgentApp | undefined;
  onClose: () => void;
}

export default function AgentCanvas({ open, app, onClose }: AgentCanvasProps) {
  const { t } = useTranslation('ai-agent');
  const { message } = App.useApp();

  // 暗色主题：preferences.theme.mode（auto 跟系统）——驱动 ReactFlow 的 colorMode
  const themeMode = usePreferencesStore((s) => s.preferences.theme.mode);
  const isDark =
    themeMode === 'dark' ||
    (themeMode !== 'light' && window.matchMedia('(prefers-color-scheme: dark)').matches);

  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([]);
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([]);
  const [selectedId, setSelectedId] = useState<string | undefined>();
  const [saving, setSaving] = useState(false);
  const [testOpen, setTestOpen] = useState(false);
  // 轨迹回放：最近一次试运行的节点序列与当前高亮步（700ms/步，走完定格 2s）。
  // 高亮经 ReplayContext 下发；状态重置只在关闭回调与动画自身收尾里做，
  // 不放 effect（同步 setState 会触发 react-hooks 的 cascading-render 规则）。
  const replayTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const [replayNodeId, setReplayNodeId] = useState('');
  const [replaySteps, setReplaySteps] = useState<string[]>([]);

  const stopReplay = useCallback(() => {
    if (replayTimerRef.current) {
      clearTimeout(replayTimerRef.current);
      replayTimerRef.current = null;
    }
  }, []);

  const startReplay = useCallback(
    (steps: string[]) => {
      stopReplay();
      const ids = steps.filter(Boolean);
      setReplaySteps(ids);
      if (ids.length === 0) return;
      let i = 0;
      setReplayNodeId(ids[0]);
      const tick = () => {
        i += 1;
        if (i >= ids.length) {
          // 定格末步 2s 后熄灭
          replayTimerRef.current = setTimeout(() => setReplayNodeId(''), 2000);
          return;
        }
        setReplayNodeId(ids[i]);
        replayTimerRef.current = setTimeout(tick, 700);
      };
      replayTimerRef.current = setTimeout(tick, 700);
    },
    [stopReplay],
  );

  // 仅清定时器的卸载收尾（无 setState）
  useEffect(() => stopReplay, [stopReplay]);

  const handleCanvasClose = useCallback(() => {
    stopReplay();
    setReplayNodeId('');
    setReplaySteps([]);
    onClose();
  }, [stopReplay, onClose]);

  useEffect(() => {
    if (!open || !app) return;
    const timer = setTimeout(() => {
      const { nodes: n, edges: e } = graphToFlow(app.graph ?? '');
      setNodes(n);
      setEdges(e);
      setSelectedId(undefined);
    }, 0);
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, app?.id]);

  const selectedNode = useMemo(
    () => nodes.find((n) => n.id === selectedId),
    [nodes, selectedId],
  );

  const nextNodeId = useCallback(
    (nodeType: AgentNodeType): string => {
      const prefix = `${nodeType}_`;
      let seq = 1;
      while (nodes.some((n) => n.id === `${prefix}${seq}`)) seq++;
      return `${prefix}${seq}`;
    },
    [nodes],
  );

  const addNode = useCallback(
    (nodeType: AgentNodeType) => {
      const id = nextNodeId(nodeType);
      const max = nodes.reduce((m, n) => Math.max(m, n.position.y), 0);
      const node: Node = {
        id,
        type: 'agent',
        position: { x: 120 + (nodes.length % 3) * 60, y: max + 90 },
        data: { nodeType, label: id, config: defaultConfig(nodeType) } satisfies CanvasNodeData,
      };
      setNodes((ns) => ns.concat(node));
      setSelectedId(id);
    },
    [nodes, nextNodeId, setNodes],
  );

  const onConnect = useCallback(
    (connection: Connection) => {
      const { source, target } = connection;
      if (!source || !target || source === target) return;

      const sourceNode = nodes.find((n) => n.id === source);
      if (!sourceNode) return;
      const nodeType = (sourceNode.data as CanvasNodeData).nodeType;
      const existing = edges.filter((e) => e.source === source);

      if (nodeType === 'end') {
        message.error(t('canvas.error.endNoOut'));
        return;
      }
      if (nodeType === 'condition') {
        if (existing.length >= 2) {
          message.error(t('canvas.error.conditionTwoOut'));
          return;
        }
        const branch = existing.length === 0 ? 'true' : 'false';
        setEdges((es) =>
          es.concat({
            id: `edge_${source}_${target}_${branch}_${Date.now()}`,
            source,
            target,
            label: branch,
            animated: branch === 'true',
          }),
        );
        return;
      }
      if (existing.length >= 1) {
        message.error(t('canvas.error.singleOut'));
        return;
      }
      setEdges((es) =>
        es.concat({ id: `edge_${source}_${target}_${Date.now()}`, source, target }),
      );
    },
    [nodes, edges, setEdges, message, t],
  );

  const updateSelectedConfig = useCallback(
    (config: Record<string, unknown>) => {
      if (!selectedId) return;
      setNodes((ns) =>
        ns.map((n) =>
          n.id === selectedId
            ? { ...n, data: { ...(n.data as CanvasNodeData), config } }
            : n,
        ),
      );
    },
    [selectedId, setNodes],
  );

  const updateMutation = useUpdateAiAgentApp();
  const runMutation = useRunAiAgentApp();

  const handleSave = async () => {
    if (!app?.id) return;
    setSaving(true);
    try {
      await updateMutation.mutateAsync({
        id: app.id,
        data: { id: app.id, graph: flowToGraph(nodes, edges) },
        updateMask: 'graph',
      });
      message.success(t('canvas.saveSuccess'));
    } catch (error: unknown) {
      console.error('save ai agent graph failed:', error);
      // 后端强校验的报错原文在这里最有用（唯一 start/可达性……），直接透出
      message.error((error instanceof Error ? error.message : '') || t('canvas.saveFailed'));
    } finally {
      setSaving(false);
    }
  };

  const startNode = nodes.find((n) => (n.data as CanvasNodeData).nodeType === 'start');
  const inputVars: Array<{ name?: string; label?: string; required?: boolean }> = startNode
    ? ((startNode.data as CanvasNodeData).config.inputVars as Array<{ name?: string; label?: string; required?: boolean }> | undefined ?? [])
    : [];

  return (
    <Drawer
      title={`${t('canvas.title')} · ${app?.name ?? ''}`}
      open={open}
      onClose={handleCanvasClose}
      width="100%"
      // 全屏画布不需要遮罩：mask 会以同级 z-index 压住工具条（真实点击被拦，e2e 实证）
      mask={false}
      destroyOnHidden
      styles={{ body: { padding: 0, display: 'flex', flexDirection: 'column' } }}
    >
      <div style={{ padding: '8px 16px', borderBottom: '1px solid var(--ant-color-border-secondary, #f0f0f0)' }}>
        <Space wrap>
          {NODE_TYPE_ORDER.map((nodeType) => (
            <Button key={nodeType} size="small" icon={<PlusOutlined />} onClick={() => addNode(nodeType)}>
              {t(`canvas.nodeType.${nodeType}`)}
            </Button>
          ))}
          <Button type="primary" size="small" icon={<SaveOutlined />} loading={saving} onClick={handleSave}>
            {t('canvas.save')}
          </Button>
          <Button size="small" icon={<PlayCircleOutlined />} onClick={() => setTestOpen(true)}>
            {t('canvas.testRun')}
          </Button>
          {replaySteps.length > 0 && (
            <Button
              size="small"
              icon={<ThunderboltOutlined />}
              onClick={() => startReplay(replaySteps)}
            >
              {t('canvas.replay')}
            </Button>
          )}
        </Space>
      </div>

      <div style={{ flex: 1, minHeight: 0 }}>
        <ReplayContext.Provider value={replayNodeId}>
          <ReactFlow
            nodes={nodes}
            edges={edges}
            onNodesChange={onNodesChange}
            onEdgesChange={onEdgesChange}
            onConnect={onConnect}
            nodeTypes={nodeTypes}
            onNodeClick={(_, node) => setSelectedId(node.id)}
            onPaneClick={() => setSelectedId(undefined)}
            colorMode={isDark ? 'dark' : 'light'}
            fitView
          >
            <Background />
            <Controls />
            <MiniMap pannable />
          </ReactFlow>
        </ReplayContext.Provider>
      </div>

      {/* 节点配置抽屉 */}
      <NodeConfigDrawer
        key={selectedId ?? 'none'}
        node={selectedNode}
        open={!!selectedNode}
        onClose={() => setSelectedId(undefined)}
        onConfigChange={updateSelectedConfig}
        onDelete={() => {
          if (!selectedId) return;
          setNodes((ns) => ns.filter((n) => n.id !== selectedId));
          setEdges((es) => es.filter((e) => e.source !== selectedId && e.target !== selectedId));
          setSelectedId(undefined);
        }}
      />

      {/* 试运行面板 */}
      <TestRunDrawer
        open={testOpen}
        appId={app?.id}
        inputVars={inputVars}
        onClose={() => setTestOpen(false)}
        runMutation={runMutation}
        onTraceParsed={startReplay}
      />
    </Drawer>
  );
}

function defaultConfig(nodeType: AgentNodeType): Record<string, unknown> {
  switch (nodeType) {
    case 'start':
      return { inputVars: [{ name: 'question', label: 'question', required: true }] };
    case 'knowledge':
      return { topK: 4 };
    case 'llm':
      return { temperature: 0.3 };
    case 'condition':
      return { expression: '' };
    case 'http':
      return { method: 'POST', url: '', headers: {}, body: '' };
    case 'loop':
      return { items: '', itemTemplate: '' };
    case 'approval':
      return { label: '', description: '' };
    case 'end':
      return { output: '' };
    default:
      return {};
  }
}

// ============ 节点配置抽屉 ============

function NodeConfigDrawer({
  node,
  open,
  onClose,
  onConfigChange,
  onDelete,
}: {
  node: Node | undefined;
  open: boolean;
  onClose: () => void;
  onConfigChange: (config: Record<string, unknown>) => void;
  onDelete: () => void;
}) {
  const { t } = useTranslation('ai-agent');
  const [form] = Form.useForm();
  const knowledgeQuery = useListAiKnowledgeBases(new PaginationQuery({ paging: { page: 1, pageSize: 100 } }));
  const providerQuery = useListAiProviders(new PaginationQuery({ paging: { page: 1, pageSize: 100 } }));

  const nodeType = node ? (node.data as CanvasNodeData).nodeType : 'llm';
  const config = node ? (node.data as CanvasNodeData).config : {};

  const handleValuesChange = () => {
    // 表单任意改动即时回写画布节点（保存时才落库）。
    // http 节点的自定义头以「每行 Key: Value」文本编辑，落库前归一化为对象。
    const values = form.getFieldsValue();
    if (nodeType === 'http' && typeof values.headersText === 'string') {
      const headers: Record<string, string> = {};
      for (const line of String(values.headersText).split('\n')) {
        const idx = line.indexOf(':');
        if (idx <= 0) continue;
        const k = line.slice(0, idx).trim();
        const v = line.slice(idx + 1).trim();
        if (k && v) headers[k] = v;
      }
      values.headers = headers;
      delete values.headersText;
    }
    onConfigChange(values);
  };

  return (
    <Drawer
      title={`${t('canvas.config')} · ${node?.id ?? ''}`}
      open={open}
      onClose={onClose}
      width={420}
      // 画布内侧板不带 mask：配置时仍可直接操作画布与工具条（带 mask 会全屏拦截，e2e 实证）
      mask={false}
      destroyOnHidden
      extra={
        nodeType !== 'start' ? (
          <Popconfirm title={t('canvas.deleteNodeConfirm')} onConfirm={onDelete}>
            <Button danger size="small">{t('canvas.deleteNode')}</Button>
          </Popconfirm>
        ) : undefined
      }
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={config}
        onValuesChange={handleValuesChange}
      >
        {nodeType === 'start' && (
          <Form.List name="inputVars" initialValue={(config.inputVars as unknown[] | undefined) ?? []}>
            {(fields, { add, remove }) => (
              <>
                {fields.map((field) => (
                  <Space key={field.key} align="baseline" style={{ display: 'flex' }}>
                    <Form.Item
                      name={[field.name, 'name']}
                      rules={[{ required: true, message: t('canvas.requiredVarName') }, { pattern: /^[a-zA-Z_][a-zA-Z0-9_]*$/, message: t('canvas.invalidVarName') }]}
                    >
                      <Input placeholder={t('canvas.varName')} style={{ width: 140 }} />
                    </Form.Item>
                    <Form.Item name={[field.name, 'label']}>
                      <Input placeholder={t('canvas.varLabel')} style={{ width: 120 }} />
                    </Form.Item>
                    <Form.Item name={[field.name, 'required']} valuePropName="checked">
                      <Switch size="small" />
                    </Form.Item>
                    <Button type="text" danger onClick={() => remove(field.name)}>{t('canvas.remove')}</Button>
                  </Space>
                ))}
                <Button type="dashed" block icon={<PlusOutlined />} onClick={() => add({ name: '', label: '', required: false })}>
                  {t('canvas.addVar')}
                </Button>
              </>
            )}
          </Form.List>
        )}

        {nodeType === 'knowledge' && (
          <>
            <Form.Item name="baseId" label={t('canvas.knowledgeBase')} rules={[{ required: true, message: t('canvas.requiredKnowledgeBase') }]}>
              <Select
                options={(knowledgeQuery.data?.items ?? []).map((k: { id?: string; name?: string }) => ({ value: k.id, label: k.name }))}
                allowClear
              />
            </Form.Item>
            <Form.Item name="topK" label="topK">
              <InputNumber min={1} max={20} precision={0} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="query" label={t('canvas.knowledgeQuery')} tooltip={t('canvas.templateHint')}>
              <Input.TextArea rows={2} placeholder="{{start_1.question}}" />
            </Form.Item>
          </>
        )}

        {nodeType === 'http' && (
          <>
            <Form.Item name="url" label={t('canvas.httpUrl')} rules={[{ required: true, message: t('canvas.httpUrlRequired') }]}>
              <Input placeholder="https://api.example.com/hook" />
            </Form.Item>
            <Form.Item name="method" label={t('canvas.httpMethod')} initialValue="POST">
              <Select
                options={[
                  { value: 'POST', label: 'POST' },
                  { value: 'GET', label: 'GET' },
                ]}
              />
            </Form.Item>
            <Form.Item name="headersText" label={t('canvas.httpHeaders')} initialValue={Object.entries(config.headers ?? {}).map(([k, v]) => `${k}: ${v}`).join('\n')}>
              <Input.TextArea rows={2} placeholder={'X-Token: abc\nX-Env: dev'} />
            </Form.Item>
            <Form.Item name="body" label={t('canvas.httpBody')} tooltip={t('canvas.templateHint')}>
              <Input.TextArea rows={3} placeholder='{"q": "{{start_1.question}}"}' />
            </Form.Item>
          </>
        )}

        {nodeType === 'loop' && (
          <>
            <Form.Item
              name="items"
              label={t('canvas.loopItems')}
              tooltip={t('canvas.loopItemsHint')}
              rules={[{ required: true, message: t('canvas.loopItemsRequired') }]}
            >
              <Input.TextArea rows={2} placeholder={'{{start_1.list}} 或 ["a","b"] 或 a | b'} />
            </Form.Item>
            <Form.Item
              name="itemTemplate"
              label={t('canvas.loopItemTemplate')}
              tooltip={t('canvas.loopItemTemplateHint')}
              rules={[{ required: true, message: t('canvas.loopItemTemplateRequired') }]}
            >
              <Input.TextArea rows={2} placeholder={'{{index}}.{{item}} → {{llm_1.output}}'} />
            </Form.Item>
          </>
        )}

        {nodeType === 'approval' && (
          <>
            <Form.Item name="label" label={t('canvas.approvalLabel')}>
              <Input placeholder={t('canvas.approvalLabelPlaceholder')} />
            </Form.Item>
            <Form.Item name="description" label={t('canvas.approvalDesc')}>
              <Input.TextArea rows={2} placeholder={t('canvas.approvalDescPlaceholder')} />
            </Form.Item>
            <div style={{ color: 'var(--ant-color-text-tertiary, #aaa)', fontSize: 12 }}>
              {t('canvas.approvalHint')}
            </div>
          </>
        )}

        {nodeType === 'llm' && (
          <>
            <Form.Item name="providerId" label={t('canvas.provider')} tooltip={t('canvas.providerHint')}>
              <Select
                options={(providerQuery.data?.items ?? []).map((p: { id?: string; name?: string }) => ({ value: p.id, label: p.name }))}
                allowClear
              />
            </Form.Item>
            <Form.Item name="model" label={t('canvas.model')} tooltip={t('canvas.modelHint')}>
              <Input placeholder="deepseek-chat" />
            </Form.Item>
            <Form.Item name="systemPrompt" label={t('canvas.systemPrompt')} tooltip={t('canvas.templateHint')}>
              <Input.TextArea rows={3} />
            </Form.Item>
            <Form.Item name="userPrompt" label={t('canvas.userPrompt')} tooltip={t('canvas.templateHint')} rules={[{ required: true, message: t('canvas.requiredUserPrompt') }]}>
              <Input.TextArea rows={4} placeholder={'资料：{{kb_1.context}}\n问题：{{start_1.question}}'} />
            </Form.Item>
            <Form.Item name="temperature" label="temperature">
              <InputNumber min={0} max={2} step={0.1} style={{ width: '100%' }} />
            </Form.Item>
          </>
        )}

        {nodeType === 'condition' && (
          <Form.Item
            name="expression"
            label={t('canvas.expression')}
            tooltip={t('canvas.expressionHint')}
            rules={[{ required: true, message: t('canvas.requiredExpression') }]}
          >
            <Input.TextArea rows={3} placeholder={'llm_1.output contains "退款"'} style={{ fontFamily: 'monospace' }} />
          </Form.Item>
        )}

        {nodeType === 'end' && (
          <Form.Item name="output" label={t('canvas.endOutput')} tooltip={t('canvas.templateHint')}>
            <Input.TextArea rows={3} placeholder="{{llm_1.output}}" />
          </Form.Item>
        )}
      </Form>
      <div style={{ color: 'var(--ant-color-text-tertiary, #aaa)', fontSize: 12 }}>{t('canvas.configAutoSaved')}</div>
    </Drawer>
  );
}

// ============ 试运行面板 ============

type RunResult = {
  status?: string;
  output?: string;
  error?: string;
  trace?: string;
  promptTokens?: number;
  completionTokens?: number;
  totalTokens?: number;
  durationMs?: number;
};

function TestRunDrawer({
  open,
  appId,
  inputVars,
  onClose,
  runMutation,
  onTraceParsed,
}: {
  open: boolean;
  appId: string | undefined;
  inputVars: Array<{ name?: string; label?: string; required?: boolean }>;
  onClose: () => void;
  runMutation: ReturnType<typeof useRunAiAgentApp>;
  /** 全量 trace 解析完成（同步响应到达）：把节点序列交给画布做轨迹回放 */
  onTraceParsed?: (nodeIds: string[]) => void;
}) {
  const { t } = useTranslation('ai-agent');
  const [form] = Form.useForm();
  const [result, setResult] = useState<RunResult | undefined>();
  // SSE 实时轨迹帧（ai_agent_run）：Run 同步响应到达前先逐节点呈现，
  // 响应到达后以 result.trace 全量覆盖（尽力而为丢帧可容忍）
  const [liveSteps, setLiveSteps] = useState<Array<Record<string, unknown>>>([]);

  // useAgentRunStream 是 React Hook，必须在组件顶层调用（此前误写在 useEffect 回调内导致运行时崩溃）
  const handleRunFrame = useCallback(
    (frame: { phase: string; nodeId?: string; status?: string; summary?: string }) => {
      if (frame.phase === 'node_end') {
        setLiveSteps((prev) => [
          ...prev,
          { nodeId: frame.nodeId, type: '', status: frame.status ?? 'ok', ms: 0, summary: frame.summary },
        ]);
      } else if (frame.phase === 'error') {
        setLiveSteps((prev) => [
          ...prev,
          { nodeId: '', type: '', status: 'error', ms: 0, error: frame.summary },
        ]);
      }
    },
    [],
  );
  useAgentRunStream(appId, handleRunFrame, open);

  const handleRun = async () => {
    if (!appId) return;
    const values = await form.validateFields().catch(() => null);
    if (values === null) return;
    setLiveSteps([]);
    try {
      const run = await runMutation.mutateAsync({ id: appId, input: values });
      setResult(run as RunResult);
      // 全量 trace 到手即触发画布回放（SSE 阶段不触发——帧序不全且会被覆盖）
      if (run?.trace && onTraceParsed) {
        try {
          const steps: unknown = JSON.parse(run.trace);
          const ids = (Array.isArray(steps) ? steps : [])
            .map((step) => String((step as { nodeId?: unknown }).nodeId || ''))
            .filter(Boolean);
          if (ids.length > 0) onTraceParsed(ids);
        } catch (parseErr) {
          console.warn('parse agent run trace failed:', parseErr);
        }
      }
    } catch (error: unknown) {
      console.error('run ai agent app failed:', error);
      // 图校验/配额类错误原文直接给到面板
      setResult({ status: 'FAILED', error: error instanceof Error ? error.message : String(error) });
    }
  };

  // 响应未到达时先用 SSE 实时帧呈现；响应到达后以全量 trace 覆盖
  let traceSteps: Array<Record<string, unknown>> = result?.trace ? [] : liveSteps;
  if (result?.trace) {
    try {
      traceSteps = JSON.parse(result.trace) as Array<Record<string, unknown>>;
    } catch {
      // 响应 trace 非合法 JSON 时保留 SSE 实时帧
      traceSteps = liveSteps;
    }
  }

  return (
    <Drawer
      title={t('test.title')}
      open={open}
      onClose={() => {
        setResult(undefined);
        setLiveSteps([]);
        onClose();
      }}
      width={480}
      mask={false}
      destroyOnHidden
    >
      <Form form={form} layout="vertical">
        {inputVars.map((v, i: number) => (
          <Form.Item
            key={`${v.name}_${i}`}
            name={v.name}
            label={v.label || v.name}
            rules={v.required ? [{ required: true, message: t('test.requiredInput') }] : []}
          >
            <Input.TextArea rows={2} autoSize />
          </Form.Item>
        ))}
        {inputVars.length === 0 && (
          <div style={{ color: 'var(--ant-color-text-tertiary, #aaa)', marginBottom: 12 }}>
            {t('test.noInputs')}
          </div>
        )}
        <Button type="primary" block loading={runMutation.isPending} onClick={handleRun}>
          {t('test.run')}
        </Button>
      </Form>

      {result && (
        <div style={{ marginTop: 16 }}>
          <Space style={{ marginBottom: 8 }}>
            {result.status === 'SUCCEEDED' ? (
              <Tag color="success">{t('test.succeeded')}</Tag>
            ) : (
              <Tag color="error">{t('test.failed')}</Tag>
            )}
            {result.totalTokens != null && <Tag>{t('test.tokens', { total: result.totalTokens })}</Tag>}
            {result.durationMs != null && <Tag>{result.durationMs}ms</Tag>}
          </Space>

          {result.error && (
            <div style={{ color: 'var(--ant-color-error, #cf1322)', whiteSpace: 'pre-wrap', marginBottom: 8 }}>
              {result.error}
            </div>
          )}

          {result.output != null && (
            <Descriptions size="small" column={1} className="mb-3">
              <Descriptions.Item label={t('test.output')}>
                <pre style={{ whiteSpace: 'pre-wrap', margin: 0 }}>{result.output}</pre>
              </Descriptions.Item>
            </Descriptions>
          )}

          {traceSteps.length > 0 && (
            <>
              <div style={{ fontWeight: 600, margin: '8px 0' }}>{t('test.trace')}</div>
              <Timeline
                items={traceSteps.map((step) => ({
                  color: step.status === 'ok' ? 'green' : 'red',
                  content: (
                    <div style={{ fontSize: 12 }}>
                      <div>
                        <code>{String(step.nodeId ?? '')}</code> <Tag>{String(step.type ?? '')}</Tag> {Number(step.ms ?? 0)}ms
                      </div>
                      {Boolean(step.summary) && (
                        <div style={{ whiteSpace: 'pre-wrap', color: 'var(--ant-color-text-secondary, #888)' }}>
                          {String(step.summary).slice(0, 200)}
                        </div>
                      )}
                      {Boolean(step.error) && <div style={{ color: 'var(--ant-color-error, #cf1322)' }}>{String(step.error)}</div>}
                    </div>
                  ),
                }))}
              />
            </>
          )}
        </div>
      )}
    </Drawer>
  );
}
