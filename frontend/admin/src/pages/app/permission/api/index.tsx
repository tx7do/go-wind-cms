import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import TableActions from '@/components/common/TableActions';
import ListTable from '@/components/common/ListTable';
import { Button, Popconfirm, Tag, Typography, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined, SyncOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import type { permissionservicev1_Api as Api } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@/core';
import { TABLE, METHOD_LIST } from '@/config/constants';
import { fetchListApis, useSyncApisApi, useDeleteApi } from '@/api/hooks/api';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getMethodColor } from './constants';
import ApiDrawer from './components/ApiDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * API管理页面
 */
const ApiManagement = () => {
  const { t } = useTranslation('api');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();

  const { message } = App.useApp();

  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedApi, setSelectedApi] = useState<Api | undefined>();

  // 删除操作
  const deleteMutation = useDeleteApi({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listApis'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 同步操作
  const syncMutation = useSyncApisApi({
    onSuccess: () => {
      message.success(t('syncSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listApis'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('syncFailed'));
    },
  });

  // 处理同步
  const handleSync = async () => {
    await syncMutation.mutateAsync();
  };

  // 列配置
  const columns: ProColumns<Api>[] = [
    {
      title: t('description'),
      dataIndex: 'description',
      width: 240,
      ellipsis: true,
      formItemProps: {
        rules: [{ max: 200, message: t('maxChars', { max: 200 }) }],
      },
      render: (_, record) =>
        record.description ? (
          <span>{record.description}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('path'),
      dataIndex: 'path',
      width: 300,
      ellipsis: true,
      render: (_, record) =>
        record.path ? (
          <Typography.Text
            copyable={{ text: record.path }}
            className="!mb-0 inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
          >
            {record.path}
          </Typography.Text>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('method'),
      dataIndex: 'method',
      width: 96,
      valueType: 'select',
      valueEnum: Object.fromEntries(
        METHOD_LIST.map((item) => [item.value, { text: item.label, status: 'Default' }]),
      ),
      render: (_, record) =>
        record.method ? (
          // Tag 预设色名不能当 CSS color 用：'success' 这类不是 <color>，整条声明被浏览器丢弃
          <Tag color={getMethodColor(record.method)} className="!m-0 font-mono text-[11px]">
            {record.method}
          </Tag>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('module'),
      dataIndex: 'module',
      width: 190,
      ellipsis: true,
      render: (_, record) =>
        record.module ? (
          <span className="font-mono text-xs text-slate-500 dark:text-slate-400">
            {record.module}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('moduleDescription'),
      dataIndex: 'moduleDescription',
      hideInSearch: true,
      ellipsis: true,
      render: (_, record) =>
        record.moduleDescription ? (
          <span>{record.moduleDescription}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 168,
      valueType: 'dateTime',
      hideInSearch: true,
      sorter: true,
      render: (_, record) =>
        record.createdAt ? (
          <span className="font-mono text-xs tabular-nums">
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      fixed: 'right',
      width: 150,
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
                setSelectedApi(record);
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
                description: t('deleteConfirmDesc', { path: record.path }),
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
      <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
        <div className="page-container-content flex flex-col">
          <ListTable<Api>
            actionRef={actionRef}
            columns={columns}
            request={async (params, sorter) => {
              // 构建查询对象
              const query = new PaginationQuery({
                paging: {
                  page: params.current || 1,
                  pageSize: params.pageSize || 10,
                },
                formValues: Object.fromEntries(
                  Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
                ),
                orderBy:
                  sorter && Object.keys(sorter).length > 0
                    ? Object.entries(sorter).map(([key, value]) =>
                        value === 'ascend' ? key : `-${key}`,
                      )
                    : undefined,
              });

              // 调用 API
              const response = await fetchListApis(query);

              // ProTable 要求返回格式：{ data, total, success }
              return {
                data: response.items || [],
                total: Number(response.total ?? 0),
                success: true,
              };
            
}}
            rowKey="id"
            search={{ optionRender: searchOptionRender,
              labelWidth: 'auto',
              defaultCollapsed: false, collapseRender: false,
            }}
            pagination={{
              defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
              showSizeChanger: true,
              showQuickJumper: true,
            }}
            toolBarRender={() => [
              <TableExportButton key="export" fetcher={fetchListApis} columns={columns} filename="apis" />,
              <Popconfirm
                key="sync"
                title={t('syncConfirmTitle')}
                description={t('syncConfirmDesc')}
                onConfirm={handleSync}
                okText={t('common:button.ok')}
                cancelText={t('common:button.cancel')}
              >
                <Button color="orange" variant="outlined" icon={<SyncOutlined />}>
                  {t('sync')}
                </Button>
              </Popconfirm>,
              <Button
                key="create"
                color="primary"
                variant="outlined"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedApi(undefined);
                  setDrawerOpen(true);
                }}
              >
                {t('common:button.add')}
              </Button>,
            ]}
            options={{
              density: true,
              fullScreen: true,
              setting: { settingIcon: <ColumnSlidersIcon /> },
              reload: true,
            }}
            size="middle"
            bordered
            cardBordered={false}
          />
        </div>
      </ContentContainer>

      {/* API 编辑/创建 Drawer */}
      <ApiDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedApi}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedApi(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default ApiManagement;
