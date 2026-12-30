import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_SiteSetting } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { App, Button, Tag, Tooltip, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { fetchListSiteSettings, useDeleteSiteSetting } from '@/api/hooks/site-setting';
import { fetchListLanguages } from '@/api/hooks/language';
import { fetchListSites } from '@/api/hooks/site';
import { getTypeColor, getTypeLabel, typeOptions } from './constants';
import SiteSettingDrawer from './SiteSettingDrawer';

const { Text } = Typography;

const HEX_COLOR_RE = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$/;

function renderSettingValue(record: siteservicev1_SiteSetting) {
  const raw = record.value ?? '';
  if (!raw) {
    return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
  }

  if (record.type === 'SETTING_TYPE_BOOLEAN') {
    const enabled = String(raw) === 'true';
    return (
      <Tag color={enabled ? 'green' : 'default'} style={{ marginInlineEnd: 0 }}>
        {enabled ? 'true' : 'false'}
      </Tag>
    );
  }

  if (HEX_COLOR_RE.test(raw.trim())) {
    const color = raw.trim();
    return (
      <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
        <span
          style={{
            width: 12,
            height: 12,
            borderRadius: 3,
            background: color,
            border: '1px solid rgba(255,255,255,0.2)',
            flexShrink: 0,
          }}
        />
        <Text
          copyable={{ text: color }}
          style={{
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          {color}
        </Text>
      </span>
    );
  }

  if (record.type === 'SETTING_TYPE_NUMBER') {
    return <span style={{ fontVariantNumeric: 'tabular-nums' }}>{raw}</span>;
  }

  if (record.type === 'SETTING_TYPE_JSON') {
    let tooltipText = raw;
    try {
      tooltipText = JSON.stringify(JSON.parse(raw), null, 2);
    } catch {
      // 非合法 JSON 直接原样展示
    }
    return (
      <Tooltip
        title={
          <pre
            style={{
              margin: 0,
              maxHeight: 280,
              overflow: 'auto',
              fontSize: 11,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            }}
          >
            {tooltipText}
          </pre>
        }
      >
        <Text
          ellipsis
          style={{
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
            color: 'var(--ant-color-text-secondary)',
            maxWidth: '100%',
          }}
        >
          {raw}
        </Text>
      </Tooltip>
    );
  }

  if (record.type === 'SETTING_TYPE_URL' || record.type === 'SETTING_TYPE_EMAIL') {
    return (
      <Text
        copyable={{ text: raw }}
        ellipsis={{ tooltip: raw }}
        style={{
          fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
          fontSize: 12,
          maxWidth: '100%',
        }}
      >
        {raw}
      </Text>
    );
  }

  return (
    <Tooltip title={raw}>
      <span style={{ color: 'var(--ant-color-text-secondary)' }}>{raw}</span>
    </Tooltip>
  );
}

/**
 * 站点配置列表页
 */
const SiteSettingList = () => {
  const { t } = useTranslation('site-setting');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingRow, setEditingRow] = useState<siteservicev1_SiteSetting | null>(null);
  const [languageOptions, setLanguageOptions] = useState<
    { label: string; value: string }[]
  >([]);
  const [siteOptions, setSiteOptions] = useState<
    { label: string; value: string }[]
  >([]);
  const [siteNameMap, setSiteNameMap] = useState<Map<string, string>>(new Map());

  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const [langResp, siteResp] = await Promise.all([
          fetchListLanguages(new PaginationQuery({ orderBy: ['sortOrder'] })),
          fetchListSites(new PaginationQuery({ paging: { page: 1, pageSize: 100 } })),
        ]);
        if (!active) return;
        setLanguageOptions(
          langResp.items?.map((lang: { nativeName?: string; languageCode?: string }) => ({
            label: lang.nativeName
              ? `${lang.nativeName} (${lang.languageCode || ''})`
              : lang.languageCode || '',
            value: lang.languageCode || '',
          })) || [],
        );
        const items = siteResp.items || [];
        const nameMap = new Map<string, string>();
        const opts = items.map((site) => {
          const id = String(site.id ?? '');
          const label = site.slug
            ? `${site.name || `#${id}`} (${site.slug})`
            : site.name || `#${id}`;
          nameMap.set(id, site.name || `#${id}`);
          return { label, value: id };
        });
        setSiteOptions(opts);
        setSiteNameMap(nameMap);
      } catch (error) {
        console.error('Failed to load languages or sites:', error);
      }
    })();
    return () => {
      active = false;
    };
  }, []);

  const openEdit = (record: siteservicev1_SiteSetting) => {
    setEditingRow(record);
    setDrawerMode('edit');
    setDrawerOpen(true);
  };

  const deleteMutation = useDeleteSiteSetting({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listSiteSettings'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<siteservicev1_SiteSetting>[] = [
    {
      title: t('label'),
      dataIndex: 'label',
      width: 180,
      fixed: 'left',
      fieldProps: {
        allowClear: true,
        placeholder: t('labelPlaceholder'),
      },
      render: (_, record) => (
        <a
          onClick={() => openEdit(record)}
          style={{
            color: 'var(--gowind-primary-text, var(--ant-color-primary))',
            fontWeight: 500,
          }}
        >
          {record.label || '—'}
        </a>
      ),
    },
    {
      title: t('key'),
      dataIndex: 'key',
      width: 200,
      fieldProps: {
        allowClear: true,
        placeholder: t('keyPlaceholder'),
      },
      render: (_, record) =>
        record.key ? (
          <Text
            copyable={{ text: record.key }}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {record.key}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('value'),
      dataIndex: 'value',
      search: false,
      ellipsis: true,
      render: (_, record) => renderSettingValue(record),
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 112,
      valueType: 'select',
      fieldProps: {
        options: typeOptions(t),
        allowClear: true,
        showSearch: true,
        placeholder: t('typePlaceholder'),
      },
      render: (_, record) => (
        <Tag color={getTypeColor(record.type ?? '')} style={{ marginInlineEnd: 0 }}>
          {getTypeLabel(t, record.type ?? '')}
        </Tag>
      ),
    },
    {
      title: t('siteLabel'),
      dataIndex: 'siteId',
      width: 150,
      valueType: 'select',
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('selectSitePlaceholder'),
        options: siteOptions,
      },
      render: (_, record) => {
        const id = record.siteId !== undefined && record.siteId !== null ? String(record.siteId) : '';
        if (!id) return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        const name = siteNameMap.get(id);
        return name ? (
          <Tooltip title={`${name} (#${id})`}>
            <span style={{ color: 'var(--ant-color-text-secondary)' }}>{name}</span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-tertiary)' }}>#{id}</span>
        );
      },
    },
    {
      title: t('locale'),
      dataIndex: 'locale',
      width: 100,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('localePlaceholder'),
        options: languageOptions,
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
      <ListTable<siteservicev1_SiteSetting>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('settingList')}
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

          const response = await fetchListSiteSettings(query);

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
            fetcher={fetchListSiteSettings}
            columns={columns}
            filename="site-settings"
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
        scroll={{ x: 1220 }}
      />

      <SiteSettingDrawer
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
    </ContentContainer>
  );
};

export default SiteSettingList;
