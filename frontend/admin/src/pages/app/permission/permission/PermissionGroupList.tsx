import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import TableActions from '@/components/common/TableActions';
import ListTable from '@/components/common/ListTable';
import { App, Button, Input, Select, Tag } from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  NodeCollapseOutlined,
  NodeExpandOutlined,
  PlusOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@/core';
import { fetchListPermissionGroups, useDeletePermissionGroup } from '@/api/hooks/permission-group';
import { getStatusMap, getStatusOptions } from './constants';
import PermissionGroupDrawer from './PermissionGroupDrawer';

interface PermissionGroupListProps {
  currentGroupId: string | null;
  onGroupSelect: (groupId: string, group?: Record<string, unknown>) => void;
}

/**
 * 权限分组列表（树形表格）
 */
const PermissionGroupList: React.FC<PermissionGroupListProps> = ({
  currentGroupId,
  onGroupSelect,
}) => {
  const { t } = useTranslation('permission-group');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingGroup, setEditingGroup] = useState<Record<string, unknown> | null>(null);

  // 树形展开控制
  const [treeData, setTreeData] = useState<Array<Record<string, unknown>>>([]);
  const [expandedRowKeys, setExpandedRowKeys] = useState<readonly React.Key[]>([]);

  // 受控搜索栏（避免 ProTable QueryFilter 在窄栏自动退化为垂直居中布局）
  const [searchDraft, setSearchDraft] = useState<{
    name?: string;
    module?: string;
    status?: string;
  }>({});
  const [searchParams, setSearchParams] = useState<{
    name?: string;
    module?: string;
    status?: string;
  }>({});

  const handleSearch = () => {
    setSearchParams({
      name: searchDraft.name?.trim() || undefined,
      module: searchDraft.module?.trim() || undefined,
      status: searchDraft.status || undefined,
    });
  };

  const handleReset = () => {
    setSearchDraft({});
    setSearchParams({});
  };

  const statusMap = getStatusMap(t);

  // 清理 API 返回树形数据中的空 children 数组
  const cleanEmptyChildren = (nodes: Array<{ children?: unknown[] }>): void => {
    nodes.forEach((n) => {
      if (n.children) {
        if (n.children.length === 0) {
          delete n.children;
        } else {
          cleanEmptyChildren(n.children as Array<{ children?: unknown[] }>);
        }
      }
    });
  };

  // 删除 mutation
  const deleteMutation = useDeletePermissionGroup({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPermissionGroups'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 展开全部
  const handleExpandAll = (data: Array<Record<string, unknown>>) => {
    const keys: React.Key[] = [];
    const collectKeys = (items: Array<{ id?: React.Key; children?: unknown[] }>) => {
      items.forEach((item) => {
        if (item.id !== undefined) keys.push(item.id);
        if (item.children?.length) collectKeys(item.children as Array<{ id?: React.Key; children?: unknown[] }>);
      });
    };
    collectKeys(data as Array<{ id?: React.Key; children?: unknown[] }>);
    setExpandedRowKeys(keys);
  };

  // 折叠全部
  const handleCollapseAll = () => {
    setExpandedRowKeys([]);
  };

  // 列配置
  const columns: ProColumns<Record<string, unknown>>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 180,
      ellipsis: true,
      render: (_, record) => <span className="font-medium">{(record.name as string) || '-'}</span>,
    },
    {
      title: t('module'),
      dataIndex: 'module',
      width: 150,
      ellipsis: true,
      render: (_, record) =>
        record.module ? (
          <span className="inline-flex items-center rounded border border-slate-200 bg-slate-50 px-1.5 py-0.5 font-mono text-xs text-slate-700 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300">
            {record.module as string}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 84,
      valueType: 'select',
      fieldProps: {
        options: getStatusOptions(t),
      },
      render: (_, record) => {
        const status = record.status as keyof typeof statusMap;
        const config = statusMap[status] || { text: status, color: 'default' };
        return status ? (
          <Tag color={config.color} style={{ marginInlineEnd: 0 }}>{config.text}</Tag>
        ) : (
          <span className="text-slate-400">-</span>
        );
      },
    },
    {
      title: t('action'),
      valueType: 'option',
      fixed: 'right',
      width: 136,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setEditingGroup(record);
                setDrawerMode('edit');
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
              onClick: () => record.id && deleteMutation.mutate({ id: String(record.id) }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <>
      <div
        className="page-container-content flex flex-col"
        style={{ padding: '0 8px', height: '100%', gap: 12 }}
      >
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 8,
            padding: '12px 16px',
            borderRadius: 10,
            background: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border-secondary)',
            flexWrap: 'nowrap',
            overflow: 'hidden',
          }}
        >
          <Input
            allowClear
            placeholder={t('name')}
            value={searchDraft.name}
            onChange={(e) => setSearchDraft((s) => ({ ...s, name: e.target.value }))}
            onPressEnter={handleSearch}
            style={{ flex: 1, minWidth: 96 }}
          />
          <Input
            allowClear
            placeholder={t('module')}
            value={searchDraft.module}
            onChange={(e) => setSearchDraft((s) => ({ ...s, module: e.target.value }))}
            onPressEnter={handleSearch}
            style={{ flex: 1, minWidth: 96 }}
          />
          <Select
            allowClear
            placeholder={t('status')}
            options={getStatusOptions(t)}
            value={searchDraft.status}
            onChange={(v) => setSearchDraft((s) => ({ ...s, status: v }))}
            style={{ width: 104, flexShrink: 0 }}
          />
          <Button type="primary" icon={<SearchOutlined />} onClick={handleSearch}>
            {t('common:button.search', { defaultValue: '搜索' })}
          </Button>
          <Button icon={<ReloadOutlined />} onClick={handleReset}>
            {t('common:button.reset')}
          </Button>
        </div>

        <ListTable<Record<string, unknown>>
          actionRef={actionRef}
          columns={columns}
          headerTitle={false}
          params={searchParams}
          request={async (params) => {
            const query = new PaginationQuery({
              formValues: Object.fromEntries(
                Object.entries(params).filter(
                  ([key]) => !['current', 'pageSize'].includes(key),
                ),
              ),
            });

            const response = await fetchListPermissionGroups(query);
            const items = (response.items || []) as Array<Record<string, unknown>>;
            // API 已返回树形结构，只需清理空 children
            cleanEmptyChildren(items as Array<{ children?: unknown[] }>);
            setTreeData(items);

            // 默认展开全部
            const keys: React.Key[] = [];
            const collectKeys = (nodes: Array<{ id?: React.Key; children?: unknown[] }>) => {
              nodes.forEach((n) => {
                if (n.id !== undefined) keys.push(n.id);
                if (n.children?.length) collectKeys(n.children as Array<{ id?: React.Key; children?: unknown[] }>);
              });
            };
            collectKeys(items as Array<{ id?: React.Key; children?: unknown[] }>);
            setExpandedRowKeys(keys);

            return {
              data: items,
              total: Number((response as { total?: string | number }).total ?? items.length),
              success: true,
            };
          }}
          rowKey="id"
          search={false}
          pagination={false}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListPermissionGroups} columns={columns} filename="permission-groups" />,
            <Button
              key="expandAll"
              icon={<NodeExpandOutlined />}
              onClick={() => handleExpandAll(treeData)}
            >
              {t('expandAll')}
            </Button>,
            <Button
              key="collapseAll"
              icon={<NodeCollapseOutlined />}
              onClick={handleCollapseAll}
            >
              {t('collapseAll')}
            </Button>,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingGroup(null);
                setDrawerMode('create');
                setDrawerOpen(true);
              }}
            >
              {t('common:button.add')}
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
          expandable={{
            expandedRowKeys,
            onExpandedRowsChange: (keys) => setExpandedRowKeys(keys),
          }}
          onRow={(record) => ({
            onClick: () => {
              onGroupSelect(String(record.id ?? ''), record);
            },
            className: record.id === currentGroupId ? 'ant-table-row-selected' : undefined,
            style: {
              cursor: 'pointer',
            },
          })}
        />
      </div>

      <PermissionGroupDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingGroup}
        onClose={() => {
          setDrawerOpen(false);
          setEditingGroup(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default PermissionGroupList;
