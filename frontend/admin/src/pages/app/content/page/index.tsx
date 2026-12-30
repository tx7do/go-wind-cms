import { useRef, useState } from 'react';
import type { contentservicev1_Page } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import PagesTransferButtons from './PagesTransferButtons';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import { Button, Input, Tag, Typography, App } from 'antd';
import {
  CheckOutlined,
  CloseOutlined,
  DeleteOutlined,
  EditOutlined,
  NodeCollapseOutlined,
  NodeExpandOutlined,
  PlusOutlined,
  SendOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import {
  useApprovePageReview,
  useRejectPageReview,
  useSubmitPageReview,
} from '@/api/hooks/page';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { fetchListPages, useDeletePage } from '@/api/hooks/page';
import {
  getBoolLabel,
  getEditorTypeColor,
  getEditorTypeLabel,
  getPageStatusColor,
  getPageStatusLabel,
  getPageTypeColor,
  getPageTypeLabel,
  pageStatusOptions,
  pickTranslation,
} from './constants';

/**
 * 页面管理列表页（树形表格：子页面挂在 children 下，对齐 vben 侧 treeConfig）
 */
const PageList = () => {
  const { t, i18n } = useTranslation('page');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const { message, modal } = App.useApp();

  // 树形展开受控：allParentKeys 记录真正含子页面的父节点 id，为空时不显示展开/折叠按钮
  const [expandedKeys, setExpandedKeys] = useState<readonly React.Key[]>([]);
  const [allParentKeys, setAllParentKeys] = useState<React.Key[]>([]);

  // 发布审批：提交审核 / 通过 / 驳回（权限卡点=接口管理把 review 端点绑角色）
  const submitReviewMutation = useSubmitPageReview();
  const approveReviewMutation = useApprovePageReview();
  const rejectReviewMutation = useRejectPageReview();

  const deleteMutation = useDeletePage({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPages'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const columns: ProColumns<contentservicev1_Page>[] = [
    {
      title: t('title'),
      dataIndex: 'translations.title',
      fixed: 'left',
      width: 260,
      ellipsis: true,
      search: false,
      render: (_, record) => {
        const title = pickTranslation(record, i18n.language)?.title || '';
        const slug = record.slug || pickTranslation(record, i18n.language)?.slug || '';
        const label = title || slug || '—';
        return (
          <a
            onClick={() => navigate(`/content/pages/edit/${record.id}?lang=${i18n.language}`)}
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
            {label}
          </a>
        );
      },
    },
    {
      title: t('slug'),
      dataIndex: 'slug',
      width: 200,
      ellipsis: true,
      fieldProps: {
        placeholder: t('slug'),
        allowClear: true,
      },
      render: (_, record) => {
        const slug = record.slug || pickTranslation(record, i18n.language)?.slug || '';
        if (!slug) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        return (
          <Typography.Text
            copyable={{ text: slug }}
            ellipsis={{ tooltip: slug }}
            style={{
              color: 'var(--ant-color-text-secondary)',
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              maxWidth: '100%',
            }}
          >
            {slug}
          </Typography.Text>
        );
      },
    },
    {
      title: t('type'),
      dataIndex: 'type',
      valueType: 'select',
      width: 110,
      fieldProps: {
        allowClear: true,
        options: [
          'PAGE_TYPE_DEFAULT',
          'PAGE_TYPE_HOME',
          'PAGE_TYPE_ERROR_404',
          'PAGE_TYPE_ERROR_500',
          'PAGE_TYPE_CUSTOM',
        ].map((value) => ({ label: t(`typeMap.${value}`), value })),
        showSearch: true,
      },
      render: (_, record) => (
        <Tag color={getPageTypeColor(record.type)} style={{ marginInlineEnd: 0 }}>
          {getPageTypeLabel(t, record.type)}
        </Tag>
      ),
    },
    {
      title: t('status'),
      dataIndex: 'status',
      valueType: 'select',
      width: 100,
      fieldProps: {
        allowClear: true,
        options: pageStatusOptions(t),
        showSearch: true,
      },
      render: (_, record) => (
        <Tag color={getPageStatusColor(record.status)} style={{ marginInlineEnd: 0 }}>
          {getPageStatusLabel(t, record.status)}
        </Tag>
      ),
    },
    {
      title: t('editorType'),
      dataIndex: 'editorType',
      valueType: 'select',
      width: 105,
      fieldProps: {
        allowClear: true,
        options: [
          { label: getEditorTypeLabel(t, 'EDITOR_TYPE_MARKDOWN'), value: 'EDITOR_TYPE_MARKDOWN' },
          { label: getEditorTypeLabel(t, 'EDITOR_TYPE_RICH_TEXT'), value: 'EDITOR_TYPE_RICH_TEXT' },
        ],
      },
      render: (_, record) => (
        <Tag color={getEditorTypeColor(record.editorType)} style={{ marginInlineEnd: 0 }}>
          {getEditorTypeLabel(t, record.editorType)}
        </Tag>
      ),
    },
    {
      title: t('showInNavigation'),
      dataIndex: 'showInNavigation',
      valueType: 'select',
      align: 'center',
      width: 115,
      fieldProps: {
        allowClear: true,
        options: [
          { label: getBoolLabel(t, true), value: true },
          { label: getBoolLabel(t, false), value: false },
        ],
      },
      render: (_, record) =>
        record.showInNavigation ? (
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
      title: t('disallowComment'),
      dataIndex: 'disallowComment',
      valueType: 'select',
      align: 'center',
      width: 105,
      fieldProps: {
        allowClear: true,
        options: [
          { label: getBoolLabel(t, true), value: true },
          { label: getBoolLabel(t, false), value: false },
        ],
      },
      render: (_, record) =>
        record.disallowComment ? (
          <Tag color="warning" style={{ marginInlineEnd: 0 }}>
            {getBoolLabel(t, true)}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
            {getBoolLabel(t, false)}
          </span>
        ),
    },
    {
      title: t('authorName'),
      dataIndex: 'authorName',
      search: false,
      width: 140,
      ellipsis: true,
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      search: false,
      align: 'center',
      width: 90,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>
          {record.sortOrder ?? 0}
        </span>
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
      width: 240,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => navigate(`/content/pages/edit/${record.id}?lang=${i18n.language}`),
            },
            // 发布审批动作：草稿可提交审核；审核中可通过/驳回（状态机校验在 core 双保险）
            {
              key: 'submit-review',
              label: t('review.submit'),
              icon: <SendOutlined />,
              tooltip: t('review.submitTitle'),
              hidden: !(record.status === 'PAGE_STATUS_DRAFT' && !record.inProgress),
              confirm: {
                title: t('review.submitTitle'),
                description: t('review.submitConfirmDesc'),
              },
              onClick: async () => {
                try {
                  await submitReviewMutation.mutateAsync({ pageId: record.id as string });
                  message.success(t('review.submitted'));
                  actionRef.current?.reload();
                } catch (error) {
                  console.error('Submit page review failed:', error);
                }
              },
            },
            {
              key: 'approve-review',
              label: t('review.approve'),
              icon: <CheckOutlined />,
              success: true,
              tooltip: t('review.approveTitle'),
              hidden: !record.inProgress,
              confirm: {
                title: t('review.approveTitle'),
                description: t('review.approveConfirmDesc'),
              },
              onClick: async () => {
                try {
                  await approveReviewMutation.mutateAsync({ pageId: record.id as string });
                  message.success(t('review.approved'));
                  actionRef.current?.reload();
                } catch (error) {
                  console.error('Approve page review failed:', error);
                }
              },
            },
            {
              key: 'reject-review',
              label: t('review.reject'),
              icon: <CloseOutlined />,
              tooltip: t('review.rejectTitle'),
              hidden: !record.inProgress,
              onClick: () => {
                let reason = '';
                modal.confirm({
                  title: t('review.rejectTitle'),
                  content: (
                    <Input.TextArea
                      placeholder={t('review.reasonPlaceholder')}
                      onChange={(e) => {
                        reason = e.target.value;
                      }}
                    />
                  ),
                  okText: t('common:button.ok'),
                  cancelText: t('common:button.cancel'),
                  onOk: async () => {
                    try {
                      await rejectReviewMutation.mutateAsync({
                        pageId: record.id as string,
                        reason,
                      });
                      message.success(t('review.rejected'));
                      actionRef.current?.reload();
                    } catch (error) {
                      console.error('Reject page review failed:', error);
                    }
                  },
                });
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
    <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
      <ListTable<contentservicev1_Page>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('pageList')}
        request={async (params) => {
          const formValues: Record<string, unknown> = Object.fromEntries(
            Object.entries(params).filter(
              ([key]) => !['current', 'pageSize'].includes(key),
            ),
          );
          // 表单驼峰字段统一转后端 snake_case 列名
          if (formValues.editorType !== undefined && formValues.editorType !== null) {
            formValues.editor_type = formValues.editorType;
            delete formValues.editorType;
          }
          if (formValues.showInNavigation !== undefined && formValues.showInNavigation !== null) {
            formValues.show_in_navigation = formValues.showInNavigation;
            delete formValues.showInNavigation;
          }
          if (formValues.disallowComment !== undefined && formValues.disallowComment !== null) {
            formValues.disallow_comment = formValues.disallowComment;
            delete formValues.disallowComment;
          }

          const query = new PaginationQuery({
            paging: {
              page: params.current || 1,
              pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
            },
            formValues,
          });

          const response = await fetchListPages(query);

          // 递归清洗空的 children: [] → undefined，避免平级行渲染无意义的假「+」展开按钮
          const normalizeTree = (items: contentservicev1_Page[]): contentservicev1_Page[] =>
            items.map((item) => {
              const rawChildren = item.children as contentservicev1_Page[] | undefined;
              const children =
                rawChildren && rawChildren.length > 0 ? normalizeTree(rawChildren) : undefined;
              return { ...item, children };
            });

          const normalized = normalizeTree(response.items || []);

          // 收集所有真正含子页面的父节点 id
          const collectParentIds = (items: contentservicev1_Page[]): React.Key[] =>
            items.flatMap((item) =>
              item.children?.length && item.id !== undefined
                ? [item.id, ...collectParentIds(item.children as contentservicev1_Page[])]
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
          defaultCollapsed: true,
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
              fetcher={fetchListPages}
              columns={columns}
              filename="pages"
            />,
            <PagesTransferButtons
              key="transfer"
              onChanged={() => actionRef.current?.reload()}
            />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              size="small"
              onClick={() => navigate(`/content/pages/create?lang=${i18n.language}`)}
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
        scroll={{ x: 1300 }}
        expandable={{
          expandedRowKeys: expandedKeys,
          onExpandedRowsChange: (keys: readonly React.Key[]) => setExpandedKeys(keys),
        }}
      />
    </div>
  );
};

export default PageList;
