import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { App, Button, Tag, Tooltip, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { fetchListSocialAccounts, useDeleteSocialAccount } from '@/api/hooks/social';
import type { socialservicev1_SocialAccount } from '@/api/generated/admin/service/v1';
import { getPlatformColor, getPlatformLabel, platformOptions } from './constants';
import SocialAccountDrawer from './SocialAccountDrawer';

const { Text } = Typography;

/**
 * 社交账号列表页：租户在各社交平台上的发布身份管理
 */
const SocialAccountList = () => {
  const { t } = useTranslation('social');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingRow, setEditingRow] = useState<socialservicev1_SocialAccount | null>(null);

  const openEdit = (record: socialservicev1_SocialAccount) => {
    setEditingRow(record);
    setDrawerOpen(true);
  };

  const deleteMutation = useDeleteSocialAccount({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listSocialAccounts'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<socialservicev1_SocialAccount>[] = [
    {
      title: t('accountName'),
      dataIndex: 'name',
      width: 190,
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('accountNamePlaceholder'),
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
      title: t('platform'),
      dataIndex: 'platform',
      valueType: 'select',
      width: 120,
      fieldProps: {
        options: platformOptions(t),
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('platformPlaceholder'),
      },
      render: (_, record) => (
        <Tag
          color={getPlatformColor(record.platform ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getPlatformLabel(t, record.platform ?? '')}
        </Tag>
      ),
    },
    {
      title: t('handle'),
      dataIndex: 'handle',
      width: 210,
      ellipsis: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('handlePlaceholder'),
      },
      render: (_, record) =>
        record.handle ? (
          <Text
            copyable={{ text: record.handle }}
            ellipsis={{ tooltip: record.handle }}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
              maxWidth: '100%',
            }}
          >
            {record.handle}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('credentialHint'),
      dataIndex: 'credentialHint',
      search: false,
      width: 150,
      render: (_, record) =>
        record.credentialHint ? (
          <Text
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-tertiary)',
            }}
          >
            {record.credentialHint}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      valueType: 'select',
      width: 96,
      fieldProps: {
        allowClear: true,
        placeholder: t('allStatuses'),
        options: [
          { label: t('enabled'), value: 'true' },
          { label: t('disabled'), value: 'false' },
        ],
      },
      render: (_, record) =>
        record.isEnabled !== false ? (
          <Tag color="green" style={{ marginInlineEnd: 0 }}>
            {t('enabled')}
          </Tag>
        ) : (
          <Tag color="default" style={{ marginInlineEnd: 0 }}>
            {t('disabled')}
          </Tag>
        ),
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      search: false,
      ellipsis: true,
      render: (_, record) =>
        record.remark ? (
          <Tooltip title={record.remark}>
            <span style={{ color: 'var(--ant-color-text-secondary)' }}>
              {record.remark}
            </span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 148,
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
                description: t('deleteAccountConfirmDesc'),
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
      <ListTable<socialservicev1_SocialAccount>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('accountList')}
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

          const response = await fetchListSocialAccounts(query);

          return {
            data: response.items || [],
            total: Number(response.total) || 0,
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
          <Button
            key="create"
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditingRow(null);
              setDrawerOpen(true);
            }}
          >
            {t('createAccount')}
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
      />

      <SocialAccountDrawer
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
    </ContentContainer>
  );
};

export default SocialAccountList;
