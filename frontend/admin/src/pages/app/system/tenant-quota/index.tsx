import { useEffect, useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import {
  App,
  Button,
  Col,
  Drawer,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Row,
  Select,
  Space,
  Tag,
  Tooltip,
} from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import type { identityservicev1_TenantQuota as TenantQuota } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@/core';
import {
  fetchListTenantQuotas,
  useApplyQuotaPlan,
  useCreateQuotaPlan,
  useDeleteQuotaPlan,
  useDeleteTenantQuota,
  useListQuotaPlans,
} from '@/api/hooks/tenant-quota';
import { fetchListTenants } from '@/api/hooks/tenant';
import { formatBytes } from '@/utils';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import TenantQuotaDrawer from './components/TenantQuotaDrawer';

// 从未知错误对象取本地化 message（request-client 拦截器已把 reason 译文写进 message）
const errMessage = (error: unknown, fallback: string): string => {
  if (error && typeof error === 'object' && 'message' in error) {
    const m = (error as { message?: unknown }).message;
    if (typeof m === 'string' && m) return m;
  }
  return fallback;
};

const QUOTA_TYPES = ['USER_LIMIT', 'STORAGE', 'API_CALL', 'AI_TOKENS'] as const;

const QUOTA_TYPE_META: Record<string, { labelKey: string; color: string; unitKey?: string; rawUnit?: string }> = {
  USER_LIMIT: { labelKey: 'quotaTypeMap.USER_LIMIT', color: 'blue', unitKey: 'unitUser' },
  STORAGE: { labelKey: 'quotaTypeMap.STORAGE', color: 'cyan' },
  API_CALL: { labelKey: 'quotaTypeMap.API_CALL', color: 'geekblue', unitKey: 'unitCall' },
  AI_TOKENS: { labelKey: 'quotaTypeMap.AI_TOKENS', color: 'purple', rawUnit: 'tokens' },
};

function formatQuotaLimit(type: string, value: number, unit?: string) {
  if (type === 'STORAGE') {
    return (
      <Tooltip title={`${value.toLocaleString()} B`}>
        <span style={{ fontVariantNumeric: 'tabular-nums', fontWeight: 500 }}>
          {formatBytes(value)}
        </span>
      </Tooltip>
    );
  }
  return (
    <span style={{ fontVariantNumeric: 'tabular-nums', fontWeight: 500 }}>
      {value.toLocaleString()}
      {unit && (
        <span style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginLeft: 4 }}>
          {unit}
        </span>
      )}
    </span>
  );
}

/**
 * 租户配额管理页（平台管理员）：配额按租户直配，闸门与用量展示同源。
 */
