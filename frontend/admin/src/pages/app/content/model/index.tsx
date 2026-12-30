import { useRef, useState } from 'react';
import type { contentservicev1_ContentModel } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import { Button, Typography, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import {
  fetchListContentModels,
  useDeleteContentModel,
} from '@/api/hooks/content-model';
import ContentModelDrawer from './ContentModelDrawer';

/**
 * 内容模型列表页
 */
const ContentModelList = () => {
  const { t } = useTranslation('content-model');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingRow, setEditingRow] = useState<contentservicev1_ContentModel | null>(null);

  const deleteMutation = useDeleteContentModel({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listContentModels'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<contentservicev1_ContentModel>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 220,
      ellipsis: true,
      fieldProps: {
        placeholder: t('name'),
        allowClear: true,
      },
      render: (_, record) => (
        <a
          onClick={() => {
            setEditingRow(record);
            setDrawerOpen(true);
          }}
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
      title: t('code'),
      dataIndex: 'code',
      width: 220,
      ellipsis: true,
      fieldProps: {
        placeholder: t('code'),
        allowClear: true,
      },
      render: (_, record) =>
        record.code ? (
          <Typography.Text
            copyable={{ text: record.code }}
            ellipsis={{ tooltip: record.code }}
            style={{
              color: 'var(--ant-color-text-secondary)',
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              maxWidth: '100%',
            }}
          >
            {record.code}
          </Typography.Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('description'),
      dataIndex: 'description',
      ellipsis: true,
      fieldProps: {
        placeholder: t('description'),
        allowClear: true,
      },
      render: (_, record) => {
        const text = String(record.description ?? '').trim();
        return text ? (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>
            {text.length > 60 ? `${text.slice(0, 60)}…` : text}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        );
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 155,
      render: (_, record) => {
        if (!record.createdAt) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        const d = dayjs(record.createdAt);
        // 过滤零值时间戳导致的 1970-01-01 占位日期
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
      // 搜索专用：时间范围 → created_at__gte/lte
      title: t('createdAtRange'),
      dataIndex: 'created_at_range',
      valueType: 'dateTimeRange',
      hideInTable: true,
      fieldProps: { showTime: true, presets: [
        { label: t('dateRange.today'), value: [dayjs().startOf('day'), dayjs().endOf('day')] },
        { label: t('dateRange.yesterday'), value: [dayjs().subtract(1, 'day').startOf('day'), dayjs().subtract(1, 'day').endOf('day')] },
        { label: t('dateRange.thisWeek'), value: [dayjs().startOf('week'), dayjs().endOf('week')] },
        { label: t('dateRange.lastWeek'), value: [dayjs().subtract(1, 'week').startOf('week'), dayjs().subtract(1, 'week').endOf('week')] },
        { label: t('dateRange.thisMonth'), value: [dayjs().startOf('month'), dayjs().endOf('month')] },
        { label: t('dateRange.lastMonth'), value: [dayjs().subtract(1, 'month').startOf('month'), dayjs().subtract(1, 'month').endOf('month')] },
      ] },
      search: {
        transform: (value: Parameters<typeof dayjs>[0][]) => ({
          created_at__gte: value?.[0]
            ? dayjs(value[0]).format('YYYY-MM-DD HH:mm:ss')
            : undefined,
          created_at__lte: value?.[1]
            ? dayjs(value[1]).format('YYYY-MM-DD HH:mm:ss')
            : undefined,
        }),
      },
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 150,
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
                setEditingRow(record);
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
                description: t('deleteConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <>
      <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
        <ListTable<contentservicev1_ContentModel>
          actionRef={actionRef}
          columns={columns}
          headerTitle={t('modelList')}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
              },
              formValues: Object.fromEntries(
                Object.entries(params).filter(
                  ([key]) => !['current', 'pageSize'].includes(key),
                ),
              ),
              orderBy: ['-created_at'],
            });

            const response = await fetchListContentModels(query);

            return {
              data: response.items || [],
              total: Number(response.total ?? 0),
              success: true,
            };
          
}}
          rowKey="id"
          search={{
            labelWidth: 'auto',
            defaultCollapsed: true,
            span: 6,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          toolBarRender={() => [
            <TableExportButton
              key="export"
              fetcher={fetchListContentModels}
              columns={columns}
              filename="content-models"
            />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              size="small"
              onClick={() => {
                setEditingRow(null);
                setDrawerOpen(true);
              }}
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
        />
      </div>

      <ContentModelDrawer
        open={drawerOpen}
        data={editingRow}
        onClose={() => {
          setDrawerOpen(false);
          setEditingRow(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default ContentModelList;
