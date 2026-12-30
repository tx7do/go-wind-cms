import { useEffect, useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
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
  Progress,
  Row,
  Select,
  Space,
  Spin,
  Tag,
} from 'antd';
import {
  CaretRightOutlined,
  DeleteOutlined,
  EditOutlined,
  FieldTimeOutlined,
  PauseOutlined,
  PlusOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { PaginationQuery } from '@/core';
import { apiClient } from '@/api/client';
import { fetchListPages } from '@/api/hooks/page';
import type {
  contentservicev1_Experiment as Experiment,
  contentservicev1_ExperimentVariant as ExperimentVariant,
  contentservicev1_Page as PageItem,
} from '@/api/generated/admin/service/v1';
import {
  useCreateExperiment,
  useDeleteExperiment,
  useExperimentsList,
  useExperimentVariantStats,
  useSetExperimentStatus,
  useUpdateExperiment,
} from '@/api/hooks/experiment';

const STATUS_COLORS: Record<string, string> = {
  EXPERIMENT_STATUS_DRAFT: 'default',
  EXPERIMENT_STATUS_RUNNING: 'processing',
  EXPERIMENT_STATUS_PAUSED: 'warning',
  EXPERIMENT_STATUS_ENDED: 'success',
};

interface PageLookup {
  id: string;
  title: string;
  slug: string;
}

function flattenPages(pages: PageItem[]): PageItem[] {
  const out: PageItem[] = [];
  const walk = (list: PageItem[]) => {
    for (const p of list) {
      out.push(p);
      const children = p.children as PageItem[] | undefined;
      if (children && children.length > 0) walk(children);
    }
  };
  walk(pages);
  return out;
}

function pickPageTitle(page: PageItem, lang: string): string {
  const tr =
    page.translations?.find((t) => t.languageCode === lang) ||
    page.translations?.[0];
  return tr?.title || page.slug || tr?.slug || `#${page.id}`;
}

/**
 * 内容实验管理页：A/B 分流 + 受众定向。
 * 支持按名称/页面/分配方式/状态检索；目标页面 ID 解析为可读标题；统计弹窗带转化率进度条。
 */
const ExperimentManagement = () => {
  const { t, i18n } = useTranslation('experiment');
  const navigate = useNavigate();
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(null);
  const isZh = (i18n.language || '').startsWith('zh');

  const [items, setItems] = useState<Experiment[]>([]);
  const [filterParams, setFilterParams] = useState<{
    name?: string;
    pageId?: string;
    assignmentType?: string;
    status?: string;
  }>({});
  const [pageMap, setPageMap] = useState<Record<string, PageLookup>>({});
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<Experiment | undefined>();
  const [statsTarget, setStatsTarget] = useState<Experiment | undefined>();
  const [importing, setImporting] = useState(false);

  const [form] = Form.useForm();
  const watchedAssignmentType = Form.useWatch('assignmentType', form) as string | undefined;
  const watchedVariants = (Form.useWatch('variants', form) ?? []) as Array<{ weight?: number }>;
  const totalWeight = watchedVariants.reduce((sum, v) => sum + Number(v?.weight ?? 0), 0);
  const isRuleMode = watchedAssignmentType === 'ASSIGNMENT_TYPE_RULE';

  const listMutation = useExperimentsList();
  const createMutation = useCreateExperiment();
  const updateMutation = useUpdateExperiment();
  const deleteMutation = useDeleteExperiment();
  const setStatusMutation = useSetExperimentStatus();

  const statsQuery = useExperimentVariantStats(
    statsTarget?.id ? { experimentId: statsTarget.id } : null,
  );

  // 加载目标页面索引，用于列表与抽屉的可读化展示
  useEffect(() => {
    let cancelled = false;
    fetchListPages(new PaginationQuery({ paging: { page: 1, pageSize: 200 } }))
      .then((resp) => {
        if (cancelled) return;
        const flat = flattenPages((resp?.items ?? []) as PageItem[]);
        const next: Record<string, PageLookup> = {};
        for (const p of flat) {
          if (!p.id) continue;
          next[p.id] = {
            id: p.id,
            title: pickPageTitle(p, i18n.language),
            slug: p.slug || p.translations?.[0]?.slug || '',
          };
        }
        setPageMap(next);
      })
      .catch((error: unknown) => {
        console.warn('Load page lookup for experiments failed:', error);
      });
    return () => {
      cancelled = true;
    };
  }, [i18n.language]);

  const pageOptions = useMemo(
    () =>
      Object.values(pageMap).map((p) => ({
        value: p.id,
        label: p.slug && p.title !== p.slug ? `${p.title} (${p.slug})` : p.title,
      })),
    [pageMap],
  );

  // 客户端即时过滤，保证名称/页面/分配方式/状态筛选项全部生效
  const filteredItems = useMemo(() => {
    const nameKw = (filterParams.name ?? '').trim().toLowerCase();
    return items.filter((row) => {
      if (nameKw && !(row.name ?? '').toLowerCase().includes(nameKw)) return false;
      if (filterParams.pageId && String(row.pageId ?? '') !== filterParams.pageId) return false;
      if (filterParams.assignmentType && row.assignmentType !== filterParams.assignmentType) {
        return false;
      }
      if (filterParams.status && row.status !== filterParams.status) return false;
      return true;
    });
  }, [items, filterParams]);

  const loadItems = async (params?: Record<string, unknown>) => {
    setFilterParams({
      name: typeof params?.name === 'string' ? params.name : undefined,
      pageId: typeof params?.pageId === 'string' && params.pageId ? params.pageId : undefined,
      assignmentType:
        typeof params?.assignmentType === 'string' && params.assignmentType
          ? params.assignmentType
          : undefined,
      status: typeof params?.status === 'string' && params.status ? params.status : undefined,
    });
    const q = new PaginationQuery({
      paging: { page: 1, pageSize: 100 },
      orderBy: ['-id'],
    });
    const resp = await listMutation.mutateAsync(q);
    const rows = (resp?.items ?? []) as Experiment[];
    setItems(rows);
    return { data: rows, total: Number(resp?.total) || rows.length, success: true };
  };

  useEffect(() => {
    if (statsTarget?.id) {
      statsQuery.refetch().catch((error: Error) =>
        console.error('Refetch variant stats failed:', error),
      );
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [statsTarget?.id]);

  const openCreate = () => {
    setEditing(undefined);
    form.resetFields();
    form.setFieldsValue({ assignmentType: 'ASSIGNMENT_TYPE_RANDOM', variants: [] });
    setDrawerOpen(true);
  };

  const openEdit = (record: Experiment) => {
    setEditing(record);
    form.resetFields();
    form.setFieldsValue({
      name: record.name,
      pageId: record.pageId,
      assignmentType: record.assignmentType,
      description: record.description,
      variants: (record.variants ?? []).map((v) => ({
        name: v.name,
        weight: v.weight,
        conditions: v.conditions,
        sections: v.sections,
        sortOrder: v.sortOrder,
      })),
    });
    setDrawerOpen(true);
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      const data: Experiment = {
        name: values.name,
        pageId: values.pageId,
        assignmentType: values.assignmentType,
        description: values.description,
        variants: (values.variants ?? []) as ExperimentVariant[],
      };
      if (editing?.id) {
        await updateMutation.mutateAsync({
          id: editing.id,
          data,
          updateMask: 'name,pageId,assignmentType,description,variants',
        });
        message.success(t('updateSuccess'));
      } else {
        await createMutation.mutateAsync({ data });
        message.success(t('createSuccess'));
      }
      setDrawerOpen(false);
      actionRef.current?.reload();
    } catch (error) {
      if (error && typeof error === 'object' && 'errorFields' in error) return;
      console.error('Save experiment failed:', error);
    }
  };

  const handleSetStatus = async (record: Experiment, status: string, successTip: string) => {
    if (!record.id) return;
    try {
      await setStatusMutation.mutateAsync({ id: record.id, status } as never);
      message.success(successTip);
      actionRef.current?.reload();
    } catch (error) {
      console.error('Set experiment status failed:', error);
    }
  };

  const handleDelete = async (record: Experiment) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
    } catch (error) {
      console.error('Delete experiment failed:', error);
    }
  };

  const handleImportSections = async () => {
    const pageId = form.getFieldValue('pageId');
    if (!pageId) {
      message.warning(t('selectPageFirst'));
      return;
    }
    setImporting(true);
    try {
      const page = await apiClient.pageService.Get({ id: pageId } as never);
      const snapshot = JSON.stringify({ sections: page?.sections ?? [] });
      const variants: Array<{ sections?: string }> =
        (form.getFieldValue('variants') as Array<{ sections?: string }>) ?? [];
      const next = variants.map((v) => ({ ...v, sections: snapshot }));
      form.setFieldValue('variants', next);
      message.success(t('importDone'));
    } catch (error) {
      console.error('Import page sections failed:', error);
      message.error(t('importFailed'));
    } finally {
      setImporting(false);
    }
  };

  const statusLabel = (status?: string) => (status ? t(`statusMap.${status}`) : '—');
  const assignmentLabel = (v?: string) => (v ? t(`assignmentMap.${v}`) : '—');

  const columns: ProColumns<Experiment>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 64,
      align: 'center',
      search: false,
      render: (_, record) => (
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontSize: 12,
            fontVariantNumeric: 'tabular-nums',
          }}
        >
          {record.id}
        </span>
      ),
    },
    {
      title: t('name'),
      dataIndex: 'name',
      width: 220,
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('namePlaceholder'),
      },
      render: (_, record) => (
        <a
          onClick={() => openEdit(record)}
          style={{
            color: 'var(--gowind-primary-text)',
            cursor: 'pointer',
            fontWeight: 500,
            textDecoration: 'none',
            transition: 'color 0.15s',
          }}
          onMouseEnter={(e) => {
            e.currentTarget.style.color = 'var(--ant-color-primary-hover)';
            e.currentTarget.style.textDecoration = 'underline';
          }}
          onMouseLeave={(e) => {
            e.currentTarget.style.color = 'var(--gowind-primary-text)';
            e.currentTarget.style.textDecoration = 'none';
          }}
        >
          {record.name || '—'}
        </a>
      ),
    },
    {
      title: isZh ? '目标页面' : t('pageId'),
      dataIndex: 'pageId',
      valueType: 'select',
      width: 190,
      fieldProps: {
        options: pageOptions,
        showSearch: true,
        allowClear: true,
        optionFilterProp: 'label',
        placeholder: isZh ? '选择页面' : 'Select page',
      },
      render: (_, record) => {
        if (!record.pageId) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        const info = pageMap[record.pageId];
        if (!info) {
          return (
            <span
              style={{
                color: 'var(--ant-color-text-tertiary)',
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                fontSize: 12,
              }}
            >
              #{record.pageId}
            </span>
          );
        }
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 1, minWidth: 0 }}>
            <a
              onClick={() => navigate(`/content/pages/edit/${record.pageId}?lang=${i18n.language}`)}
              style={{
                color: 'var(--ant-color-text)',
                cursor: 'pointer',
                fontSize: 13,
                overflow: 'hidden',
                textDecoration: 'none',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
              onMouseEnter={(e) => {
                e.currentTarget.style.color = 'var(--gowind-primary-text)';
                e.currentTarget.style.textDecoration = 'underline';
              }}
              onMouseLeave={(e) => {
                e.currentTarget.style.color = 'var(--ant-color-text)';
                e.currentTarget.style.textDecoration = 'none';
              }}
            >
              {info.title}
            </a>
            <span
              style={{
                color: 'var(--ant-color-text-tertiary)',
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                fontSize: 11,
              }}
            >
              {info.slug ? `${info.slug} · #${record.pageId}` : `#${record.pageId}`}
            </span>
          </div>
        );
      },
    },
    {
      title: t('assignmentType'),
      dataIndex: 'assignmentType',
      valueType: 'select',
      align: 'center',
      width: 168,
      fieldProps: {
        allowClear: true,
        options: ['ASSIGNMENT_TYPE_RANDOM', 'ASSIGNMENT_TYPE_RULE'].map((v) => ({
          label: t(`assignmentMap.${v}`),
          value: v,
        })),
      },
      render: (_, record) => (
        <Tag
          color={record.assignmentType === 'ASSIGNMENT_TYPE_RULE' ? 'purple' : 'blue'}
          style={{ marginInlineEnd: 0 }}
        >
          {assignmentLabel(record.assignmentType)}
        </Tag>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      valueType: 'select',
      align: 'center',
      width: 96,
      fieldProps: {
        allowClear: true,
        options: [
          'EXPERIMENT_STATUS_DRAFT',
          'EXPERIMENT_STATUS_RUNNING',
          'EXPERIMENT_STATUS_PAUSED',
          'EXPERIMENT_STATUS_ENDED',
        ].map((v) => ({ label: t(`statusMap.${v}`), value: v })),
      },
      render: (_, record) => (
        <Tag color={STATUS_COLORS[record.status ?? ''] ?? 'default'} style={{ marginInlineEnd: 0 }}>
          {statusLabel(record.status)}
        </Tag>
      ),
    },
    {
      title: t('variants'),
      search: false,
      render: (_, record) => {
        const list = record.variants ?? [];
        if (list.length === 0) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        return (
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {list.map((v, idx) => (
              <Tag key={`${v.name ?? idx}-${idx}`} style={{ borderRadius: 6, marginInlineEnd: 0 }}>
                <span>{v.name}</span>
                <span
                  style={{
                    color: 'var(--ant-color-text-tertiary)',
                    fontVariantNumeric: 'tabular-nums',
                    marginLeft: 4,
                  }}
                >
                  {v.weight ?? 0}%
                </span>
              </Tag>
            ))}
          </div>
        );
      },
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      search: false,
      width: 155,
      render: (_, record) => {
        if (!record.updatedAt) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        const d = dayjs(record.updatedAt);
        if (!d.isValid() || d.year() <= 1970) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        return (
          <span
            style={{
              color: 'var(--ant-color-text-secondary)',
              fontSize: 13,
              fontVariantNumeric: 'tabular-nums',
            }}
          >
            {d.format('YYYY-MM-DD HH:mm')}
          </span>
        );
      },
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
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => openEdit(record),
            },
            {
              key: 'start',
              label: t('start'),
              icon: <CaretRightOutlined />,
              success: true,
              confirm: {
                title: isZh ? '确认上线该实验并开始分流吗？' : 'Start this experiment?',
              },
              hidden: !(
                record.status === 'EXPERIMENT_STATUS_DRAFT' ||
                record.status === 'EXPERIMENT_STATUS_PAUSED'
              ),
              onClick: () =>
                handleSetStatus(record, 'EXPERIMENT_STATUS_RUNNING', t('startSuccess')),
            },
            {
              key: 'pause',
              label: t('pause'),
              icon: <PauseOutlined />,
              hidden: record.status !== 'EXPERIMENT_STATUS_RUNNING',
              onClick: () =>
                handleSetStatus(record, 'EXPERIMENT_STATUS_PAUSED', t('pauseSuccess')),
            },
            {
              key: 'end',
              label: t('end'),
              icon: <StopOutlined />,
              danger: true,
              confirm: { title: t('endConfirm') },
              hidden: !(
                record.status === 'EXPERIMENT_STATUS_RUNNING' ||
                record.status === 'EXPERIMENT_STATUS_PAUSED'
              ),
              onClick: () => handleSetStatus(record, 'EXPERIMENT_STATUS_ENDED', t('endSuccess')),
            },
            {
              key: 'stats',
              label: t('stats'),
              icon: <FieldTimeOutlined />,
              onClick: () => setStatsTarget(record),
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

  const statsRows = statsQuery.data ?? [];
  const totalParticipants = statsRows.reduce((sum, r) => sum + Number(r.participants ?? 0), 0);
  const totalConversions = statsRows.reduce((sum, r) => sum + Number(r.conversions ?? 0), 0);
  const overallRate =
    totalParticipants > 0 ? Math.round((totalConversions / totalParticipants) * 100) : 0;
  const maxRate = statsRows.reduce((best, r) => {
    const p = Number(r.participants ?? 0);
    const c = Number(r.conversions ?? 0);
    return Math.max(best, p > 0 ? Math.round((c / p) * 100) : 0);
  }, 0);

  return (
    <ContentContainer>
      <ListTable<Experiment>
        headerTitle={t('title')}
        actionRef={actionRef}
        loading={listMutation.isPending}
        rowKey="id"
        columns={columns}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        request={loadItems}
        dataSource={filteredItems}
        toolBarRender={() => [
          <Button
            key="create"
            type="primary"
            size="small"
            icon={<PlusOutlined />}
            onClick={openCreate}
          >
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
        bordered
        cardBordered={false}
        pagination={{ pageSize: 20, showSizeChanger: true }}
      />

      <Drawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        title={
          <Space size={10}>
            <span>{editing ? t('edit') : t('create')}</span>
            {editing?.id && (
              <Tag
                style={{
                  borderRadius: 6,
                  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                  fontSize: 11,
                  fontWeight: 400,
                  marginInlineEnd: 0,
                }}
              >
                #{editing.id}
              </Tag>
            )}
          </Space>
        }
        width={700}
        destroyOnHidden
        styles={{
          body: { padding: '20px 24px' },
          footer: { padding: '12px 24px' },
        }}
        footer={
          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, width: '100%' }}>
            <Button onClick={() => setDrawerOpen(false)}>{t('common:button.cancel')}</Button>
            <Button
              type="primary"
              loading={createMutation.isPending || updateMutation.isPending}
              onClick={handleSubmit}
            >
              {t('save')}
            </Button>
          </div>
        }
      >
        <Form form={form} layout="vertical" size="small">
          <div
            style={{
              border: '1px solid var(--ant-color-border-secondary)',
              borderRadius: 10,
              marginBottom: 16,
              padding: '14px 16px 4px',
            }}
          >
            <Form.Item name="name" label={t('name')} rules={[{ required: true }]} style={{ marginBottom: 12 }}>
              <Input placeholder={t('namePlaceholder')} allowClear />
            </Form.Item>
            <Row gutter={12}>
              <Col span={12}>
                <Form.Item
                  name="pageId"
                  label={isZh ? '目标页面' : t('pageId')}
                  rules={[{ required: true }]}
                  style={{ marginBottom: 12 }}
                >
                  <Select
                    showSearch
                    allowClear
                    optionFilterProp="label"
                    options={pageOptions}
                    placeholder={isZh ? '选择目标页面' : 'Select target page'}
                  />
                </Form.Item>
              </Col>
              <Col span={12}>
                <Form.Item
                  name="assignmentType"
                  label={t('assignmentType')}
                  rules={[{ required: true }]}
                  style={{ marginBottom: 12 }}
                >
                  <Select
                    options={['ASSIGNMENT_TYPE_RANDOM', 'ASSIGNMENT_TYPE_RULE'].map((v) => ({
                      label: t(`assignmentMap.${v}`),
                      value: v,
                    }))}
                  />
                </Form.Item>
              </Col>
            </Row>
            <Form.Item name="description" label={t('description')} style={{ marginBottom: 10 }}>
              <Input.TextArea rows={2} placeholder={t('description')} />
            </Form.Item>
          </div>

          <Form.List name="variants">
            {(fields, { add, remove }) => (
              <div>
                <div
                  style={{
                    alignItems: 'center',
                    display: 'flex',
                    justifyContent: 'space-between',
                    marginBottom: 10,
                  }}
                >
                  <Space size={8}>
                    <strong style={{ fontSize: 14 }}>{t('variants')}</strong>
                    <Tag style={{ borderRadius: 999, fontSize: 11, fontWeight: 400, marginInlineEnd: 0 }}>
                      {fields.length}
                    </Tag>
                    {!isRuleMode && fields.length > 0 && (
                      <Tag
                        color={totalWeight === 100 ? 'success' : 'warning'}
                        style={{
                          borderRadius: 999,
                          fontSize: 11,
                          fontVariantNumeric: 'tabular-nums',
                          fontWeight: 400,
                          marginInlineEnd: 0,
                        }}
                      >
                        {isZh ? `总权重 ${totalWeight}%` : `Total ${totalWeight}%`}
                      </Tag>
                    )}
                  </Space>
                  <Space size={8}>
                    <Button size="small" loading={importing} onClick={handleImportSections}>
                      {t('importSections')}
                    </Button>
                    <Button
                      size="small"
                      icon={<PlusOutlined />}
                      onClick={() => add({ weight: 50, sortOrder: fields.length + 1 })}
                    >
                      {t('addVariant')}
                    </Button>
                  </Space>
                </div>
                {fields.length === 0 && (
                  <Empty
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                    description={isZh ? '暂无实验变体' : 'No variants yet'}
                    style={{ padding: '16px 0' }}
                  />
                )}
                {fields.map((field, idx) => (
                  <div
                    key={field.key}
                    style={{
                      border: '1px solid var(--ant-color-border-secondary)',
                      borderRadius: 10,
                      marginBottom: 12,
                      padding: '12px 14px 4px',
                    }}
                  >
                    <div
                      style={{
                        alignItems: 'center',
                        display: 'flex',
                        justifyContent: 'space-between',
                        marginBottom: 8,
                      }}
                    >
                      <span style={{ color: 'var(--ant-color-text-secondary)', fontSize: 12 }}>
                        #{idx + 1}
                      </span>
                      <Button
                        danger
                        type="text"
                        size="small"
                        icon={<DeleteOutlined />}
                        onClick={() => remove(field.name)}
                      >
                        {t('removeVariant')}
                      </Button>
                    </div>
                    <Row gutter={10}>
                      <Col span={12}>
                        <Form.Item
                          name={[field.name, 'name']}
                          label={t('variantName')}
                          rules={[{ required: true }]}
                          style={{ marginBottom: 10 }}
                        >
                          <Input placeholder="A / B" />
                        </Form.Item>
                      </Col>
                      <Col span={6}>
                        <Form.Item
                          name={[field.name, 'weight']}
                          label={isZh ? '权重' : t('weight')}
                          style={{ marginBottom: 10 }}
                        >
                          <InputNumber min={0} max={100} suffix="%" style={{ width: '100%' }} />
                        </Form.Item>
                      </Col>
                      <Col span={6}>
                        <Form.Item
                          name={[field.name, 'sortOrder']}
                          label={t('sortOrder')}
                          style={{ marginBottom: 10 }}
                        >
                          <InputNumber min={0} style={{ width: '100%' }} />
                        </Form.Item>
                      </Col>
                    </Row>
                    {isRuleMode && (
                      <Form.Item
                        name={[field.name, 'conditions']}
                        label={t('conditions')}
                        tooltip={t('conditionsTooltip')}
                        style={{ marginBottom: 10 }}
                      >
                        <Input.TextArea
                          rows={2}
                          style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace', fontSize: 12 }}
                          placeholder='[{"field":"device","op":"eq","value":"mobile"}]'
                        />
                      </Form.Item>
                    )}
                    <Form.Item
                      name={[field.name, 'sections']}
                      label={t('sections')}
                      tooltip={t('sectionsTooltip')}
                      style={{ marginBottom: 10 }}
                    >
                      <Input.TextArea
                        rows={3}
                        style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace', fontSize: 12 }}
                        placeholder='{"sections":[...]}'
                      />
                    </Form.Item>
                  </div>
                ))}
              </div>
            )}
          </Form.List>
        </Form>
      </Drawer>

      <Modal
        open={Boolean(statsTarget)}
        onCancel={() => setStatsTarget(undefined)}
        title={
          <Space size={8}>
            <span>{t('stats')}</span>
            {statsTarget?.name && (
              <span style={{ color: 'var(--ant-color-text-secondary)', fontWeight: 400 }}>
                {statsTarget.name}
              </span>
            )}
          </Space>
        }
        footer={null}
        width={480}
      >
        <Spin spinning={statsQuery.isPending}>
          {statsRows.length === 0 ? (
            <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('noData')} />
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 14, paddingTop: 8 }}>
              {/* 顶部三项汇总 KPI */}
              <div
                style={{
                  border: '1px solid var(--ant-color-border-secondary)',
                  borderRadius: 10,
                  display: 'grid',
                  gap: 8,
                  gridTemplateColumns: 'repeat(3, 1fr)',
                  padding: '10px 12px',
                  textAlign: 'center',
                }}
              >
                <div>
                  <div style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11 }}>
                    {isZh ? '累计参与' : 'Participants'}
                  </div>
                  <div style={{ fontSize: 18, fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {totalParticipants.toLocaleString()}
                  </div>
                </div>
                <div style={{ borderLeft: '1px solid var(--ant-color-split)', borderRight: '1px solid var(--ant-color-split)' }}>
                  <div style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11 }}>
                    {isZh ? '累计转化' : 'Conversions'}
                  </div>
                  <div style={{ fontSize: 18, fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {totalConversions.toLocaleString()}
                  </div>
                </div>
                <div>
                  <div style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11 }}>
                    {isZh ? '整体转化率' : 'Overall Rate'}
                  </div>
                  <div style={{ color: '#10b981', fontSize: 18, fontVariantNumeric: 'tabular-nums', fontWeight: 600 }}>
                    {overallRate}%
                  </div>
                </div>
              </div>

              {/* 各变体对比卡片 */}
              {statsRows.map((row) => {
                const participants = Number(row.participants ?? 0);
                const conversions = Number(row.conversions ?? 0);
                const rate = participants > 0 ? Math.round((conversions / participants) * 100) : 0;
                const isWinner = statsRows.length > 1 && rate > 0 && rate === maxRate;
                return (
                  <div
                    key={row.variantName}
                    style={{
                      border: `1px solid ${
                        isWinner
                          ? 'color-mix(in srgb, #10b981 45%, transparent)'
                          : 'var(--ant-color-border-secondary)'
                      }`,
                      borderRadius: 10,
                      padding: '12px 14px',
                    }}
                  >
                    <div
                      style={{
                        alignItems: 'center',
                        display: 'flex',
                        justifyContent: 'space-between',
                        marginBottom: 8,
                      }}
                    >
                      <Space size={6}>
                        <span style={{ fontWeight: 500 }}>{row.variantName}</span>
                        {isWinner && (
                          <Tag
                            color="success"
                            style={{
                              borderRadius: 999,
                              fontSize: 10,
                              lineHeight: '16px',
                              marginInlineEnd: 0,
                              paddingInline: 6,
                            }}
                          >
                            {isZh ? '领先' : 'Winner'}
                          </Tag>
                        )}
                      </Space>
                      <Space size={10}>
                        <span
                          style={{
                            color: 'var(--ant-color-text-secondary)',
                            fontSize: 12,
                            fontVariantNumeric: 'tabular-nums',
                          }}
                        >
                          {conversions} / {participants}
                        </span>
                        <span
                          style={{
                            color: isWinner ? '#10b981' : 'var(--ant-color-text)',
                            fontSize: 15,
                            fontVariantNumeric: 'tabular-nums',
                            fontWeight: 600,
                            minWidth: 38,
                            textAlign: 'right',
                          }}
                        >
                          {rate}%
                        </span>
                      </Space>
                    </div>
                    <Progress
                      percent={rate}
                      showInfo={false}
                      size="small"
                      strokeColor={isWinner ? '#10b981' : '#3b82f6'}
                    />
                  </div>
                );
              })}
            </div>
          )}
        </Spin>
      </Modal>
    </ContentContainer>
  );
};

export default ExperimentManagement;
