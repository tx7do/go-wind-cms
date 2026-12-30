import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_Navigation } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import { App, Button, Tag } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import {
  fetchListNavigations,
  useDeleteNavigation,
} from '@/api/hooks/navigation';
import { fetchListLanguages } from '@/api/hooks/language';
import {
  getBoolLabel,
  getLocationColor,
  getLocationLabel,
  locationOptions,
} from './constants';
import NavigationDrawer from './NavigationDrawer';

interface NavigationListProps {
  currentNavigationId: number | null;
  onNavigationSelect: (navigationId: number, name?: string) => void;
}

/**
 * 导航列表（主表）：点击行联动右侧导航项列表
 */
const NavigationList: React.FC<NavigationListProps> = ({
  currentNavigationId,
  onNavigationSelect,
}) => {
  const { t } = useTranslation('navigation');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingRow, setEditingRow] = useState<siteservicev1_Navigation | null>(null);
  const [languageOptions, setLanguageOptions] = useState<
    { label: string; value: string }[]
  >([]);

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const resp = await fetchListLanguages(
          new PaginationQuery({ orderBy: ['sortOrder'] }),
        );
        if (!active) return;
        setLanguageOptions(
          resp.items?.map((lang: { nativeName?: string; languageCode?: string }) => ({
            label: lang.nativeName
              ? `${lang.nativeName} (${lang.languageCode || ''})`
              : lang.languageCode || '',
            value: lang.languageCode || '',
          })) || [],
        );
      } catch (error) {
        console.error('Failed to load language list:', error);
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  const openEdit = (record: siteservicev1_Navigation) => {
    setEditingRow(record);
    setDrawerMode('edit');
    setDrawerOpen(true);
  };

  const deleteMutation = useDeleteNavigation({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listNavigations'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<siteservicev1_Navigation>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 150,
      fixed: 'left',
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('namePlaceholder'),
      },
      render: (_, record) => {
        const selected =
          currentNavigationId !== null && Number(record.id) === currentNavigationId;
        return (
          <span
            style={{
              fontWeight: selected ? 600 : 500,
              color: selected
                ? 'var(--gowind-primary-text, var(--ant-color-primary))'
                : 'var(--ant-color-text)',
            }}
          >
            {record.name || '—'}
          </span>
        );
      },
    },
    {
      title: t('location'),
      dataIndex: 'location',
      width: 120,
      valueType: 'select',
      fieldProps: {
        options: locationOptions(t),
        allowClear: true,
        placeholder: t('locationPlaceholder'),
      },
      render: (_, record) => (
        <Tag
          color={getLocationColor(record.location ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getLocationLabel(t, record.location ?? '')}
        </Tag>
      ),
    },
    {
      title: t('locale'),
      dataIndex: 'locale',
      width: 92,
      valueType: 'select',
      fieldProps: {
        options: languageOptions,
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('localePlaceholder'),
      },
      render: (_, record) =>
        record.locale ? (
          <Tag
            style={{
              marginInlineEnd: 0,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 11,
            }}
          >
            {record.locale}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('isActive'),
      dataIndex: 'isActive',
      search: false,
      width: 78,
      render: (_, record) => {
        const active = Boolean(record.isActive);
        return (
          <span
            style={{
              color: active ? '#52c41a' : 'var(--ant-color-text-quaternary)',
              fontWeight: active ? 500 : 400,
            }}
          >
            {getBoolLabel(t, active)}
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
        paddingRight: 6,
        height: '100%',
        minHeight: 0,
        display: 'flex',
        flexDirection: 'column',
      }}
    >
      <ListTable<siteservicev1_Navigation>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('moduleName')}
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

          const response = await fetchListNavigations(query);
          const items = response.items || [];

          // 首次加载自动选中首个导航，避免右侧面板长时间空白
          if (currentNavigationId === null && items.length > 0) {
            const first = items[0];
            const idNum = Number(first.id);
            if (Number.isFinite(idNum) && idNum > 0) {
              onNavigationSelect(idNum, first.name);
            }
          }

          return {
            data: items,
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
            fetcher={fetchListNavigations}
            columns={columns}
            filename="navigations"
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
        scroll={{ x: 700 }}
        onRow={(record) => ({
          onClick: () => {
            const idNum = Number(record.id);
            if (Number.isFinite(idNum) && idNum > 0) {
              onNavigationSelect(idNum, record.name);
            }
          },
          style: { cursor: 'pointer' },
          className:
            currentNavigationId !== null && Number(record.id) === currentNavigationId
              ? 'ant-table-row-selected'
              : undefined,
        })}
      />

      <NavigationDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingRow}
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

export default NavigationList;
