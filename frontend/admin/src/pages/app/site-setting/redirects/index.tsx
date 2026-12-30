import { useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { App, Button, Drawer, Input, Select, Switch, Tag, Tooltip, Typography } from 'antd';
import {
  ArrowRightOutlined,
  DeleteOutlined,
  DownloadOutlined,
  EditOutlined,
  FileTextOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import TableActions from '@/components/common/TableActions';
import { PaginationQuery } from '@/core';
import ListTable from '@/components/common/ListTable';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import type { contentservicev1_Redirect as Redirect } from '@/api/generated/admin/service/v1';
import {
  redirectsToNginxMap,
  useCreateRedirect,
  useDeleteRedirect,
  useRedirectsList,
  useUpdateRedirect,
} from '@/api/hooks/redirect';

const { Text } = Typography;

const STATUS_CODE_OPTIONS = [
  { value: 301, label: '301 · 永久重定向' },
  { value: 302, label: '302 · 临时重定向' },
  { value: 307, label: '307 · 临时（保留方法）' },
  { value: 308, label: '308 · 永久（保留方法）' },
];

const STATUS_CODE_COLOR: Record<number, string> = {
  301: 'blue',
  302: 'orange',
  307: 'gold',
  308: 'geekblue',
};

/**
 * URL 重定向管理页：SEO 迁移/短链。
 * 消费面：C 端路由中间件查 /app/v1/redirects 做 3xx；nginx/CDN 用导出的
 * map 配置做边缘层直跳（导出文件按注释 include 即可）。
 */
const RedirectManagement = () => {
  const { t } = useTranslation('redirect');
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(null);

  const [items, setItems] = useState<Redirect[]>([]);
  const [filters, setFilters] = useState<{
    keyword?: string;
    statusCode?: number;
    enabled?: string;
  }>({});
  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Redirect | undefined>();
  const [form, setForm] = useState<{
    fromPath: string;
    toUrl: string;
    statusCode: number;
    enabled: boolean;
    description: string;
  }>({ fromPath: '', toUrl: '', statusCode: 301, enabled: true, description: '' });

  const listMutation = useRedirectsList();
  const createMutation = useCreateRedirect();
  const updateMutation = useUpdateRedirect();
  const deleteMutation = useDeleteRedirect();

  const loadItems = async () => {
    const q = new PaginationQuery({
      paging: { page: 1, pageSize: 500 },
      orderBy: ['-id'],
    });
    const resp = await listMutation.mutateAsync(q);
    const list = (resp?.items ?? []) as Redirect[];
    setItems(list);
    return list;
  };

  const filteredItems = useMemo(() => {
    const kw = (filters.keyword || '').trim().toLowerCase();
    return items.filter((item) => {
      if (kw) {
        const hay = `${item.fromPath ?? ''} ${item.toUrl ?? ''} ${item.description ?? ''}`.toLowerCase();
        if (!hay.includes(kw)) return false;
      }
      if (filters.statusCode !== undefined && item.statusCode !== filters.statusCode) {
        return false;
      }
      if (filters.enabled === 'true' && !item.enabled) return false;
      if (filters.enabled === 'false' && item.enabled) return false;
      return true;
    });
  }, [items, filters]);

  const openCreate = () => {
    setEditing(undefined);
    setForm({ fromPath: '', toUrl: '', statusCode: 301, enabled: true, description: '' });
    setFormOpen(true);
  };

  const openEdit = (record: Redirect) => {
    setEditing(record);
    setForm({
      fromPath: record.fromPath ?? '',
      toUrl: record.toUrl ?? '',
      statusCode: record.statusCode ?? 301,
      enabled: record.enabled ?? true,
      description: record.description ?? '',
    });
    setFormOpen(true);
  };

  const handleSave = async () => {
    const fromPath = form.fromPath.trim();
    const toUrl = form.toUrl.trim();
    if (!fromPath || !toUrl) {
      message.warning(t('requiredFields'));
      return;
    }
    if (!fromPath.startsWith('/')) {
      message.warning('源路径需以 / 开头，例如 /old-blog');
      return;
    }
    try {
      if (editing?.id) {
        await updateMutation.mutateAsync({
          id: editing.id,
          data: { ...form, fromPath, toUrl },
          updateMask: 'fromPath,toUrl,statusCode,enabled,description',
        });
      } else {
        await createMutation.mutateAsync({
          data: { ...form, fromPath, toUrl },
        });
      }
      message.success(t('saveSuccess'));
      setFormOpen(false);
      await loadItems();
    } catch (error) {
      console.error('Save redirect failed:', error);
      message.error('保存失败');
    }
  };

  const handleDelete = async (record: Redirect) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      await loadItems();
    } catch (error) {
      console.error('Delete redirect failed:', error);
      message.error('删除失败');
    }
  };

  const download = (content: string, filename: string, mime: string) => {
    const blob = new Blob([content], { type: mime });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
  };

  const columns: ProColumns<Redirect>[] = [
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
      title: '关键词',
      dataIndex: 'keyword',
      hideInTable: true,
      fieldProps: {
        allowClear: true,
        placeholder: '搜源路径 / 目标地址 / 备注',
      },
    },
    {
      title: t('fromPath'),
      dataIndex: 'fromPath',
      search: false,
      width: 220,
      ellipsis: true,
      render: (_, record) =>
        record.fromPath ? (
          <Text
            copyable={{ text: record.fromPath }}
            ellipsis={{ tooltip: record.fromPath }}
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
            {record.fromPath}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('toUrl'),
      dataIndex: 'toUrl',
      search: false,
      width: 280,
      ellipsis: true,
      render: (_, record) =>
        record.toUrl ? (
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, maxWidth: '100%' }}>
            <ArrowRightOutlined
              style={{ fontSize: 11, color: 'var(--ant-color-text-quaternary)', flexShrink: 0 }}
            />
            <Text
              copyable={{ text: record.toUrl }}
              ellipsis={{ tooltip: record.toUrl }}
              style={{
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                fontSize: 12,
                color: 'var(--ant-color-text-secondary)',
                maxWidth: '100%',
              }}
            >
              {record.toUrl}
            </Text>
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('statusCode'),
      dataIndex: 'statusCode',
      width: 100,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        placeholder: '全部状态码',
        options: STATUS_CODE_OPTIONS,
      },
      render: (_, record) => {
        const code = Number(record.statusCode ?? 301);
        return (
          <Tag
            color={STATUS_CODE_COLOR[code] ?? 'default'}
            style={{
              marginInlineEnd: 0,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontWeight: 500,
            }}
          >
            {code}
          </Tag>
        );
      },
    },
    {
      title: t('enabled'),
      dataIndex: 'enabled',
      width: 92,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        placeholder: '全部状态',
        options: [
          { value: 'true', label: '已启用' },
          { value: 'false', label: '已禁用' },
        ],
      },
      render: (_, record) => (
        <Switch
          size="small"
          checkedChildren="开"
          unCheckedChildren="关"
          checked={record.enabled ?? false}
          onChange={async (checked) => {
            if (!record.id) return;
            try {
              await updateMutation.mutateAsync({
                id: record.id,
                data: { enabled: checked },
                updateMask: 'enabled',
              });
              message.success(checked ? '已启用' : '已禁用');
              await loadItems();
            } catch (error) {
              console.error('Toggle redirect failed:', error);
              message.error('状态更新失败');
            }
          }}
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
      <ListTable<Redirect>
        headerTitle={t('title')}
        actionRef={actionRef}
        loading={listMutation.isPending}
        rowKey="id"
        columns={columns}
        dataSource={filteredItems}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        onSubmit={(params) => {
          setFilters({
            keyword: params.keyword ? String(params.keyword) : undefined,
            statusCode:
              params.statusCode !== undefined && params.statusCode !== null && params.statusCode !== ''
                ? Number(params.statusCode)
                : undefined,
            enabled:
              params.enabled !== undefined && params.enabled !== null && params.enabled !== ''
                ? String(params.enabled)
                : undefined,
          });
        }}
        onReset={() => setFilters({})}
        request={async () => {
          try {
            const data = await loadItems();
            return { data, total: data.length, success: true };
          } catch (error) {
            console.error('Load redirects failed:', error);
            return { data: [], total: 0, success: false };
          }
        }}
        toolBarRender={() => [
          <Button
            key="nginx"
            icon={<DownloadOutlined />}
            onClick={() => {
              download(
                redirectsToNginxMap(items),
                'redirects-nginx.conf',
                'text/plain;charset=utf-8',
              );
            }}
          >
            {t('exportNginx')}
          </Button>,
          <Button
            key="json"
            icon={<FileTextOutlined />}
            onClick={() => {
              download(
                JSON.stringify({ version: 1, redirects: items }, null, 2),
                'redirects.json',
                'application/json',
              );
            }}
          >
            {t('exportJson')}
          </Button>,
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
        scroll={{ x: 1120 }}
        pagination={{ pageSize: 20, showSizeChanger: true, showQuickJumper: true }}
      />

      <Drawer
        open={formOpen}
        title={editing ? t('edit') : t('create')}
        placement="right"
        width={520}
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
              {t('fromPath')}
            </div>
            <Input
              placeholder="如 /old-blog（需以 / 开头）"
              value={form.fromPath}
              onChange={(e) => setForm((f) => ({ ...f, fromPath: e.target.value }))}
              style={{
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              }}
            />
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              <span style={{ color: '#ff4d4f', marginRight: 4 }}>*</span>
              {t('toUrl')}
            </div>
            <Input
              placeholder="如 /posts 或 https://example.com/target"
              value={form.toUrl}
              onChange={(e) => setForm((f) => ({ ...f, toUrl: e.target.value }))}
              style={{
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              }}
            />
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              {t('statusCode')}
            </div>
            <Select
              value={form.statusCode}
              options={STATUS_CODE_OPTIONS}
              onChange={(v: number) => setForm((f) => ({ ...f, statusCode: v }))}
              style={{ width: '100%' }}
            />
          </div>

          <div>
            <div style={{ fontSize: 13, fontWeight: 500, marginBottom: 6 }}>
              {t('description')}
            </div>
            <Input.TextArea
              rows={2}
              placeholder="简要说明跳转原因，如 SEO 迁移或活动短链"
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
                关闭后该规则暂存不生效，也不会进入 nginx 导出映射
              </div>
            </div>
            <Switch
              checked={form.enabled}
              onChange={(v) => setForm((f) => ({ ...f, enabled: v }))}
            />
          </div>
        </div>
      </Drawer>
    </ContentContainer>
  );
};

export default RedirectManagement;
