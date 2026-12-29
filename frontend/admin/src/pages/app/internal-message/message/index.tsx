import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import dayjs from 'dayjs';
import TableExportButton from '@/components/common/TableExportButton';
import TableActions from '@/components/common/TableActions';
import ListTable from '@/components/common/ListTable';
import { Button, Tag, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { internal_messageservicev1_InternalMessage as InternalMessage } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@/core';
import {
  fetchListInternalMessages,
  useDeleteInternalMessage,
} from '@/api/hooks/internal-message';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { getStatusMap, getStatusOptions, getTypeMap, getTypeOptions } from './constants';
import MessageDrawer from './components/MessageDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

/**
 * 内部消息列表页面
 */
const InternalMessageList = () => {
  const { t } = useTranslation('internal-message');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  // Drawer 状态管理
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [selectedMessage, setSelectedMessage] = useState<InternalMessage | undefined>();

  const statusMap = getStatusMap(t);
  const typeMap = getTypeMap(t);

  // 删除操作
  const deleteMutation = useDeleteInternalMessage({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listInternalMessages'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置
  const columns: ProColumns<InternalMessage>[] = [
    {
      title: t('title'),
      dataIndex: 'title',
      width: 280,
      ellipsis: true,
    },
    {
      title: t('categoryName'),
      dataIndex: 'categoryName',
      width: 140,
      hideInSearch: true,
      render: (_, record) =>
        record.categoryName ? (
          <Tag className="!m-0">{record.categoryName}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 110,
      valueType: 'select',
      fieldProps: {
        options: getStatusOptions(t),
      },
      render: (_, record) => {
        const status = record.status as keyof typeof statusMap;
        const config = statusMap[status] || { text: status, color: 'default' };
        return status ? (
          <Tag color={config.color}>{config.text}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 110,
      valueType: 'select',
      fieldProps: {
        options: getTypeOptions(t),
      },
      render: (_, record) => {
        const type = String((record as unknown as { type?: string }).type ?? '') as keyof typeof typeMap;
        const config = typeMap[type] || { text: type, color: 'default' };
        return type ? (
          <Tag color={config.color}>{config.text}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('senderName'),
      dataIndex: 'senderName',
      width: 130,
      hideInSearch: true,
      render: (_, record) =>
        record.senderName ? (
          <span className="font-mono text-xs">{record.senderName}</span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 168,
      hideInSearch: true,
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
                setDrawerMode('edit');
                setSelectedMessage(record);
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
      <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
        <div className="page-container-content flex flex-col">
          <ListTable<InternalMessage>
            actionRef={actionRef}
            columns={columns}
            request={async (params) => {
              const formValues: Record<string, unknown> = {};
              // 过滤搜索参数
              Object.entries(params).forEach(([key, value]) => {
                if (!['current', 'pageSize'].includes(key) && value !== undefined) {
                  formValues[key] = value;
                }
              });

              const query = new PaginationQuery({
                formValues,
              });

              const response = await fetchListInternalMessages(query);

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
            pagination={false}
            toolBarRender={() => [
              <TableExportButton key="export" fetcher={fetchListInternalMessages} columns={columns} filename="im-messages" />,
              <Button
                key="create"
                color="primary"
                variant="outlined"
                icon={<PlusOutlined />}
                onClick={() => {
                  setDrawerMode('create');
                  setSelectedMessage(undefined);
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

      {/* 消息编辑/创建 Drawer */}
      <MessageDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={selectedMessage}
        onClose={() => {
          setDrawerOpen(false);
          setSelectedMessage(undefined);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default InternalMessageList;
