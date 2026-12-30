import { useRef, useState, useEffect } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import TableActions from '@/components/common/TableActions';
import ListTable from '@/components/common/ListTable';
import { Button, Tag, App, Empty } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { fetchListDictEntries, useDeleteDictEntry } from '@/api/hooks/dict';
import { enableBoolOptions, getEnableColor, getEnableLabel, getEntryLabel } from './constants';
import DictEntryDrawer from './DictEntryDrawer';
import { usePreferencesStore } from '@/core/preferences/store';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import type { dictservicev1_DictType } from '@/api/generated/admin/service/v1';

interface DictEntryListProps {
  typeId: number | string | null;
  typeInfo?: dictservicev1_DictType | null;
}

/**
 * 字典条目列表（右侧）
 */
const DictEntryList: React.FC<DictEntryListProps> = ({ typeId, typeInfo }) => {
  const { t } = useTranslation('dict-entry');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  // 获取当前语言
  const locale = usePreferencesStore((state) => state.preferences.app.locale);

type DictEntryRow = {
  id?: string;
  typeId?: string | number;
  entryValue?: string;
  numericValue?: number;
  sortOrder?: number;
  isEnabled?: boolean;
  i18n?: Record<string, { description?: string; entryLabel?: string }>;
};
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingEntry, setEditingEntry] = useState<DictEntryRow | null>(null);

  // 当 typeId 变化时自动刷新列表
  useEffect(() => {
    if (typeId) {
      actionRef.current?.reload();
    }
  }, [typeId]);

  // 删除 mutation
  const deleteMutation = useDeleteDictEntry({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listDictEntries'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 列配置
  const columns: ProColumns<DictEntryRow>[] = [
    {
      title: t('entryLabel'),
      dataIndex: 'entryLabel',
      width: 150,
      fixed: 'left',
      render: (_, record) => getEntryLabel(record, locale),
    },
    {
      title: t('entryValue'),
      dataIndex: 'entryValue',
      width: 150,
      render: (_, record) => (
        <span className="font-mono text-xs">{record.entryValue || '-'}</span>
      ),
    },
    {
      title: t('numericValue'),
      dataIndex: 'numericValue',
      width: 95,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono tabular-nums">{record.numericValue ?? '-'}</span>
      ),
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      width: 95,
      align: 'right',
      hideInSearch: true,
      render: (_, record) => (
        <span className="font-mono tabular-nums">{record.sortOrder ?? '-'}</span>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'isEnabled',
      width: 95,
      valueType: 'select',
      fieldProps: {
        options: enableBoolOptions(t),
      },
      render: (_, record) => (
        <Tag color={getEnableColor(Boolean(record.isEnabled))}>
          {getEnableLabel(t, Boolean(record.isEnabled))}
        </Tag>
      ),
    },
    {
      title: t('action'),
      valueType: 'option',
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
                setEditingEntry(record);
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
              onClick: () => record.id && deleteMutation.mutate({ ids: [record.id] }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <>
      <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
        {typeId ? (
          <ListTable<DictEntryRow>
            actionRef={actionRef}
            columns={columns}
            headerTitle={
              typeInfo ? (
                <span className="flex items-center gap-2">
                  <span>{typeInfo.typeName}</span>
                  {typeInfo.typeCode ? (
                    <span className="rounded bg-blue-500/10 px-1.5 py-0.5 font-mono text-xs font-normal text-blue-500 dark:text-blue-400">
                      {typeInfo.typeCode}
                    </span>
                  ) : null}
                </span>
              ) : false
            }
            params={{ typeId }}
            request={async (params) => {
              const query = new PaginationQuery({
                paging: {
                  page: params.current || 1,
                  pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
                },
                formValues: {
                  ...Object.fromEntries(
                    Object.entries(params).filter(
                      ([key]) => !['current', 'pageSize', 'typeId'].includes(key),
                    ),
                  ),
                  type_id: typeId,
                },
              });

              const response = await fetchListDictEntries(query);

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
              <TableExportButton key="export" fetcher={fetchListDictEntries} columns={columns} filename="dict-entries" />,
              <Button
                key="create"
                type="primary"
                icon={<PlusOutlined />}
                onClick={() => {
                  setEditingEntry(null);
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
            bordered
            cardBordered={false}
          />
        ) : (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', height: '100%' }}>
            <Empty description={t('selectTypeFirst')} />
          </div>
        )}
      </div>

      <DictEntryDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingEntry}
        typeId={typeId!}
        onClose={() => {
          setDrawerOpen(false);
          setEditingEntry(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />
    </>
  );
};

export default DictEntryList;
