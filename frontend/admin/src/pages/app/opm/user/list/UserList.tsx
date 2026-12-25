import { useRef, useState, useEffect } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import TableActions from '@/components/common/TableActions';
import ListTable from '@/components/common/ListTable';
import { Button, Tag, App } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined, InfoCircleOutlined, LockOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import type { identityservicev1_User } from '@/api/generated/admin/service/v1';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { useProTableScrollY } from '@/hooks/useProTableScrollY';
import { useMutation } from '@tanstack/react-query';
import { apiClient } from '@/api/client';
import { fetchListUsers, useDeleteUser } from '@/api/hooks/user';
import { useUserStore } from '@/stores/user';
import { parseResourceHiddenFields } from '@/core/access';
import { getUserStatusMap, getUserStatusOptions } from '../constants';
import UserDrawer from './UserDrawer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

interface UserListProps {
  tenantId: string | undefined;
  orgUnitId: string | undefined;
}

/**
 * 用户列表（右侧）
 */
const UserList: React.FC<UserListProps> = ({ tenantId, orgUnitId }) => {
  const { t } = useTranslation('user');
  const actionRef = useRef<ActionType>(null);
  const containerRef = useRef<HTMLDivElement>(null);
  const tableScrollY = useProTableScrollY(containerRef);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const navigate = useNavigate();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingUser, setEditingUser] = useState<identityservicev1_User | null>(null);

  const statusMap = getUserStatusMap(t);

  // 字段权限：当前用户在 User 资源上被隐藏的字段，命中的列整列不渲染
  const hiddenFieldEntries = useUserStore((s) => s.hiddenFields);
  const userHiddenFields = parseResourceHiddenFields(hiddenFieldEntries, 'User');

  // 当 tenantId 或 orgUnitId 变化时自动刷新列表
  useEffect(() => {
    actionRef.current?.reload();
  }, [tenantId, orgUnitId]);

  // 删除 mutation
  const deleteMutation = useDeleteUser({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listUsers'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 管理端救援重置：清空目标用户 TOTP 因子（认证器丢失解锁用）
  // 仅平台侧操作者（tenantId='0'）显示救援重置；非平台用户由后端权限兜底
  const operatorTenantId = useUserStore((s) => s.tenantId);
  const isPlatformOperator = operatorTenantId === '0';
  const resetMfaMutation = useMutation({
    mutationFn: (userId: string) => apiClient.mFAService.ResetUserMFA({ userId }),
    onSuccess: () => {
      message.success(t('resetMfaSuccess'));
    },
    onError: (error: Error) => {
      message.error(error.message || t('resetMfaFailed'));
    },
  });

  // 列配置

  const columns: ProColumns<identityservicev1_User>[] = ([
    {
      title: t('username'),
      dataIndex: 'username',
      width: 120,
      fixed: 'left',
    },
    {
      title: t('realname'),
      dataIndex: 'realname',
      width: 130,
    },
    {
      title: t('nickname'),
      dataIndex: 'nickname',
      width: 100,
    },
    {
      title: t('email'),
      dataIndex: 'email',
      width: 160,
    },
    {
      title: t('mobile'),
      dataIndex: 'mobile',
      width: 130,
    },
    {
      title: t('orgUnitIds'),
      dataIndex: 'orgUnitNames',
      width: 130,
      hideInSearch: true,
      render: (_, record) => (
        <span>
          {(record.orgUnitNames || []).map((name: string, idx: number) => (
            <Tag key={idx} style={{ marginBottom: 2 }}>
              {name}
            </Tag>
          ))}
        </span>
      ),
    },
    {
      title: t('positionIds'),
      dataIndex: 'positionNames',
      width: 130,
      hideInSearch: true,
      render: (_, record) => (
        <span>
          {(record.positionNames || []).map((name: string, idx: number) => (
            <Tag key={idx} color="blue" style={{ marginBottom: 2 }}>
              {name}
            </Tag>
          ))}
        </span>
      ),
    },
    {
      title: t('roleIds'),
      dataIndex: 'roleNames',
      width: 120,
      hideInSearch: true,
      render: (_, record) => (
        <span>
          {(record.roleNames || []).map((name: string, idx: number) => (
            <Tag key={idx} color="purple" style={{ marginBottom: 2 }}>
              {name}
            </Tag>
          ))}
        </span>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      width: 95,
      valueType: 'select',
      fieldProps: {
        options: getUserStatusOptions(t),
      },
      render: (_, record) => {
        const status = record.status as string;
        const config = statusMap[status] || { text: status, color: 'default' };
        return <Tag color={config.color}>{config.text}</Tag>;
      },
    },
    {
      title: t('lastLoginAt'),
      dataIndex: 'lastLoginAt',
      width: 160,
      hideInSearch: true,
      render: (_, record) => {
        if (!record.lastLoginAt) return '-';
        return formatTimestamp(record.lastLoginAt);
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      width: 160,
      hideInSearch: true,
      render: (_, record) => {
        if (!record.createdAt) return '-';
        return formatTimestamp(record.createdAt);
      },
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      width: 200,
      hideInSearch: true,
      ellipsis: true,
    },
    {
      title: t('action'),
      valueType: 'option',
      // 实测三钮内容 223px（用户详情 93 + 编辑 65 + 删除 65）+ 单元格内边距 16px ≈ 239，
      // 230 放不下会把「删除」截成省略号；取上游「3 钮 220-250」定式上限
      width: 250,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'detail',
              label: t('detail'),
              icon: <InfoCircleOutlined />,
              onClick: () => navigate(`/opm/users/detail/${record.id}`),
            },
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setEditingUser(record);
                setDrawerMode('edit');
                setDrawerOpen(true);
              },
            },
            ...(isPlatformOperator
              ? [
                  {
                    key: 'resetMfa',
                    label: t('resetMfa'),
                    icon: <LockOutlined />,
                    confirm: {
                      title: t('resetMfaConfirmTitle'),
                      description: t('resetMfaConfirmDesc'),
                    },
                    onClick: () => record.id && resetMfaMutation.mutate(record.id),
                  },
                ]
              : []),
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () => record.id && deleteMutation.mutate(record.id),
            },
          ]}
        />
      ),
    },
  ] satisfies ProColumns<identityservicev1_User>[]).filter((col) => {
    const key = typeof col.dataIndex === 'string' ? col.dataIndex : undefined;
    return !key || !userHiddenFields.has(key);
  });

  return (
    <>
      <div
        ref={containerRef}
        className="page-container-content"
        style={{ padding: '0 8px', height: '100%' }}
      >
        <ListTable<identityservicev1_User>
          actionRef={actionRef}
          columns={columns}
          headerTitle={false}
          params={{ tenantId, orgUnitId }}
          request={async (params) => {
            const formValues: Record<string, unknown> = {
              ...Object.fromEntries(
                Object.entries(params).filter(
                  ([key]) => !['current', 'pageSize', 'tenantId', 'orgUnitId'].includes(key),
                ),
              ),
            };
            // tenantId 存在时带上租户筛选
            if (tenantId != null) {
              formValues.tenant_id = tenantId;
            }
            // orgUnitId 存在时带上组织筛选
            if (orgUnitId != null) {
              formValues.org_unit_id = orgUnitId;
            }
            const query = new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
              },
              formValues,
            });

            const response = await fetchListUsers(query);

            return {
              data: response.items || [],
              total: Number(response.total ?? 0),
              success: true,
            };
          
}}
          rowKey="id"
          search={{ optionRender: searchOptionRender,
            labelWidth: 'auto',
            defaultCollapsed: true,
          }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListUsers} columns={columns} filename="users" />,
            <Button
              key="create"
              color="primary"
              variant="outlined"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingUser(null);
                setDrawerMode('create');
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
          size="small"
          bordered
          cardBordered={false}
          scroll={{ y: tableScrollY }}
        />
      </div>

      <UserDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingUser}
        tenantId={tenantId}
        onClose={() => {
          setDrawerOpen(false);
          setEditingUser(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default UserList;

/**
 * 格式化 wellKnownTimestamp（秒级或毫秒级时间戳）
 */
function formatTimestamp(ts: unknown): string {
  if (!ts) return '-';
  let ms: number;
  if (typeof ts === 'object' && ts !== null && 'seconds' in ts && (ts as { seconds?: unknown }).seconds !== undefined) {
    const obj = ts as { seconds?: string | number; nanos?: number };
    // protobuf Timestamp: { seconds: string|number, nanos?: number }
    ms = Number(obj.seconds) * 1000 + Math.floor((obj.nanos || 0) / 1e6);
  } else if (typeof ts === 'number') {
    ms = ts > 1e12 ? ts : ts * 1000;
  } else if (typeof ts === 'string') {
    ms = new Date(ts).getTime();
  } else {
    return '-';
  }
  const d = new Date(ms);
  if (isNaN(d.getTime())) return '-';
  const pad = (n: number) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}
