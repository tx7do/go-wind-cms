import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_NavigationItem } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import { App, Button, Empty, Tag, Tooltip, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { Icon } from '@iconify/react';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import {
  fetchListNavigationItems,
  useDeleteNavigationItem,
} from '@/api/hooks/navigation-item';
import {
  getBoolLabel,
  getLinkTypeColor,
  getLinkTypeLabel,
  linkTypeOptions,
} from './constants';
import NavigationItemDrawer from './NavigationItemDrawer';

const { Text } = Typography;

interface NavigationItemListProps {
  navigationId: number | null;
  navigationName?: string;
}

// 图标缺前缀时补 carbon:（对齐 vben 侧约定）
function getIconName(icon: string): string {
  if (!icon) return '';
  if (icon.includes(':')) return icon;
  return `carbon:${icon}`;
}

/**
 * 清理空的 children: []，避免 AntD 树形表格对无子项的导航项渲染多余的展开 `+` 图标
 */
function normalizeItemTree(
  items: siteservicev1_NavigationItem[],
): siteservicev1_NavigationItem[] {
  return items.map((item) => {
    const children = (item as siteservicev1_NavigationItem & { children?: siteservicev1_NavigationItem[] }).children;
    const hasChildren = Array.isArray(children) && children.length > 0;
    if (!hasChildren) {
      return { ...item, children: undefined } as siteservicev1_NavigationItem;
    }
    return {
      ...item,
      children: normalizeItemTree(children),
    } as siteservicev1_NavigationItem;
  });
}

/**
 * 导航项列表（从表）：随左侧选中导航联动
 */
const NavigationItemList: React.FC<NavigationItemListProps> = ({
  navigationId,
  navigationName,
}) => {
  const { t } = useTranslation('navigation-item');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingRow, setEditingRow] = useState<siteservicev1_NavigationItem | null>(null);

  const openEdit = (record: siteservicev1_NavigationItem) => {
    setEditingRow(record);
    setDrawerMode('edit');
    setDrawerOpen(true);
  };

  const deleteMutation = useDeleteNavigationItem({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listNavigationItems'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 当选中导航变化时自动刷新列表
  useEffect(() => {
    actionRef.current?.reload();
  }, [navigationId]);

  const columns: ProColumns<siteservicev1_NavigationItem>[] = [
    {
      title: t('title'),
      dataIndex: 'title',
      width: 140,
      fixed: 'left',
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('titlePlaceholder'),
      },
      render: (_, record) => (
        <a
          onClick={() => openEdit(record)}
          style={{
            color: 'var(--gowind-primary-text, var(--ant-color-primary))',
            fontWeight: 500,
          }}
        >
          {record.title || '—'}
        </a>
      ),
    },
    {
      title: t('icon'),
      dataIndex: 'icon',
      search: false,
      width: 60,
      align: 'center',
      render: (_, record) =>
        record.icon ? (
          <Tooltip title={record.icon}>
            <span style={{ display: 'inline-flex', alignItems: 'center', color: 'var(--ant-color-text-secondary)' }}>
              <Icon icon={getIconName(record.icon)} width="1.25em" height="1.25em" />
            </span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('url'),
      dataIndex: 'url',
      search: false,
      width: 160,
      ellipsis: true,
      render: (_, record) =>
        record.url ? (
          <Text
            copyable={{ text: record.url }}
            ellipsis={{ tooltip: record.url }}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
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
      title: t('linkType'),
      dataIndex: 'linkType',
      width: 108,
      valueType: 'select',
      fieldProps: {
        options: linkTypeOptions(t),
        allowClear: true,
        placeholder: t('linkTypePlaceholder'),
      },
      render: (_, record) => (
        <Tag
          color={getLinkTypeColor(record.linkType ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getLinkTypeLabel(t, record.linkType ?? '')}
        </Tag>
      ),
    },
    {
      title: t('description'),
      dataIndex: 'description',
      search: false,
      width: 140,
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
      title: t('isOpenNewTab'),
      dataIndex: 'isOpenNewTab',
      search: false,
      width: 96,
      align: 'center',
      render: (_, record) => {
        const val = Boolean(record.isOpenNewTab);
        return (
          <span style={{ color: val ? 'var(--ant-color-text)' : 'var(--ant-color-text-quaternary)' }}>
            {getBoolLabel(t, val)}
          </span>
        );
      },
    },
    {
      title: t('isInvalid'),
      dataIndex: 'isInvalid',
      search: false,
      width: 84,
      align: 'center',
      render: (_, record) => {
        const invalid = Boolean(record.isInvalid);
        return invalid ? (
          <Tag color="red" style={{ marginInlineEnd: 0 }}>
            {getBoolLabel(t, true)}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>
            {getBoolLabel(t, false)}
          </span>
        );
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 140,
      render: (_, record) =>
        record.createdAt ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 148,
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
    <div
      style={{
        paddingLeft: 6,
        height: '100%',
        minHeight: 0,
        display: 'flex',
        flexDirection: 'column',
      }}
    >
      {navigationId ? (
        <ListTable<siteservicev1_NavigationItem>
          actionRef={actionRef}
          columns={columns}
          headerTitle={
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <span>{t('itemList')}</span>
              {navigationName && (
                <Tag color="blue" style={{ marginInlineEnd: 0, fontWeight: 400 }}>
                  {navigationName}
                </Tag>
              )}
            </div>
          }
          params={{ navigationId }}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
              },
              formValues: {
                ...Object.fromEntries(
                  Object.entries(params).filter(
                    ([key]) => !['current', 'pageSize'].includes(key),
                  ),
                ),
                navigationId,
              },
              orderBy: ['-created_at'],
            });

            const response = await fetchListNavigationItems(query);
            const normalized = normalizeItemTree(response.items || []);

            return {
              data: normalized,
              total: Number(response.total ?? 0),
              success: true,
            };
          }}
          rowKey="id"
          search={{
            labelWidth: 'auto',
            defaultCollapsed: false,
            collapseRender: false,
            span: 12,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
          }}
          toolBarRender={() => [
            <TableExportButton
              key="export"
              fetcher={fetchListNavigationItems}
              columns={columns}
              filename="navigation-items"
            />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingRow(null);
                setDrawerMode('create');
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
          cardBordered={false}
          scroll={{ x: 1020 }}
        />
      ) : (
        <div
          style={{
            flex: 1,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            borderRadius: 10,
            background: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={
              <span style={{ color: 'var(--ant-color-text-secondary)' }}>
                {t('selectNavigationFirst')}
              </span>
            }
          />
        </div>
      )}

      <NavigationItemDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingRow}
        navigationId={navigationId}
        onClose={() => {
          setDrawerOpen(false);
          setEditingRow(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </div>
  );
};

export default NavigationItemList;
