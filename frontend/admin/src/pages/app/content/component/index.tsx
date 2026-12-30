import { useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import { App, Button, Tag, Typography } from 'antd';
import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import type { contentservicev1_ComponentDefinition as ComponentDefinition } from '@/api/generated/admin/service/v1';
import {
  useDeleteComponentDefinition,
  useListComponentDefinitions,
} from '@/api/hooks/component-definition';
import ComponentDrawer from './components/ComponentDrawer';

/**
 * 组件定义管理页（内容建模 Components）：列表搜索 + 侧滑抽屉字段构建器。
 */
const ComponentDefinitionManagement = () => {
  const { t } = useTranslation('component-definition');
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(null);

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingRecord, setEditingRecord] = useState<ComponentDefinition | null>(null);
  const [searchFilter, setSearchFilter] = useState<{ code?: string; name?: string }>({});

  const listQuery = useListComponentDefinitions();
  const deleteMutation = useDeleteComponentDefinition();

  const rawData = useMemo(
    () => (listQuery.data?.items ?? []) as ComponentDefinition[],
    [listQuery.data?.items],
  );

  const filteredData = useMemo(() => {
    const codeKw = (searchFilter.code ?? '').trim().toLowerCase();
    const nameKw = (searchFilter.name ?? '').trim().toLowerCase();
    if (!codeKw && !nameKw) return rawData;
    return rawData.filter((item) => {
      const codeOk = !codeKw || (item.code ?? '').toLowerCase().includes(codeKw);
      const nameOk =
        !nameKw ||
        (item.name ?? '').toLowerCase().includes(nameKw) ||
        (item.description ?? '').toLowerCase().includes(nameKw);
      return codeOk && nameOk;
    });
  }, [rawData, searchFilter]);

  const openCreate = () => {
    setEditingRecord(null);
    setDrawerOpen(true);
  };

  const openEdit = (record: ComponentDefinition) => {
    setEditingRecord(record);
    setDrawerOpen(true);
  };

  const handleDelete = async (record: ComponentDefinition) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      listQuery.refetch();
    } catch (error) {
      console.error('Delete component definition failed:', error);
    }
  };

  const columns: ProColumns<ComponentDefinition>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      search: false,
      align: 'center',
      width: 68,
      render: (_, record) => (
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontSize: 12,
            fontVariantNumeric: 'tabular-nums',
          }}
        >
          {record.id}
        </span>
      ),
    },
    {
      title: t('name'),
      dataIndex: 'name',
      width: 180,
      ellipsis: true,
      fieldProps: {
        placeholder: t('name'),
        allowClear: true,
      },
      render: (_, record) => (
        <a
          onClick={() => openEdit(record)}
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
          {record.name || '—'}
        </a>
      ),
    },
    {
      title: t('code'),
      dataIndex: 'code',
      width: 190,
      ellipsis: true,
      fieldProps: {
        placeholder: t('code'),
        allowClear: true,
      },
      render: (_, record) =>
        record.code ? (
          <Typography.Text
            copyable={{ text: record.code }}
            ellipsis={{ tooltip: record.code }}
            style={{
              color: 'var(--ant-color-text-secondary)',
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              maxWidth: '100%',
            }}
          >
            {record.code}
          </Typography.Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('description'),
      dataIndex: 'description',
      search: false,
      ellipsis: true,
      render: (_, record) =>
        record.description ? (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>{record.description}</span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('fieldCount'),
      dataIndex: 'fieldCount',
      search: false,
      align: 'center',
      width: 90,
      render: (_, record) => {
        const count = Number(record.fieldCount || 0);
        return count > 0 ? (
          <Tag
            color="blue"
            style={{ borderRadius: 999, fontVariantNumeric: 'tabular-nums', marginInlineEnd: 0 }}
          >
            {count}
          </Tag>
        ) : (
          <span
            style={{
              color: 'var(--ant-color-text-tertiary)',
              fontVariantNumeric: 'tabular-nums',
            }}
          >
            0
          </span>
        );
      },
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
              onClick: () => openEdit(record),
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: { title: t('deleteConfirm') },
              onClick: () => handleDelete(record),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer>
      <ListTable<ComponentDefinition>
        headerTitle={t('title')}
        actionRef={actionRef}
        loading={listQuery.isPending}
        rowKey="id"
        columns={columns}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        request={async (params) => {
          setSearchFilter({
            code: typeof params.code === 'string' ? params.code : undefined,
            name: typeof params.name === 'string' ? params.name : undefined,
          });
          return {
            data: filteredData,
            total: filteredData.length,
            success: true,
          };
        }}
        dataSource={filteredData}
        toolBarRender={() => [
          <Button
            key="create"
            type="primary"
            size="small"
            icon={<PlusOutlined />}
            onClick={openCreate}
          >
            {t('create')}
          </Button>,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: () => {
            listQuery.refetch();
          },
        }}
        size="small"
        bordered
        cardBordered={false}
        pagination={{
          pageSize: 10,
          showSizeChanger: true,
        }}
      />

      <ComponentDrawer
        open={drawerOpen}
        record={editingRecord}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => {
          setDrawerOpen(false);
          listQuery.refetch();
        }}
      />
    </ContentContainer>
  );
};

export default ComponentDefinitionManagement;