export default function TenantQuotaPage() {
  const { t } = useTranslation('tenant-quota');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const actionRef = useRef<ActionType>(null);

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<TenantQuota>();

  const [tenantOptions, setTenantOptions] = useState<{ value: string; label: string }[]>([]);
  const [tenantNameMap, setTenantNameMap] = useState<Map<string, string>>(new Map());

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const res = await fetchListTenants(
          new PaginationQuery({ paging: { page: 1, pageSize: 100 } }),
        );
        if (!active) return;
        const map = new Map<string, string>();
        const opts = (res.items ?? []).map((x) => {
          const id = String((x as { id?: unknown }).id ?? '');
          const name = String((x as { name?: unknown }).name ?? id);
          map.set(id, name);
          return { value: id, label: name };
        });
        setTenantNameMap(map);
        setTenantOptions(opts);
      } catch (error) {
        console.error('load tenants failed:', error);
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  const deleteMutation = useDeleteTenantQuota({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listTenantQuotas'] });
    },
    onError: (error: Error) => {
      console.error('delete tenant quota failed', error);
      message.error(errMessage(error, t('fetchFailed')));
    },
  });

  // ── 配额套餐模板 ──
  const [planOpen, setPlanOpen] = useState(false);
  const [applyOpen, setApplyOpen] = useState(false);
  const [applyPlan, setApplyPlan] = useState<{ id: string; name: string } | undefined>();
  const [planForm] = Form.useForm();
  const [applyForm] = Form.useForm();

  const plansQuery = useListQuotaPlans();
  const refreshPlans = () => queryClient.invalidateQueries({ queryKey: ['quotaPlans'] });

  const createPlanMutation = useCreateQuotaPlan({
    onSuccess: () => {
      message.success(t('planCreated'));
      planForm.resetFields();
      refreshPlans();
    },
    onError: (error: Error) => {
      console.error('create quota plan failed', error);
      message.error(errMessage(error, t('fetchFailed')));
    },
  });

  const deletePlanMutation = useDeleteQuotaPlan({
    onSuccess: () => {
      message.success(t('planDeleted'));
      refreshPlans();
    },
    onError: (error: Error) => {
      console.error('delete quota plan failed', error);
      message.error(errMessage(error, t('fetchFailed')));
    },
  });

  const applyPlanMutation = useApplyQuotaPlan({
    onSuccess: (resp) => {
      message.success(t('planApplied', { count: Number(resp?.applied ?? 0) }));
      setApplyOpen(false);
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listTenantQuotas'] });
    },
    onError: (error: Error) => {
      console.error('apply quota plan failed', error);
      message.error(errMessage(error, t('fetchFailed')));
    },
  });

  const openApply = (plan: { id: string; name: string }) => {
    setApplyPlan(plan);
    applyForm.resetFields();
    setApplyOpen(true);
  };

  const submitPlan = async () => {
    const values = await planForm.validateFields().catch(() => null);
    if (values === null) return;
    const items: {
      quotaType: 'USER_LIMIT' | 'STORAGE' | 'API_CALL' | 'AI_TOKENS';
      limit: string;
    }[] = QUOTA_TYPES.map((type) => ({ quotaType: type, limit: Number(values[type] ?? 0) }))
      .filter((x) => Number.isFinite(x.limit) && x.limit > 0)
      .map((x) => ({ quotaType: x.quotaType, limit: String(x.limit) }));
    if (items.length === 0) {
      message.warning(t('planItemRequired'));
      return;
    }
    await createPlanMutation.mutateAsync({
      data: { name: values.name, description: values.description, items },
    });
  };

  const quotaTypeOptions = QUOTA_TYPES.map((value) => ({
    value,
    label: t(QUOTA_TYPE_META[value].labelKey),
  }));

  const columns: ProColumns<TenantQuota>[] = [
    {
      title: t('tenantId'),
      dataIndex: 'tenantId',
      width: 200,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('tenantIdPlaceholder'),
        options: tenantOptions,
      },
      render: (_, record) => {
        const id = record.tenantId !== undefined && record.tenantId !== null ? String(record.tenantId) : '';
        if (!id) return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        const name = tenantNameMap.get(id);
        return name ? (
          <Tooltip title={`#${id}`}>
            <span style={{ fontWeight: 500, color: 'var(--ant-color-text)' }}>{name}</span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-tertiary)' }}>#{id}</span>
        );
      },
    },
    {
      title: t('quotaType'),
      dataIndex: 'quotaType',
      width: 150,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        placeholder: t('allTypes'),
        options: quotaTypeOptions,
      },
      render: (_, record) => {
        const meta = QUOTA_TYPE_META[String(record.quotaType ?? '')];
        return (
          <Tag color={meta?.color ?? 'default'} style={{ marginInlineEnd: 0 }}>
            {meta ? t(meta.labelKey) : record.quotaType}
          </Tag>
        );
      },
    },
    {
      title: t('quotaValue'),
      dataIndex: 'quotaValue',
      search: false,
      width: 180,
      align: 'right',
      render: (_, record) => {
        const type = String(record.quotaType ?? '');
        const meta = QUOTA_TYPE_META[type];
        const unit = meta?.unitKey ? t(meta.unitKey) : meta?.rawUnit;
        return formatQuotaLimit(type, Number(record.quotaValue ?? 0), unit);
      },
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 170,
      hideInSearch: true,
      render: (_, record) =>
        record.updatedAt ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(record.updatedAt).format('YYYY-MM-DD HH:mm')}
          </span>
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
              onClick: () => {
                setDrawerMode('edit');
                setSelected(record);
                setDrawerOpen(true);
              },
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc'),
              },
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  const plans = plansQuery.data?.items ?? [];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <ListTable<TenantQuota>
        actionRef={actionRef}
        columns={columns}
        rowKey="id"
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        pagination={{
          defaultPageSize: 20,
          showSizeChanger: true,
        }}
        request={async (params) => {
          const { current, pageSize, ...rest } = params;
          const query = new PaginationQuery({
            paging: {
              page: current || 1,
              pageSize: pageSize || 20,
            },
            formValues: rest,
          });
          const res = await fetchListTenantQuotas(query);
          return {
            data: res.items || [],
            total: Number(res.total || 0),
            success: true,
          };
        }}
        toolBarRender={() => [
          <Button
            key="plans"
            icon={<ThunderboltOutlined />}
            onClick={() => {
              setPlanOpen(true);
              void plansQuery.refetch();
            }}
          >
            {t('plans')}
          </Button>,
          <Button
            key="create"
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setDrawerMode('create');
              setSelected(undefined);
              setDrawerOpen(true);
            }}
          >
            {t('create')}
          </Button>,
        ]}
        size="small"
        cardBordered={false}
      />

      <TenantQuotaDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selected}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => actionRef.current?.reload()}
      />

      {/* 套餐模板管理抽屉：创建 + 列表 + 一键套用 */}
      <Drawer
        title={t('plans')}
        open={planOpen}
        placement="right"
        width={620}
        onClose={() => setPlanOpen(false)}
        destroyOnHidden
      >
        <div
          style={{
            padding: '14px 16px',
            marginBottom: 16,
            borderRadius: 10,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 12 }}>
            {t('createPlanTitle')}
          </div>
          <Form form={planForm} layout="vertical" onFinish={submitPlan}>
            <Row gutter={12}>
              <Col span={10}>
                <Form.Item
                  name="name"
                  label={t('planName')}
                  rules={[{ required: true, message: t('planNameRequired') }]}
                >
                  <Input placeholder={t('planNameExample')} />
                </Form.Item>
              </Col>
              <Col span={14}>
                <Form.Item name="description" label={t('planDescription')}>
                  <Input placeholder={t('planDescExample')} />
                </Form.Item>
              </Col>
            </Row>
            <Row gutter={12}>
              {QUOTA_TYPES.map((type) => (
                <Col span={12} key={type}>
                  <Form.Item name={type} label={t(QUOTA_TYPE_META[type].labelKey)}>
                    <InputNumber
                      min={0}
                      style={{ width: '100%' }}
                      placeholder={type === 'STORAGE' ? t('storageBytesExample') : '0'}
                    />
                  </Form.Item>
                </Col>
              ))}
            </Row>
            <Button type="primary" htmlType="submit" loading={createPlanMutation.isPending}>
              {t('planSave')}
            </Button>
          </Form>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          {plans.map((p) => (
            <div
              key={p.id}
              style={{
                padding: '12px 14px',
                borderRadius: 10,
                border: '1px solid var(--ant-color-border-secondary)',
              }}
            >
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  marginBottom: 8,
                }}
              >
                <span style={{ fontWeight: 600, fontSize: 14 }}>{p.name}</span>
                <Space size={6}>
                  <Button
                    size="small"
                    type="primary"
                    ghost
                    icon={<ThunderboltOutlined />}
                    onClick={() => openApply({ id: String(p.id), name: String(p.name) })}
                  >
                    {t('apply')}
                  </Button>
                  <Popconfirm
                    title={t('deletePlanConfirm', { name: p.name })}
                    onConfirm={() => deletePlanMutation.mutate({ id: String(p.id) })}
                  >
                    <Button size="small" danger icon={<DeleteOutlined />} />
                  </Popconfirm>
                </Space>
              </div>
              <Space wrap size={[6, 6]}>
                {(p.items ?? []).map((item) => {
                  const meta = QUOTA_TYPE_META[String(item.quotaType ?? '')];
                  const val = Number(item.limit ?? 0);
                  return (
                    <Tag key={item.quotaType} color={meta?.color ?? 'default'} style={{ marginInlineEnd: 0 }}>
                      {meta ? t(meta.labelKey) : item.quotaType}:{' '}
                      {item.quotaType === 'STORAGE' ? formatBytes(val) : val.toLocaleString()}
                    </Tag>
                  );
                })}
              </Space>
            </div>
          ))}
          {plans.length === 0 && (
            <div style={{ padding: '24px 0' }}>
              <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('noPlans')} />
            </div>
          )}
        </div>
      </Drawer>

      {/* 套用确认弹窗 */}
      <Modal
        title={`${t('apply')} · ${applyPlan?.name ?? ''}`}
        open={applyOpen}
        onCancel={() => setApplyOpen(false)}
        onOk={async () => {
          const values = await applyForm.validateFields().catch(() => null);
          if (values === null || !applyPlan) return;
          await applyPlanMutation.mutateAsync({
            planId: applyPlan.id,
            tenantId: values.tenantId,
          });
        }}
        confirmLoading={applyPlanMutation.isPending}
        destroyOnHidden
      >
        <p style={{ color: 'var(--ant-color-text-secondary)' }}>{t('applyHint')}</p>
        <Form form={applyForm} layout="vertical">
          <Form.Item name="tenantId" rules={[{ required: true, message: t('tenantRequired') }]}>
            <Select options={tenantOptions} placeholder={t('selectTenant')} />
          </Form.Item>
        </Form>
      </Modal>
    </ContentContainer>
  );
}
