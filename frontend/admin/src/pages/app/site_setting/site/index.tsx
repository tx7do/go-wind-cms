import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_Site } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { App, Button, Tag, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { fetchListSites, useDeleteSite } from '@/api/hooks/site';
import { fetchListLanguages } from '@/api/hooks/language';
import {
  getBoolLabel,
  getStatusColor,
  getStatusLabel,
  statusOptions,
} from './constants';
import SiteDrawer from './SiteDrawer';

const { Text } = Typography;

/**
 * 站点管理列表页
 */
const SiteList = () => {
  const { t } = useTranslation('site');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingSite, setEditingSite] = useState<siteservicev1_Site | null>(null);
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

  const openEdit = (record: siteservicev1_Site) => {
    setEditingSite(record);
    setDrawerMode('edit');
    setDrawerOpen(true);
  };

  const deleteMutation = useDeleteSite({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listSites'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<siteservicev1_Site>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 190,
      fixed: 'left',
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('namePlaceholder'),
      },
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
      title: t('slug'),
      dataIndex: 'slug',
      width: 170,
      fieldProps: {
        allowClear: true,
        placeholder: t('slugPlaceholder'),
      },
      render: (_, record) =>
        record.slug ? (
          <Text
            copyable={{ text: record.slug }}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {record.slug}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('domain'),
      dataIndex: 'domain',
      search: false,
      width: 220,
      ellipsis: true,
      render: (_, record) =>
        record.domain ? (
          <Text
            copyable={{ text: record.domain }}
            ellipsis={{ tooltip: record.domain }}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
              maxWidth: '100%',
            }}
          >
            {record.domain}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 100,
      valueType: 'select',
      fieldProps: {
        options: statusOptions(t),
        allowClear: true,
        placeholder: t('statusPlaceholder'),
      },
      render: (_, record) => (
        <Tag
          color={getStatusColor(record.status ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getStatusLabel(t, record.status ?? '')}
        </Tag>
      ),
    },
    {
      title: t('defaultLocale'),
      dataIndex: 'defaultLocale',
      width: 100,
      valueType: 'select',
      fieldProps: {
        options: languageOptions,
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('defaultLocalePlaceholder'),
      },
      render: (_, record) =>
        record.defaultLocale ? (
          <Tag
            style={{
              marginInlineEnd: 0,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 11,
            }}
          >
            {record.defaultLocale}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('template'),
      dataIndex: 'template',
      search: false,
      width: 120,
      render: (_, record) =>
        record.template ? (
          <span
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {record.template}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('theme'),
      dataIndex: 'theme',
      search: false,
      width: 140,
      render: (_, record) =>
        record.theme ? (
          <span
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {record.theme}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('isDefault'),
      dataIndex: 'isDefault',
      search: false,
      width: 96,
      align: 'center',
      render: (_, record) =>
        record.isDefault ? (
          <Tag color="blue" style={{ marginInlineEnd: 0 }}>
            {getBoolLabel(t, true)}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>
            {getBoolLabel(t, false)}
          </span>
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
    <ContentContainer>
      <ListTable<siteservicev1_Site>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('siteList')}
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

          const response = await fetchListSites(query);

          return {
            data: response.items || [],
            total: Number(response.total ?? 0),
            success: true,
          };
        }}
        rowKey="id"
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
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
            fetcher={fetchListSites}
            columns={columns}
            filename="sites"
          />,
          <Button
            key="create"
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditingSite(null);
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
        scroll={{ x: 1260 }}
      />

      <SiteDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingSite}
        onClose={() => {
          setDrawerOpen(false);
          setEditingSite(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </ContentContainer>
  );
};

export default SiteList;
