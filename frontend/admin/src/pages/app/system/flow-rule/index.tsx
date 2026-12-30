import { useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import {
  App,
  Button,
  Drawer,
  Input,
  Radio,
  Select,
  Space,
  Switch,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import type { flowservicev1_FlowRule as FlowRule } from '@/api/generated/admin/service/v1';
import {
  FLOW_EVENT_OPTIONS,
  FLOW_STATUS_CONDITION_OPTIONS,
  useCreateFlowRule,
  useDeleteFlowRule,
  useListFlowRules,
  useUpdateFlowRule,
} from '@/api/hooks/flow-rule';

/** 动作编辑模型：webhook（url+secret）/ http（method+headers+body 模板）/ notification（title/content/收件人）/ delay（seconds） */
interface FlowActionForm {
  type: 'webhook' | 'http' | 'notification' | 'delay';
  url: string;
  secret: string;
  title: string;
  content: string;
  /** 英文变体（可选）：偏好语言为英文的收件人邮件按 EN 文案渲染 */
  titleEn: string;
  contentEn: string;
  /** 收件人用户 ID 逗号分隔输入态 */
  targetUserIdsText: string;
  /** delay 动作秒数输入态 */
  secondsText: string;
  /** http 动作：方法（POST/GET）与自定义头（每行一个 Key: Value）与 body 模板（支持 {field} 快照占位符） */
  method: 'POST' | 'GET';
  headersText: string;
  body: string;
}

const emptyAction = (type: FlowActionForm['type']): FlowActionForm => ({
  type,
  url: '',
  secret: '',
  title: '',
  content: '',
  titleEn: '',
  contentEn: '',
  targetUserIdsText: '',
  secondsText: '',
  method: 'POST',
  headersText: '',
  body: '',
});

/** 结构化条件编辑模型：[{field,op,value}]，全部命中(AND)才触发 */
interface FlowConditionForm {
  field: string;
  op: string;
  value: string;
}

const serializeConditions = (conditions: FlowConditionForm[]) =>
  JSON.stringify(
    conditions
      .filter((c) => c.field.trim())
      .map((c) => ({ field: c.field.trim(), op: c.op, value: c.value })),
  );

const deserializeConditions = (conditionsJSON: string): FlowConditionForm[] => {
  try {
    const raw: unknown = JSON.parse(conditionsJSON || '[]');
    if (!Array.isArray(raw)) return [];
    return raw
      .filter(
        (c): c is Record<string, unknown> =>
          Boolean(c) && typeof c === 'object',
      )
      .map((c) => ({
        field: String(c.field ?? ''),
        op: String(c.op ?? 'eq'),
        value: String(c.value ?? ''),
      }));
  } catch {
    return [];
  }
};

const serializeActions = (actions: FlowActionForm[]) =>
  JSON.stringify(
    actions
      .map((a) => {
        if (a.type === 'webhook') {
          if (!a.url.trim()) return null;
          const out: Record<string, unknown> = {
            type: 'webhook',
            url: a.url.trim(),
          };
          if (a.secret.trim()) out.secret = a.secret.trim();
          return out;
        }
        if (a.type === 'http') {
          if (!a.url.trim()) return null;
          const headers: Record<string, string> = {};
          for (const line of a.headersText.split('\n')) {
            const idx = line.indexOf(':');
            if (idx <= 0) continue;
            const k = line.slice(0, idx).trim();
            const v = line.slice(idx + 1).trim();
            if (k && v) headers[k] = v;
          }
          const out: Record<string, unknown> = {
            type: 'http',
            url: a.url.trim(),
            method: a.method,
          };
          if (Object.keys(headers).length > 0) out.headers = headers;
          if (a.body.trim()) out.body = a.body;
          if (a.secret.trim()) out.secret = a.secret.trim();
          return out;
        }
        if (a.type === 'delay') {
          const seconds = Number(a.secondsText);
          if (!Number.isInteger(seconds) || seconds < 1) return null;
          return { type: 'delay', seconds };
        }
        const ids = a.targetUserIdsText
          .split(/[,，\s]+/)
          .map((x) => Number(x))
          .filter((x) => Number.isInteger(x) && x > 0);
        if (!a.title.trim() || !a.content.trim() || ids.length === 0) return null;
        const out: Record<string, unknown> = {
          type: 'notification',
          title: a.title.trim(),
          content: a.content.trim(),
          target_user_ids: ids,
        };
        // 英文变体（可选）：两者齐备才携带
        if (a.titleEn.trim() && a.contentEn.trim()) {
          out.title_en = a.titleEn.trim();
          out.content_en = a.contentEn.trim();
        }
        return out;
      })
      .filter(Boolean),
  );

const deserializeActions = (actionsJSON: string): FlowActionForm[] => {
  try {
    const raw: unknown = JSON.parse(actionsJSON || '[]');
    if (!Array.isArray(raw)) return [];
    return raw
      .filter(
        (a): a is Record<string, unknown> =>
          Boolean(a) && typeof a === 'object',
      )
      .map((a) => {
        const type =
          a.type === 'notification'
            ? 'notification'
            : a.type === 'delay'
              ? 'delay'
              : a.type === 'http'
                ? 'http'
                : 'webhook';
        const headers = a.headers as Record<string, unknown> | undefined;
        return {
          type,
          url: String(a.url ?? ''),
          secret: String(a.secret ?? ''),
          title: String(a.title ?? ''),
          content: String(a.content ?? ''),
          titleEn: String(a.title_en ?? ''),
          contentEn: String(a.content_en ?? ''),
          targetUserIdsText: Array.isArray(a.target_user_ids)
            ? (a.target_user_ids as unknown[]).map(String).join(',')
            : '',
          secondsText:
            a.type === 'delay' && Number.isFinite(Number(a.seconds))
              ? String(a.seconds)
              : '',
          method: a.method === 'GET' ? 'GET' : 'POST',
          headersText: headers
            ? Object.entries(headers)
                .map(([k, v]) => `${k}: ${String(v)}`)
                .join('\n')
            : '',
          body: String(a.body ?? ''),
        };
      });
  } catch {
    return [];
  }
};

/** 动作链编辑器：主链与条件不满足分支共用（addLabel 撑三条添加按钮文案） */
const ActionEditor = ({
  actions,
  onChange,
}: {
  actions: FlowActionForm[];
  onChange: (next: FlowActionForm[]) => void;
}) => {
  const { t } = useTranslation('flow-rule');
  return (
    <>
      {actions.map((a, i) => {
        const patch = (part: Partial<FlowActionForm>) =>
          onChange(actions.map((x, j) => (j === i ? { ...x, ...part } : x)));
        return (
          <div
            key={i}
            style={{
              border: '1px solid var(--ant-color-border-secondary)',
              borderRadius: 8,
              padding: 12,
            }}
          >
            <Space
              style={{ width: '100%', justifyContent: 'space-between', marginBottom: 8 }}
            >
              <Select
                value={a.type}
                options={[
                  { value: 'webhook', label: t('actionWebhook') },
                  { value: 'http', label: t('actionHttp') },
                  { value: 'notification', label: t('actionNotification') },
                  { value: 'delay', label: t('actionDelay') },
                ]}
                onChange={(v: FlowActionForm['type']) =>
                  onChange(actions.map((x, j) => (j === i ? { ...emptyAction(v) } : x)))
                }
                style={{ width: 160 }}
              />
              <Button
                icon={<DeleteOutlined />}
                disabled={actions.length <= 1}
                onClick={() => onChange(actions.filter((_, j) => j !== i))}
              />
            </Space>
            {a.type === 'webhook' ? (
              <Space direction="vertical" style={{ width: '100%' }} size={6}>
                <Input
                  placeholder={t('webhookUrlPlaceholder')}
                  value={a.url}
                  onChange={(e) => patch({ url: e.target.value })}
                />
                <Input.Password
                  placeholder={t('webhookSecretPlaceholder')}
                  value={a.secret}
                  onChange={(e) => patch({ secret: e.target.value })}
                />
              </Space>
            ) : a.type === 'http' ? (
              <Space direction="vertical" style={{ width: '100%' }} size={6}>
                <Space.Compact block>
                  <Select
                    value={a.method}
                    options={[
                      { value: 'POST', label: 'POST' },
                      { value: 'GET', label: 'GET' },
                    ]}
                    onChange={(v: 'POST' | 'GET') => patch({ method: v })}
                    style={{ width: 100 }}
                  />
                  <Input
                    placeholder={t('httpUrlPlaceholder')}
                    value={a.url}
                    onChange={(e) => patch({ url: e.target.value })}
                  />
                </Space.Compact>
                <Input.Password
                  placeholder={t('webhookSecretPlaceholder')}
                  value={a.secret}
                  onChange={(e) => patch({ secret: e.target.value })}
                />
                <Input.TextArea
                  placeholder={t('httpHeadersPlaceholder')}
                  value={a.headersText}
                  rows={2}
                  onChange={(e) => patch({ headersText: e.target.value })}
                />
                <Input.TextArea
                  placeholder={t('httpBodyPlaceholder')}
                  value={a.body}
                  rows={3}
                  onChange={(e) => patch({ body: e.target.value })}
                />
              </Space>
            ) : a.type === 'delay' ? (
              <Input
                type="number"
                min={1}
                placeholder={t('delaySecondsPlaceholder')}
                value={a.secondsText}
                onChange={(e) => patch({ secondsText: e.target.value })}
              />
            ) : (
              <Space direction="vertical" style={{ width: '100%' }} size={6}>
                <Input
                  placeholder={t('notifyTitlePlaceholder')}
                  value={a.title}
                  onChange={(e) => patch({ title: e.target.value })}
                />
                <Input.TextArea
                  placeholder={t('notifyContentPlaceholder')}
                  value={a.content}
                  rows={3}
                  onChange={(e) => patch({ content: e.target.value })}
                />
                <Input
                  placeholder={t('notifyRecipientsPlaceholder')}
                  value={a.targetUserIdsText}
                  onChange={(e) => patch({ targetUserIdsText: e.target.value })}
                />
                <Input
                  placeholder={t('notifyTitleEnPlaceholder')}
                  value={a.titleEn}
                  onChange={(e) => patch({ titleEn: e.target.value })}
                />
                <Input.TextArea
                  placeholder={t('notifyContentEnPlaceholder')}
                  value={a.contentEn}
                  rows={2}
                  onChange={(e) => patch({ contentEn: e.target.value })}
                />
              </Space>
            )}
          </div>
        );
      })}
      <Space.Compact block>
        <Button
          block
          type="dashed"
          icon={<PlusOutlined />}
          onClick={() => onChange([...actions, emptyAction('webhook')])}
        >
          {t('addWebhookAction')}
        </Button>
        <Button
          block
          type="dashed"
          icon={<PlusOutlined />}
          onClick={() => onChange([...actions, emptyAction('notification')])}
        >
          {t('addNotificationAction')}
        </Button>
        <Button
          block
          type="dashed"
          icon={<PlusOutlined />}
          onClick={() => onChange([...actions, emptyAction('http')])}
        >
          {t('addHttpAction')}
        </Button>
        <Button
          block
          type="dashed"
          icon={<PlusOutlined />}
          onClick={() => onChange([...actions, emptyAction('delay')])}
        >
          {t('addDelayAction')}
        </Button>
      </Space.Compact>
    </>
  );
};

/**
 * 自动化 Flow 规则管理页：内容事件/定时（cron）→ 条件（状态等值 + 结构化
 * 字段条件组，AND 语义）→ 动作链。动作支持 webhook（HMAC 签名投递）、http
 * （自定义方法/头/body 模板，{field} 快照占位符）、notification（站内信）
 * 与 delay（延时后由后台任务接续剩余动作）；条件不满足分支（elseActions）
 * 可配置另一组动作；定时规则的触发事件/条件不生效。命中次数为观测字段。
 */
const FlowRuleManagement = () => {
  const { t } = useTranslation('flow-rule');
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(null);

  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<FlowRule | undefined>();
  const [filters, setFilters] = useState<{
    keyword?: string;
    triggerType?: string;
    enabled?: string;
  }>({});
  const [form, setForm] = useState<{
    name: string;
    /** 触发方式：event=内容事件 / cron=定时（triggerCron 非空） */
    triggerType: 'event' | 'cron';
    triggerEvent: string;
    triggerCron: string;
    conditionStatus: string;
    /** 结构化字段条件组（快照字段级 AND 匹配；空=无条件） */
    conditions: FlowConditionForm[];
    actions: FlowActionForm[];
    /** 条件不满足分支：开启后编辑 elseActions（提交为空串即清除） */
    hasElse: boolean;
    elseActions: FlowActionForm[];
    enabled: boolean;
  }>({
    name: '',
    triggerType: 'event',
    triggerEvent: '',
    triggerCron: '',
    conditionStatus: '',
    conditions: [],
    actions: [emptyAction('webhook')],
    hasElse: false,
    elseActions: [emptyAction('webhook')],
    enabled: true,
  });

  const listQuery = useListFlowRules();
  const createMutation = useCreateFlowRule();
  const updateMutation = useUpdateFlowRule();
  const deleteMutation = useDeleteFlowRule();

  const dataSource = useMemo(
    () => (listQuery.data?.items ?? []) as FlowRule[],
    [listQuery.data],
  );

  const filteredData = useMemo(() => {
    const kw = (filters.keyword || '').trim().toLowerCase();
    return dataSource.filter((item) => {
      if (kw) {
        const hay = `${item.name ?? ''} ${item.triggerEvent ?? ''} ${item.triggerCron ?? ''}`.toLowerCase();
        if (!hay.includes(kw)) return false;
      }
      if (filters.triggerType === 'cron' && !item.triggerCron) return false;
      if (filters.triggerType === 'event' && item.triggerCron) return false;
      if (filters.enabled === 'true' && !item.enabled) return false;
      if (filters.enabled === 'false' && item.enabled) return false;
      return true;
    });
  }, [dataSource, filters]);

  const reload = () => listQuery.refetch();

  const openCreate = () => {
    setEditing(undefined);
    setForm({
      name: '',
      triggerType: 'event',
      triggerEvent: 'post.published',
      triggerCron: '',
      conditionStatus: '',
      conditions: [],
      actions: [emptyAction('webhook')],
      hasElse: false,
      elseActions: [emptyAction('webhook')],
      enabled: true,
    });
    setFormOpen(true);
  };

  const openEdit = (record: FlowRule) => {
    setEditing(record);
    const triggerCron = record.triggerCron ?? '';
    const elseActions = deserializeActions(record.elseActions ?? '');
    setForm({
      name: record.name ?? '',
      triggerType: triggerCron ? 'cron' : 'event',
      triggerEvent: record.triggerEvent ?? 'post.published',
      triggerCron,
      conditionStatus: record.conditionStatus ?? '',
      conditions: deserializeConditions(record.conditions ?? ''),
      actions:
        deserializeActions(record.actions ?? '').length > 0
          ? deserializeActions(record.actions ?? '')
          : [emptyAction('webhook')],
      hasElse: elseActions.length > 0,
      elseActions: elseActions.length > 0 ? elseActions : [emptyAction('webhook')],
      enabled: record.enabled ?? true,
    });
    setFormOpen(true);
  };

  const handleSave = async () => {
    if (!form.name.trim()) {
      message.warning(t('nameRequired'));
      return;
    }
    const isCron = form.triggerType === 'cron';
    if (isCron) {
      if (!form.triggerCron.trim()) {
        message.warning(t('cronRequired'));
        return;
      }
    }
    const actions = serializeActions(form.actions);
    if (!Array.isArray(JSON.parse(actions)) || (JSON.parse(actions) as unknown[]).length === 0) {
      message.warning(t('actionRequired'));
      return;
    }
    let elseActions = '';
    if (form.hasElse) {
      elseActions = serializeActions(form.elseActions);
      if ((JSON.parse(elseActions) as unknown[]).length === 0) {
        message.warning(t('elseActionRequired'));
        return;
      }
    }
    const payload = {
      name: form.name.trim(),
      triggerEvent: form.triggerEvent,
      triggerCron: isCron ? form.triggerCron.trim() : undefined,
      conditionStatus: form.conditionStatus || undefined,
      conditions: serializeConditions(form.conditions),
      actions,
      // 空串=清除 else 分支（update_mask 含 elseActions 时按空串落库）
      elseActions: form.hasElse ? elseActions : '',
      enabled: form.enabled,
    };
    try {
      if (editing?.id) {
        await updateMutation.mutateAsync({
          id: editing.id,
          data: payload,
          updateMask:
            'name,triggerEvent,triggerCron,conditionStatus,conditions,actions,elseActions,enabled',
        });
      } else {
        await createMutation.mutateAsync({ data: payload });
      }
      message.success(t('saveSuccess'));
      setFormOpen(false);
      await reload();
    } catch (error) {
      console.error('Save flow rule failed:', error);
    }
  };

  const handleDelete = async (record: FlowRule) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      await reload();
    } catch (error) {
      console.error('Delete flow rule failed:', error);
    }
  };

  const handleToggle = async (record: FlowRule, checked: boolean) => {
    if (!record.id) return;
    try {
      await updateMutation.mutateAsync({
        id: record.id,
        data: { enabled: checked },
        updateMask: 'enabled',
      });
      message.success(checked ? t('statusEnabled') : t('statusDisabled'));
      await reload();
    } catch (error) {
      console.error('Toggle flow rule failed:', error);
      message.error(t('statusToggleFailed'));
    }
  };

  const columns: ProColumns<FlowRule>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      search: false,
      width: 72,
      render: (_, record) => (
        <Typography.Text
          type="secondary"
          style={{
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{record.id}
        </Typography.Text>
      ),
    },
    {
      title: t('keyword'),
      dataIndex: 'keyword',
      hideInTable: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('keywordPlaceholder'),
      },
    },
    {
      title: t('name'),
      dataIndex: 'name',
      search: false,
      width: 200,
      ellipsis: true,
      render: (_, record) => (
        <a
          onClick={() => openEdit(record)}
          style={{
            color: 'var(--gowind-primary-text, var(--ant-color-primary))',
            fontWeight: 500,
          }}
        >
          {record.name || '—'}
        </a>
      ),
    },
    {
      title: t('trigger'),
      dataIndex: 'triggerType',
      width: 190,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        placeholder: t('allTriggerTypes'),
        options: [
          { value: 'event', label: t('triggerTypeEvent') },
          { value: 'cron', label: t('triggerTypeCron') },
        ],
      },
      render: (_, record) =>
        record.triggerCron ? (
          <Tag
            color="purple"
            style={{
              marginInlineEnd: 0,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 11,
            }}
          >
            {`cron: ${record.triggerCron}`}
          </Tag>
        ) : (
          <Tag
            color="blue"
            style={{
              marginInlineEnd: 0,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 11,
            }}
          >
            {record.triggerEvent}
          </Tag>
        ),
    },
    {
      title: t('conditionStatus'),
      dataIndex: 'conditionStatus',
      search: false,
      width: 220,
      render: (_, record) => {
        const statusOpt = FLOW_STATUS_CONDITION_OPTIONS.find(
          (o) => o.value === record.conditionStatus,
        );
        const statusLabel = statusOpt ? t(statusOpt.labelKey) : record.conditionStatus;
        const statusColor = record.conditionStatus?.endsWith('_PUBLISHED')
          ? 'green'
          : record.conditionStatus?.endsWith('_SCHEDULED')
            ? 'purple'
            : record.conditionStatus?.endsWith('_DRAFT')
              ? 'default'
              : 'orange';
        const statusTag = record.conditionStatus ? (
          <Tooltip key="status" title={record.conditionStatus}>
            <Tag color={statusColor} style={{ marginInlineEnd: 0 }}>
              {statusLabel}
            </Tag>
          </Tooltip>
        ) : null;
        const condTags = deserializeConditions(record.conditions ?? '').map(
          (c, i) => (
            <Tag key={`c${i}`} color="gold" style={{ marginInlineEnd: 0 }}>
              {`${c.field} ${c.op} ${c.value}`}
            </Tag>
          ),
        );
        if (!statusTag && condTags.length === 0) {
          return <Tag style={{ marginInlineEnd: 0 }}>{t('noCondition')}</Tag>;
        }
        return (
          <Space wrap size={[4, 4]}>
            {statusTag}
            {condTags}
          </Space>
        );
      },
    },
    {
      title: t('actions'),
      dataIndex: 'actions',
      search: false,
      ellipsis: true,
      render: (_, record) => {
        const actions = deserializeActions(record.actions ?? '');
        if (actions.length === 0 && !record.elseActions) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        return (
          <Space wrap size={[4, 4]}>
            {actions.map((a, i) => {
              const label =
                a.type === 'webhook'
                  ? `${t('actionWebhook')}: ${a.url}`
                  : a.type === 'http'
                    ? `${t('actionHttp')}: ${a.url}`
                    : a.type === 'delay'
                      ? `${t('actionDelay')}: ${a.secondsText}s`
                      : `${t('actionNotification')}: ${a.title}`;
              return (
                <Tooltip key={i} title={label}>
                  <Tag
                    color={
                      a.type === 'webhook'
                        ? 'blue'
                        : a.type === 'http'
                          ? 'geekblue'
                          : a.type === 'delay'
                            ? 'purple'
                            : 'green'
                    }
                    style={{
                      marginInlineEnd: 0,
                      maxWidth: 260,
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                    }}
                  >
                    {label}
                  </Tag>
                </Tooltip>
              );
            })}
            {record.elseActions ? (
              <Tag color="red" style={{ marginInlineEnd: 0 }}>
                {t('elseBranchTag')}
              </Tag>
            ) : null}
          </Space>
        );
      },
    },
    {
      title: t('matchCount'),
      dataIndex: 'matchCount',
      search: false,
      width: 96,
      align: 'right',
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums', fontWeight: 500 }}>
          {Number(record.matchCount || 0).toLocaleString()}
        </span>
      ),
    },
    {
      title: t('enabled'),
      dataIndex: 'enabled',
      width: 92,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        placeholder: t('allStatuses'),
        options: [
          { value: 'true', label: t('statusEnabled') },
          { value: 'false', label: t('statusDisabled') },
        ],
      },
      render: (_, record) => (
        <Switch
          size="small"
          checkedChildren={t('switchOn')}
          unCheckedChildren={t('switchOff')}
          checked={record.enabled ?? false}
          onChange={(checked) => handleToggle(record, checked)}
        />
      ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 164,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => openEdit(record),
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: { title: t('deleteConfirm') },
              onClick: () => handleDelete(record),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer>
      <ListTable<FlowRule>
        headerTitle={t('title')}
        actionRef={actionRef}
        loading={listQuery.isPending}
        rowKey="id"
        columns={columns}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        onSubmit={(params) => {
          setFilters({
            keyword: params.keyword ? String(params.keyword) : undefined,
            triggerType: params.triggerType ? String(params.triggerType) : undefined,
            enabled:
              params.enabled !== undefined && params.enabled !== null && params.enabled !== ''
                ? String(params.enabled)
                : undefined,
          });
        }}
        onReset={() => setFilters({})}
        request={async () => {
          const resp = await listQuery.refetch();
          const items = (resp.data?.items ?? []) as FlowRule[];
          return { data: items, total: Number(resp.data?.total) || items.length, success: true };
        }}
        dataSource={filteredData}
        toolBarRender={() => [
          <Button key="create" type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            {t('create')}
          </Button>,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: () => void reload(),
        }}
        size="small"
        cardBordered={false}
        scroll={{ x: 1180 }}
        pagination={{ pageSize: 10, showSizeChanger: true }}
      />

      <Drawer
        open={formOpen}
        title={editing ? t('edit') : t('create')}
        placement="right"
        width={680}
        onClose={() => setFormOpen(false)}
        destroyOnHidden
        footer={
          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
            <Button onClick={() => setFormOpen(false)}>
              {t('common:button.cancel')}
            </Button>
            <Button
              type="primary"
              loading={createMutation.isPending || updateMutation.isPending}
              onClick={handleSave}
            >
              {t('common:button.submit')}
            </Button>
          </div>
        }
      >
        <Space orientation="vertical" style={{ width: '100%' }} size={14}>
          <div
            style={{
              padding: '14px 16px',
              borderRadius: 10,
              border: '1px solid var(--ant-color-border-secondary)',
              display: 'flex',
              flexDirection: 'column',
              gap: 12,
            }}
          >
            <div style={{ fontSize: 13, fontWeight: 600 }}>{t('basicAndTrigger')}</div>
            <Input
              placeholder={t('namePlaceholder')}
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
            />
            <Radio.Group
              value={form.triggerType}
              onChange={(e) =>
                setForm((f) => ({ ...f, triggerType: e.target.value }))
              }
            >
              <Radio.Button value="event">{t('triggerTypeEvent')}</Radio.Button>
              <Radio.Button value="cron">{t('triggerTypeCron')}</Radio.Button>
            </Radio.Group>
            {form.triggerType === 'event' ? (
              <Select
                placeholder={t('triggerEventPlaceholder')}
                value={form.triggerEvent}
                options={FLOW_EVENT_OPTIONS}
                onChange={(v: string) => setForm((f) => ({ ...f, triggerEvent: v }))}
                style={{ width: '100%' }}
              />
            ) : (
              <Input
                placeholder={t('triggerCronPlaceholder')}
                value={form.triggerCron}
                onChange={(e) => setForm((f) => ({ ...f, triggerCron: e.target.value }))}
                style={{
                  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                }}
              />
            )}
            {form.triggerType === 'event' && (
              <Select
                allowClear
                placeholder={t('conditionStatusPlaceholder')}
                value={form.conditionStatus || undefined}
                options={FLOW_STATUS_CONDITION_OPTIONS.map((o) => ({
                  value: o.value,
                  label: t(o.labelKey),
                }))}
                onChange={(v?: string) => setForm((f) => ({ ...f, conditionStatus: v ?? '' }))}
                style={{ width: '100%' }}
              />
            )}
          </div>

          {form.triggerType === 'event' && (
            <div>
              <div style={{ marginBottom: 8 }}>
                <Tag color="orange">{t('conditionsTitle')}</Tag>
                <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                  {t('conditionsHint')}
                </Typography.Text>
              </div>
              {form.conditions.map((c, i) => (
                <Space.Compact key={i} block style={{ marginBottom: 6 }}>
                  <Input
                    placeholder={t('conditionFieldPlaceholder')}
                    value={c.field}
                    style={{ width: '38%' }}
                    onChange={(e) =>
                      setForm((f) => ({
                        ...f,
                        conditions: f.conditions.map((x, j) =>
                          j === i ? { ...x, field: e.target.value } : x,
                        ),
                      }))
                    }
                  />
                  <Select
                    value={c.op}
                    options={[
                      { value: 'eq', label: t('conditionOpEq') },
                      { value: 'ne', label: t('conditionOpNe') },
                      { value: 'contains', label: t('conditionOpContains') },
                      { value: 'in', label: t('conditionOpIn') },
                    ]}
                    onChange={(v: string) =>
                      setForm((f) => ({
                        ...f,
                        conditions: f.conditions.map((x, j) =>
                          j === i ? { ...x, op: v } : x,
                        ),
                      }))
                    }
                    style={{ width: '27%' }}
                  />
                  <Input
                    placeholder={t('conditionValuePlaceholder')}
                    value={c.value}
                    style={{ width: '27%' }}
                    onChange={(e) =>
                      setForm((f) => ({
                        ...f,
                        conditions: f.conditions.map((x, j) =>
                          j === i ? { ...x, value: e.target.value } : x,
                        ),
                      }))
                    }
                  />
                  <Button
                    icon={<DeleteOutlined />}
                    style={{ width: '8%' }}
                    onClick={() =>
                      setForm((f) => ({
                        ...f,
                        conditions: f.conditions.filter((_, j) => j !== i),
                      }))
                    }
                  />
                </Space.Compact>
              ))}
              <Button
                block
                type="dashed"
                icon={<PlusOutlined />}
                onClick={() =>
                  setForm((f) => ({
                    ...f,
                    conditions: [...f.conditions, { field: '', op: 'eq', value: '' }],
                  }))
                }
              >
                {t('addCondition')}
              </Button>
            </div>
          )}

          <div>
            <div style={{ marginBottom: 8 }}>
              <Tag color="green">{t('matchedBranchTitle')}</Tag>
            </div>
            <ActionEditor
              actions={form.actions}
              onChange={(actions) => setForm((f) => ({ ...f, actions }))}
            />
          </div>

          {form.triggerType === 'event' && (
            <div>
              <Space style={{ marginBottom: 8 }}>
                <Switch
                  size="small"
                  checked={form.hasElse}
                  onChange={(v) => setForm((f) => ({ ...f, hasElse: v }))}
                />
                <Tag color={form.hasElse ? 'red' : 'default'}>{t('elseBranchTitle')}</Tag>
              </Space>
              {form.hasElse && (
                <ActionEditor
                  actions={form.elseActions}
                  onChange={(elseActions) => setForm((f) => ({ ...f, elseActions }))}
                />
              )}
            </div>
          )}

          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '10px 14px',
              borderRadius: 10,
              border: '1px solid var(--ant-color-border-secondary)',
            }}
          >
            <div>
              <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
                {t('enabled')}
              </div>
              <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
                {t('enabledHint')}
              </div>
            </div>
            <Switch
              checked={form.enabled}
              onChange={(v) => setForm((f) => ({ ...f, enabled: v }))}
            />
          </div>
        </Space>
      </Drawer>
    </ContentContainer>
  );
};

export default FlowRuleManagement;
