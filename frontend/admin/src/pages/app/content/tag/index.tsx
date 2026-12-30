import { useRef, useState } from 'react';
import type { contentservicev1_Tag } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import { Button, Tag, App } from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  StarFilled,
} from '@ant-design/icons';
import { Icon } from '@iconify/react';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { useDeleteTag, fetchListTags } from '@/api/hooks/tag';
import TagDrawer from './components/TagDrawer';
import {
  getBoolLabel,
  getIconName,
  getTagStatusColor,
  getTagStatusLabel,
  pickTranslation,
  tagStatusOptions,
} from './constants';

/**
 * 标签管理列表页
 */
const TagList = () => {
  const { t, i18n } = useTranslation('tag');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  // 创建/编辑抽屉状态（原地操作不离开列表）
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  const deleteMutation = useDeleteTag({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listTags'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const handleCreate = () => {
    setEditingId(null);
    setDrawerOpen(true);
  };

  const handleEdit = (row: { id?: string }) => {
    if (!row.id) return;
    setEditingId(row.id);
    setDrawerOpen(true);
  };

  const columns: ProColumns<contentservicev1_Tag>[] = [
    {
      title: t('name'),
      dataIndex: 'translations.name',
      fixed: 'left',
      width: 160,
      ellipsis: true,
      fieldProps: {
        placeholder: t('name'),
        allowClear: true,
      },
      render: (_, record) => {
        const name = pickTranslation(record, i18n.language)?.name || '—';
        return (
          <a
            onClick={() => handleEdit(record)}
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
            {name}
          </a>
        );
      },
    },
    {
      title: t('description'),
      dataIndex: 'translations.description',
      ellipsis: true,
      fieldProps: {
        placeholder: t('description'),
        allowClear: true,
      },
      render: (_, record) => {
        const desc = pickTranslation(record, i18n.language)?.description;
        return desc ? (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>{desc}</span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        );
      },
    },
    {
      title: t('color'),
      dataIndex: 'color',
      search: false,
      width: 120,
      render: (_, record) =>
        record.color ? (
          <span style={{ alignItems: 'center', display: 'inline-flex', gap: 8 }}>
            <span
              style={{
                background: record.color,
                border: '1px solid rgba(255, 255, 255, 0.14)',
                borderRadius: 4,
                display: 'inline-block',
                flexShrink: 0,
                height: 14,
                width: 14,
              }}
            />
            <span
              style={{
                color: 'var(--ant-color-text-secondary)',
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                fontSize: 12,
              }}
            >
              {record.color}
            </span>
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('icon'),
      dataIndex: 'icon',
      search: false,
      align: 'center',
      width: 72,
      render: (_, record) =>
        record.icon ? (
          <Icon icon={getIconName(record.icon)} width="1.25em" height="1.25em" />
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('group'),
      dataIndex: 'group',
      align: 'center',
      width: 120,
      fieldProps: {
        placeholder: t('group'),
        allowClear: true,
      },
      render: (_, record) =>
        record.group ? (
          <Tag style={{ marginInlineEnd: 0, fontSize: 11 }}>{record.group}</Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('isFeatured'),
      dataIndex: 'isFeatured',
      valueType: 'select',
      align: 'center',
      width: 90,
      fieldProps: {
        allowClear: true,
        options: [
          { label: getBoolLabel(t, true), value: true },
          { label: getBoolLabel(t, false), value: false },
        ],
      },
      render: (_, record) =>
        record.isFeatured ? (
          <Tag color="gold" icon={<StarFilled />} style={{ marginInlineEnd: 0 }}>
            {getBoolLabel(t, true)}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
            {getBoolLabel(t, false)}
          </span>
        ),
    },
    {
      title: t('postCount'),
      dataIndex: 'postCount',
      search: false,
      align: 'center',
      width: 92,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>{record.postCount ?? 0}</span>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      valueType: 'select',
      align: 'center',
      width: 92,
      fieldProps: {
        allowClear: true,
        options: tagStatusOptions(t),
        showSearch: true,
      },
      render: (_, record) => (
        <Tag color={getTagStatusColor(record.status)} style={{ marginInlineEnd: 0 }}>
          {getTagStatusLabel(t, record.status)}
        </Tag>
      ),
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      search: false,
      align: 'center',
      width: 90,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>{record.sortOrder ?? 0}</span>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 148,
      render: (_, record) => (
        <span
          style={{
            color: 'var(--ant-color-text-secondary)',
            fontSize: 13,
            fontVariantNumeric: 'tabular-nums',
          }}
        >
          {record.createdAt ? dayjs(record.createdAt).format('YYYY-MM-DD HH:mm') : '—'}
        </span>
      ),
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
              onClick: () => handleEdit(record),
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
    <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
      <ListTable<contentservicev1_Tag>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('tagList')}
        request={async (params) => {
          const formValues: Record<string, unknown> = Object.fromEntries(
            Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
          );
          if (formValues.isFeatured !== undefined && formValues.isFeatured !== null) {
            formValues.is_featured = formValues.isFeatured;
            delete formValues.isFeatured;
          }

          const query = new PaginationQuery({
            paging: {
              page: params.current || 1,
              pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
            },
            formValues,
          });

          const response = await fetchListTags(query);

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
            fetcher={fetchListTags}
            columns={columns}
            filename="tags"
          />,
          <Button
            key="create"
            type="primary"
            icon={<PlusOutlined />}
            size="small"
            onClick={handleCreate}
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

      <TagDrawer
        open={drawerOpen}
        tagId={editingId}
        initialLang={i18n.language || 'zh-CN'}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => {
          setDrawerOpen(false);
          actionRef.current?.reload();
          queryClient.invalidateQueries({ queryKey: ['listTags'] });
        }}
      />
    </div>
  );
};

export default TagList;
