import { useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import {
  App,
  Button,
  Drawer,
  Empty,
  Input,
  Select,
  Space,
  Spin,
  Switch,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  HistoryOutlined,
  PlusOutlined,
  SendOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import type { webhookservicev1_Webhook as Webhook } from '@/api/generated/admin/service/v1';
import {
  WEBHOOK_EVENT_OPTIONS,
  useCreateWebhook,
  useDeleteWebhook,
  useListWebhookDeliveries,
  useListWebhooks,
  useTestWebhookPing,
  useUpdateWebhook,
} from '@/api/hooks/webhook';

const { Text } = Typography;

/**
 * Webhook 管理页：内容事件外发订阅 CRUD + 测试投递 + 投递记录。
 * 事件为空数组表示订阅全部；投递带 X-Webhook-Signature: sha256=HMAC(body)。
 */
const WebhookManagement = () => {
  const { t } = useTranslation('webhook');
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(null);

  const [dataSource, setDataSource] = useState<Webhook[]>([]);
  const [filters, setFilters] = useState<{
    keyword?: string;
    event?: string;
    enabled?: string;
  }>({});

  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Webhook | undefined>();
  const [form, setForm] = useState<{
    url: string;
    secret: string;
    events: string[];
    enabled: boolean;
    description: string;
  }>({
    url: '',
    secret: '',
    events: [],
    enabled: true,
    description: '',
  });

  const [deliveriesTarget, setDeliveriesTarget] = useState<Webhook | undefined>();
  const [pingLoadingId, setPingLoadingId] = useState<string | undefined>();

  const listMutation = useListWebhooks();
  const createMutation = useCreateWebhook();
  const updateMutation = useUpdateWebhook();
  const deleteMutation = useDeleteWebhook();
  const pingMutation = useTestWebhookPing();
  const deliveriesQuery = useListWebhookDeliveries(
    { webhookId: deliveriesTarget?.id ?? null },
    { enabled: !!deliveriesTarget },
  );

  const loadItems = async () => {
    const resp = await listMutation.mutateAsync();
    const items = (resp?.items ?? []) as Webhook[];
    setDataSource(items);
    return { data: items, total: Number(resp?.total) || items.length, success: true };
  };

  const filteredData = useMemo(() => {
    const kw = (filters.keyword || '').trim().toLowerCase();
    return dataSource.filter((item) => {
      if (kw) {
        const hay = `${item.url ?? ''} ${item.description ?? ''}`.toLowerCase();
        if (!hay.includes(kw)) return false;
      }
      if (filters.event) {
        const events = item.events ?? [];
        if (events.length > 0 && !events.includes(filters.event)) return false;
      }
      if (filters.enabled === 'true' && !item.enabled) return false;
      if (filters.enabled === 'false' && item.enabled) return false;
      return true;
    });
  }, [dataSource, filters]);

  const openCreate = () => {
    setEditing(undefined);
    setForm({ url: '', secret: '', events: [], enabled: true, description: '' });
    setFormOpen(true);
  };

  const openEdit = (record: Webhook) => {
    setEditing(record);
    setForm({
      url: record.url ?? '',
      secret: record.secret ?? '',
      events: record.events ?? [],
      enabled: record.enabled ?? true,
      description: record.description ?? '',
    });
    setFormOpen(true);
  };

  const handleSave = async () => {
    const url = form.url.trim();
    if (!url) {
      message.warning(t('urlRequired'));
      return;
    }
    if (!/^https?:\/\/.+/i.test(url)) {
      message.warning(t('urlProtocolInvalid'));
      return;
    }
    try {
      if (editing?.id) {
        await updateMutation.mutateAsync({
          id: editing.id,
          data: { ...form, url },
          updateMask: 'url,secret,events,enabled,description',
        });
      } else {
        await createMutation.mutateAsync({
          data: { ...form, url },
        });
      }
      message.success(t('saveSuccess'));
      setFormOpen(false);
      await loadItems();
    } catch (error) {
      console.error('Save webhook failed:', error);
      message.error(t('saveFailed'));
    }
  };

  const handleDelete = async (record: Webhook) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      await loadItems();
    } catch (error) {
      console.error('Delete webhook failed:', error);
      message.error(t('deleteFailed'));
    }
  };

  const handleToggle = async (record: Webhook, checked: boolean) => {
    if (!record.id) return;
    try {
      await updateMutation.mutateAsync({
        id: record.id,
        data: { events: record.events ?? [], enabled: checked },
        updateMask: 'enabled',
      });
      message.success(checked ? t('statusEnabled') : t('statusDisabled'));
      await loadItems();
    } catch (error) {
      console.error('Toggle webhook failed:', error);
      message.error(t('statusToggleFailed'));
    }
  };

  const handlePing = async (record: Webhook) => {
    if (!record.id) return;
    setPingLoadingId(record.id);
    try {
      const delivery = await pingMutation.mutateAsync({ id: record.id });
      if (delivery.status === 'DELIVERY_STATUS_SUCCESS') {
        message.success(t('pingSuccess', { status: delivery.httpStatus ?? 0 }));
      } else {
        message.error(t('pingFailed', { error: delivery.error || '-' }));
      }
    } catch (error) {
      console.error('Ping webhook failed:', error);
      message.error(t('pingError'));
    } finally {
      setPingLoadingId(undefined);
    }
  };

  const columns: ProColumns<Webhook>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      search: false,
      width: 72,
      render: (_, record) => (
        <Text
          type="secondary"
          style={{
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{record.id}
        </Text>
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
      title: t('url'),
      dataIndex: 'url',
      search: false,
      width: 280,
      ellipsis: true,
      render: (_, record) =>
        record.url ? (
          <Text
            copyable={{ text: record.url }}
            ellipsis={{ tooltip: record.url }}
            onClick={() => openEdit(record)}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              fontWeight: 500,
              color: 'var(--gowind-primary-text, var(--ant-color-primary))',
              cursor: 'pointer',
              maxWidth: '100%',
            }}
          >
            {record.url}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('events'),
      dataIndex: 'events',
      width: 280,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        placeholder: t('allEvents'),
        options: WEBHOOK_EVENT_OPTIONS as unknown as { value: string; label: string }[],
      },
      render: (_, record) => {
        const events = record.events ?? [];
        if (events.length === 0) {
          return <Tag style={{ marginInlineEnd: 0 }}>{t('allEvents')}</Tag>;
        }
        return (
          <Space wrap size={[4, 4]}>
            {events.slice(0, 3).map((e) => (
              <Tag
                key={e}
                color="blue"
                style={{
                  marginInlineEnd: 0,
                  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                  fontSize: 11,
                }}
              >
                {e}
              </Tag>
            ))}
            {events.length > 3 && (
              <Tooltip title={events.slice(3).join(', ')}>
                <Tag style={{ marginInlineEnd: 0 }}>+{events.length - 3}</Tag>
              </Tooltip>
            )}
          </Space>
        );
      },
    },
    {
      title: t('enabled'),
      dataIndex: 'enabled',
      width: 90,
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
      title: t('description'),
      dataIndex: 'description',
      search: false,
      ellipsis: true,
      render: (_, record) =>
        record.description ? (
          <Tooltip title={record.description}>
            <span style={{ color: 'var(--ant-color-text-secondary)' }}>
              {record.description}
            </span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 280,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'test',
              label: t('test'),
              icon: <SendOutlined />,
              loading: pingLoadingId === record.id,
              onClick: () => handlePing(record),
            },
            {
              key: 'deliveries',
              label: t('deliveries'),
              icon: <HistoryOutlined />,
              onClick: () => setDeliveriesTarget(record),
            },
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

  const deliveries = deliveriesQuery.data?.items ?? [];

  return (
    <ContentContainer>
      <ListTable<Webhook>
        headerTitle={t('title')}
        actionRef={actionRef}
        loading={listMutation.isPending}
        rowKey="id"
        columns={columns}
        request={loadItems}
        dataSource={filteredData}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        onSubmit={(params) => {
          setFilters({
            keyword: params.keyword ? String(params.keyword) : undefined,
            event: params.events ? String(params.events) : undefined,
            enabled:
              params.enabled !== undefined && params.enabled !== null && params.enabled !== ''
                ? String(params.enabled)
                : undefined,
          });
        }}
        onReset={() => setFilters({})}
        toolBarRender={() => [
          <Button key="create" type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            {t('create')}
          </Button>,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: true,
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
        width={560}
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
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              <span style={{ color: '#ff4d4f', marginRight: 4 }}>*</span>
              {t('url')}
            </div>
            <Input
              placeholder={t('urlPlaceholderExample')}
              value={form.url}
              onChange={(e) => setForm((f) => ({ ...f, url: e.target.value }))}
              style={{
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              }}
            />
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              {t('secretLabel')}
            </div>
            <Input.Password
              placeholder={t('secretPlaceholder')}
              value={form.secret}
              onChange={(e) => setForm((f) => ({ ...f, secret: e.target.value }))}
            />
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 4 }}>
              {t('secretHint')}
            </div>
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              {t('events')}
            </div>
            <Select
              mode="multiple"
              allowClear
              placeholder={t('eventsEmptyAll')}
              value={form.events}
              options={WEBHOOK_EVENT_OPTIONS as unknown as { value: string; label: string }[]}
              onChange={(v: string[]) => setForm((f) => ({ ...f, events: v }))}
              style={{ width: '100%' }}
            />
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              {t('description')}
            </div>
            <Input.TextArea
              rows={2}
              placeholder={t('descriptionPlaceholder')}
              value={form.description}
              onChange={(e) => setForm((f) => ({ ...f, description: e.target.value }))}
            />
          </div>

          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '10px 14px',
              borderRadius: 8,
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
        </div>
      </Drawer>

      <Drawer
        open={!!deliveriesTarget}
        title={
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0 }}>
            <span>{t('deliveries')}</span>
            {deliveriesTarget?.url && (
              <Text
                type="secondary"
                ellipsis
                style={{
                  fontWeight: 400,
                  fontSize: 12,
                  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                }}
              >
                {deliveriesTarget.url}
              </Text>
            )}
          </div>
        }
        placement="right"
        width={680}
        onClose={() => setDeliveriesTarget(undefined)}
        destroyOnHidden
      >
        {deliveriesQuery.isFetching ? (
          <div style={{ textAlign: 'center', padding: '48px 0' }}>
            <Spin />
          </div>
        ) : deliveries.length === 0 ? (
          <div style={{ padding: '48px 0' }}>
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={
                <span style={{ color: 'var(--ant-color-text-secondary)' }}>
                  {t('noDeliveries')}
                </span>
              }
            />
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {deliveries.map((d) => {
              const ok = d.status === 'DELIVERY_STATUS_SUCCESS';
              return (
                <div
                  key={d.id}
                  style={{
                    padding: '10px 14px',
                    borderRadius: 8,
                    border: '1px solid var(--ant-color-border-secondary)',
                    borderLeft: `3px solid ${ok ? '#52c41a' : '#ff4d4f'}`,
                  }}
                >
                  <div
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8,
                      flexWrap: 'wrap',
                    }}
                  >
                    <Tag color={ok ? 'success' : 'error'} style={{ marginInlineEnd: 0 }}>
                      {ok ? t('statusSuccess') : t('statusFailed')}
                    </Tag>
                    <Tag
                      color="blue"
                      style={{
                        marginInlineEnd: 0,
                        fontFamily:
                          'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                        fontSize: 11,
                      }}
                    >
                      {d.event}
                    </Tag>
                    <span
                      style={{
                        fontSize: 12,
                        fontFamily:
                          'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                        fontVariantNumeric: 'tabular-nums',
                        color: 'var(--ant-color-text-secondary)',
                      }}
                    >
                      HTTP {d.httpStatus ?? 0}
                    </span>
                    <span
                      style={{
                        fontSize: 12,
                        fontVariantNumeric: 'tabular-nums',
                        color: 'var(--ant-color-text-tertiary)',
                      }}
                    >
                      {d.durationMs ?? 0}ms
                    </span>
                    <span
                      style={{
                        marginLeft: 'auto',
                        fontSize: 12,
                        fontVariantNumeric: 'tabular-nums',
                        color: 'var(--ant-color-text-tertiary)',
                      }}
                    >
                      {d.createdAt ? dayjs(d.createdAt).format('YYYY-MM-DD HH:mm:ss') : '—'}
                    </span>
                  </div>
                  {d.error && (
                    <div
                      style={{
                        marginTop: 6,
                        fontSize: 12,
                        color: 'var(--ant-color-error)',
                        fontFamily:
                          'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                        wordBreak: 'break-word',
                      }}
                    >
                      {d.error}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </Drawer>
    </ContentContainer>
  );
};

export default WebhookManagement;
