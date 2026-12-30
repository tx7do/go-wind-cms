import { useRef, useState } from 'react';
import type { contentservicev1_Category } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import { Button, Image, Tag, App } from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  NodeCollapseOutlined,
  NodeExpandOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { Icon } from '@iconify/react';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { fetchListCategories, useDeleteCategory } from '@/api/hooks/category';
import CategoryDrawer from './components/CategoryDrawer';
import {
  getCategoryStatusColor,
  getCategoryStatusLabel,
  getBoolLabel,
  pickTranslation,
  categoryStatusOptions,
} from './constants';

// 列表需要的字段掩码（保证树形 children 返回）
const LIST_FIELD_MASK =
  'id,status,sort_order,is_nav,icon,code,thumbnail,post_count,direct_post_count,available_languages,parent_id,children,created_by,created_at,translations,translations.id,translations.language_code,translations.name,translations.slug,translations.description,translations.cover_image';

const thumbStyle: React.CSSProperties = {
  border: '1px solid var(--ant-color-border-secondary)',
  borderRadius: 6,
  objectFit: 'cover',
};

/**
 * 分类管理列表页（树形表格：子分类挂在 children 下）
 */
const CategoryList = () => {
  const { t, i18n } = useTranslation('category');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  // 创建/编辑抽屉状态（原地操作不离开分类树）
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  const openCreate = () => {
    setEditingId(null);
    setDrawerOpen(true);
  };

  const openEdit = (id?: string) => {
    if (!id) return;
    setEditingId(id);
    setDrawerOpen(true);
  };

  // 树形展开受控：allParentKeys 记录真正含子分类的父节点 id，为空时不显示展开/收起按钮
  const [expandedKeys, setExpandedKeys] = useState<readonly React.Key[]>([]);
  const [allParentKeys, setAllParentKeys] = useState<React.Key[]>([]);

  const deleteMutation = useDeleteCategory({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listCategories'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<contentservicev1_Category>[] = [
    {
      title: t('name'),
      dataIndex: 'translations',
      fixed: 'left',
      width: 200,
      ellipsis: true,
      fieldProps: {
        placeholder: t('name'),
        allowClear: true,
      },
      render: (_, record) => {
        const name = pickTranslation(record, i18n.language)?.name || record.code || '—';
        return (
          <a
            onClick={() => openEdit(record.id)}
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
            {name}
          </a>
        );
      },
    },
    {
      title: t('icon'),
      dataIndex: 'icon',
      search: false,
      align: 'center',
      width: 72,
      render: (_, record) =>
        record.icon ? (
          <Icon icon={record.icon} width="1.25em" height="1.25em" />
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('thumbnail'),
      dataIndex: 'thumbnail',
      search: false,
      align: 'center',
      width: 82,
      render: (_, record) =>
        record.thumbnail ? (
          <Image src={record.thumbnail} width={48} height={32} style={thumbStyle} />
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('coverImage'),
      dataIndex: 'coverImage',
      search: false,
      align: 'center',
      width: 82,
      render: (_, record) => {
        const cover = pickTranslation(record, i18n.language)?.coverImage;
        return cover ? (
          <Image src={cover} width={48} height={32} style={thumbStyle} />
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        );
      },
    },
    {
      title: t('description'),
      dataIndex: 'description',
      search: false,
      ellipsis: true,
      render: (_, record) => {
        const desc = pickTranslation(record, i18n.language)?.description;
        return desc ? (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>{desc}</span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        );
      },
    },
    {
      title: t('isNav'),
      dataIndex: 'isNav',
      valueType: 'select',
      align: 'center',
      width: 90,
      fieldProps: {
        allowClear: true,
        options: [
          { label: getBoolLabel(t, true), value: true },
          { label: getBoolLabel(t, false), value: false },
        ],
      },
      render: (_, record) =>
        record.isNav ? (
          <Tag color="blue" style={{ marginInlineEnd: 0 }}>
            {getBoolLabel(t, true)}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
            {getBoolLabel(t, false)}
          </span>
        ),
    },
    {
      title: t('postCount'),
      dataIndex: 'postCount',
      search: false,
      align: 'center',
      width: 96,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>{record.postCount ?? 0}</span>
      ),
    },
    {
      title: t('directPostCount'),
      dataIndex: 'directPostCount',
      search: false,
      align: 'center',
      width: 112,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums', color: 'var(--ant-color-text-secondary)' }}>
          {record.directPostCount ?? 0}
        </span>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      valueType: 'select',
      align: 'center',
      width: 96,
      fieldProps: {
        allowClear: true,
        options: categoryStatusOptions(t),
        showSearch: true,
      },
      render: (_, record) => (
        <Tag color={getCategoryStatusColor(record.status)} style={{ marginInlineEnd: 0 }}>
          {getCategoryStatusLabel(t, record.status)}
        </Tag>
      ),
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      search: false,
      align: 'center',
      width: 92,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>{record.sortOrder ?? 0}</span>
      ),
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 150,
      render: (_, record) => (
        <span
          style={{
            color: 'var(--ant-color-text-secondary)',
            fontSize: 13,
            fontVariantNumeric: 'tabular-nums',
          }}
        >
          {record.createdAt ? dayjs(record.createdAt).format('YYYY-MM-DD HH:mm') : '—'}
        </span>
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
              onClick: () => openEdit(record.id),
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
    <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
      <ListTable<contentservicev1_Category>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('categoryList')}
        request={async (params) => {
          const formValues: Record<string, unknown> = Object.fromEntries(
            Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
          );
          if (formValues.isNav !== undefined && formValues.isNav !== null) {
            formValues.is_nav = formValues.isNav;
            delete formValues.isNav;
          }

          const query = new PaginationQuery({
            paging: {
              page: params.current || 1,
              pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
            },
            formValues,
            fieldMask: LIST_FIELD_MASK,
          });

          const response = await fetchListCategories(query);

          // 递归清洗空的 children: [] → undefined，避免叶子分类渲染无意义的假「+」图标
          const normalizeTree = (
            items: contentservicev1_Category[],
          ): contentservicev1_Category[] =>
            items.map((item) => {
              const rawChildren = item.children as contentservicev1_Category[] | undefined;
              const children =
                rawChildren && rawChildren.length > 0 ? normalizeTree(rawChildren) : undefined;
              return { ...item, children };
            });

          const normalized = normalizeTree(response.items || []);

          // 收集真正含子分类的父节点 id
          const collectParentIds = (items: contentservicev1_Category[]): React.Key[] =>
            items.flatMap((item) =>
              item.children?.length && item.id !== undefined
                ? [item.id, ...collectParentIds(item.children as contentservicev1_Category[])]
                : [],
            );
          const parentIds = collectParentIds(normalized);
          setAllParentKeys(parentIds);
          setExpandedKeys(parentIds);

          return {
            data: normalized,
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
        }}
        toolBarRender={() => {
          const allExpanded =
            allParentKeys.length > 0 &&
            allParentKeys.every((k) => expandedKeys.includes(k));
          return [
            allParentKeys.length > 0 && (
              <Button
                key="toggleExpand"
                size="small"
                icon={allExpanded ? <NodeCollapseOutlined /> : <NodeExpandOutlined />}
                onClick={() => setExpandedKeys(allExpanded ? [] : allParentKeys)}
              >
                {allExpanded ? t('collapseAll') : t('expandAll')}
              </Button>
            ),
            <TableExportButton
              key="export"
              fetcher={fetchListCategories}
              columns={columns}
              filename="categories"
            />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              size="small"
              onClick={openCreate}
            >
              {t('create')}
            </Button>,
          ].filter(Boolean);
        }}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: true,
        }}
        size="small"
        bordered
        cardBordered={false}
        scroll={{ x: 1200 }}
        expandable={{
          expandedRowKeys: expandedKeys,
          onExpandedRowsChange: (keys: readonly React.Key[]) => setExpandedKeys(keys),
        }}
      />

      <CategoryDrawer
        open={drawerOpen}
        categoryId={editingId}
        initialLang={i18n.language || 'zh-CN'}
        onClose={() => setDrawerOpen(false)}
        onSuccess={() => {
          setDrawerOpen(false);
          actionRef.current?.reload();
          queryClient.invalidateQueries({ queryKey: ['listCategories'] });
        }}
      />
    </div>
  );
};

export default CategoryList;
