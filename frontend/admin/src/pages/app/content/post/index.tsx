import { useEffect, useRef, useState } from 'react';
import type { contentservicev1_Post } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import PostTransferButtons from './PostTransferButtons';
import {
  useApprovePostReview,
  useRejectPostReview,
  useSubmitPostReview,
} from '@/api/hooks/post-review';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import type React from 'react';
import { Button, Input, Tabs, Tag, Typography, App } from 'antd';
import {
  CheckOutlined,
  CloseOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  SendOutlined,
  StarFilled,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { useDeletePost, fetchListPosts } from '@/api/hooks/post';
import { fetchFlattenedCategoryOptions } from '@/api/hooks/category';
import {
  getBoolLabel,
  getEditorTypeColor,
  getEditorTypeLabel,
  getPostStatusColor,
  getPostStatusLabel,
  postStatusOptions,
  pickTranslation,
} from './constants';

/** 状态 Tab：ALL 之外为 POST_STATUS_* 枚举名；REVIEW 为审核中（DRAFT + in_progress 组合过滤） */
const ALL_STATUS = 'ALL';
const REVIEW_STATUS = 'REVIEW';
const COUNT_REFRESH_THROTTLE_MS = 3000;

// 列表字段掩码（对齐 vben 侧，避免大字段拖慢列表；去除了重复的 is_featured）
const LIST_FIELD_MASK =
  'id,status,sort_order,is_featured,author_name,available_languages,created_at,code,editor_type,disallow_comment,in_progress,auto_summary,translations.id,translations.post_id,translations.language_code,translations.title,translations.summary';

/**
 * 帖子管理列表页（状态 Tab 带计数；Tab 是唯一的状态筛选入口，重置不清 Tab 是有意行为）
 */
const PostList = () => {
  const { t, i18n } = useTranslation('post');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const { message, modal } = App.useApp();

  const [activeStatus, setActiveStatus] = useState<string>(ALL_STATUS);
  const [statusCounts, setStatusCounts] = useState<Record<string, number>>({});
  const [categoryOptions, setCategoryOptions] = useState<
    { label: string; value: string }[]
  >([]);

  const countThrottleRef = useRef({ lastAt: 0, inFlight: false, queued: false });

  const deleteMutation = useDeletePost({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listPosts'] });
      refreshCounts(true);
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  // 发布审批：提交审核 / 通过 / 驳回（权限卡点=接口管理把 review 端点绑角色）
  const submitReviewMutation = useSubmitPostReview();
  const approveReviewMutation = useApprovePostReview();
  const rejectReviewMutation = useRejectPostReview();

  /**
   * 刷新各状态 Tab 的计数（每次一个 pageSize=1 的计数查询，取 total）
   * uint64 经 JSON 序列化是字符串，需强转数字
   */
  const refreshCounts = async (force = false) => {
    const now = Date.now();
    const gate = countThrottleRef.current;
    if (!force && now - gate.lastAt < COUNT_REFRESH_THROTTLE_MS) return;
    if (gate.inFlight) {
      gate.queued = true;
      return;
    }
    gate.inFlight = true;
    gate.lastAt = now;
    try {
      const keys = [ALL_STATUS, ...postStatusOptions(t).map((o) => o.value as string), REVIEW_STATUS];
      const entries = await Promise.all(
        keys.map(async (key) => {
          try {
            const resp = await fetchListPosts(
              new PaginationQuery({
                paging: { page: 1, pageSize: 1 },
                formValues:
                  key === ALL_STATUS
                    ? {}
                    : key === REVIEW_STATUS
                      ? { status: 'POST_STATUS_DRAFT', in_progress: true }
                      : { status: key },
                fieldMask: 'id',
              }),
            );
            return [key, resp.total] as const;
          } catch {
            return [key, undefined] as const;
          }
        }),
      );
      const next: Record<string, number> = {};
      for (const [key, total] of entries) {
        const n = Number(total);
        if (Number.isFinite(n)) {
          next[key] = n;
        }
      }
      setStatusCounts(next);
    } finally {
      gate.inFlight = false;
      if (gate.queued) {
        gate.queued = false;
        refreshCounts(true);
      }
    }
  };

  useEffect(() => {
    refreshCounts();
    fetchFlattenedCategoryOptions(i18n.language)
      .then(setCategoryOptions)
      .catch((error: unknown) => {
        console.error('fetch category options failed:', error);
        setCategoryOptions([]);
      });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const columns: ProColumns<contentservicev1_Post>[] = [
    {
      title: t('postTitle'),
      dataIndex: 'title',
      fixed: 'left',
      width: 280,
      ellipsis: true,
      fieldProps: {
        placeholder: t('postTitle'),
        allowClear: true,
      },
      render: (_, record) => {
        const title = pickTranslation(record, i18n.language)?.title || '-';
        return (
          <a
            onClick={() => navigate(`/content/posts/edit/${record.id}?lang=${i18n.language}`)}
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
            {title}
          </a>
        );
      },
    },
    {
      title: t('slug'),
      dataIndex: 'code',
      width: 220,
      ellipsis: true,
      fieldProps: {
        placeholder: t('slug'),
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
      // 仅搜索入口：分类筛选（查询时转 category_ids__in 数组走连接表）
      title: t('category'),
      dataIndex: 'categoryIds',
      valueType: 'select',
      hideInTable: true,
      fieldProps: {
        options: categoryOptions,
        showSearch: true,
        mode: 'multiple',
        allowClear: true,
        maxTagCount: 'responsive',
        filterOption: (input: string, option?: { label?: string }) =>
          String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
      },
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
      title: t('authorName'),
      dataIndex: 'authorName',
      search: false,
      ellipsis: true,
      width: 110,
    },
    {
      title: t('status'),
      dataIndex: 'status',
      search: false,
      width: 95,
      render: (_, record) => (
        <Tag color={getPostStatusColor(record.status)} style={{ marginInlineEnd: 0 }}>
          {getPostStatusLabel(t, record.status)}
        </Tag>
      ),
    },
    {
      title: t('sortOrder'),
      dataIndex: 'sortOrder',
      search: false,
      align: 'center',
      width: 85,
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>
          {record.sortOrder ?? 0}
        </span>
      ),
    },
    {
      title: t('isFeatured'),
      dataIndex: 'isFeatured',
      valueType: 'select',
      align: 'center',
      width: 85,
      fieldProps: {
        allowClear: true,
        options: [
          { label: getBoolLabel(t, true), value: true },
          { label: getBoolLabel(t, false), value: false },
        ],
      },
      render: (_, record) =>
        record.isFeatured ? (
          <Tag color="gold" icon={<StarFilled />} style={{ marginInlineEnd: 0 }}>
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
      width: 90,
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
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 145,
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
              onClick: () => navigate(`/content/posts/edit/${record.id}?lang=${i18n.language}`),
            },
            // 发布审批动作：草稿可提交审核；审核中可通过/驳回（状态机校验在 core 双保险）
            {
              key: 'submit-review',
              label: t('review.submit'),
              icon: <SendOutlined />,
              tooltip: t('review.submitTitle'),
              hidden: !(record.status === 'POST_STATUS_DRAFT' && !record.inProgress),
              confirm: {
                title: t('review.submitTitle'),
                description: t('review.submitConfirmDesc'),
              },
              onClick: async () => {
                try {
                  await submitReviewMutation.mutateAsync({ postId: record.id as string });
                  message.success(t('review.submitted'));
                  actionRef.current?.reload();
                } catch (error) {
                  console.error('Submit review failed:', error);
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
                  await approveReviewMutation.mutateAsync({ postId: record.id as string });
                  message.success(t('review.approved'));
                  actionRef.current?.reload();
                } catch (error) {
                  console.error('Approve review failed:', error);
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
                      onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => {
                        reason = e.target.value;
                      }}
                    />
                  ),
                  okText: t('common:button.ok'),
                  cancelText: t('common:button.cancel'),
                  onOk: async () => {
                    try {
                      await rejectReviewMutation.mutateAsync({
                        postId: record.id as string,
                        reason,
                      });
                      message.success(t('review.rejected'));
                      actionRef.current?.reload();
                    } catch (error) {
                      console.error('Reject review failed:', error);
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

  const statusTabs = [
    { key: ALL_STATUS, label: t('statusAll') },
    ...postStatusOptions(t).map((o) => ({ key: o.value as string, label: o.label as string })),
    { key: REVIEW_STATUS, label: t('statusInReview') },
  ];

  return (
    <div className="page-container-content flex flex-col" style={{ padding: '0 8px', height: '100%' }}>
      <ListTable<contentservicev1_Post>
        actionRef={actionRef}
        columns={columns}
        headerTitle={
          <div style={{ display: 'flex', alignItems: 'center', gap: 16, flexWrap: 'wrap' }}>
            <span>{t('postList')}</span>
            <Tabs
              size="small"
              activeKey={activeStatus}
              onChange={(key) => {
                setActiveStatus(key);
                actionRef.current?.reload();
              }}
              items={statusTabs.map((tab) => ({
                key: tab.key,
                label: (
                  <span>
                    {tab.label}
                    {statusCounts[tab.key] !== undefined && (
                      <span style={{ marginLeft: 4, fontSize: 12, opacity: 0.6 }}>
                        {statusCounts[tab.key]}
                      </span>
                    )}
                  </span>
                ),
              }))}
              style={{ marginBottom: 0 }}
            />
          </div>
        }
        // activeStatus 变化会触发重新请求（Tab 是唯一状态筛选入口）
        params={{ activeStatus }}
        request={async (params) => {
          const query: Record<string, unknown> = Object.fromEntries(
            Object.entries(params).filter(
              ([key]) => !['current', 'pageSize', 'activeStatus'].includes(key),
            ),
          );
          // 状态 Tab 是唯一的状态筛选入口，ALL 表示不过滤；REVIEW=草稿中的审核中
          if (activeStatus === ALL_STATUS) {
            delete query.status;
          } else if (activeStatus === REVIEW_STATUS) {
            query.status = 'POST_STATUS_DRAFT';
            query.in_progress = true;
          } else {
            query.status = activeStatus;
          }
          // 分类过滤走连接表：字段名必须带 __in 后缀且值为数组，
          // 通用转换器对单值生成 Value，而 post_repo 的连接表过滤只认 Values
          if (query.categoryIds != null) {
            const v = query.categoryIds;
            delete query.categoryIds;
            query.category_ids__in = Array.isArray(v) ? v : [v];
          }
          // 表单驼峰字段统一转后端 snake_case 列名
          if (query.editorType !== undefined && query.editorType !== null) {
            query.editor_type = query.editorType;
            delete query.editorType;
          }
          if (query.isFeatured !== undefined && query.isFeatured !== null) {
            query.is_featured = query.isFeatured;
            delete query.isFeatured;
          }
          if (query.disallowComment !== undefined && query.disallowComment !== null) {
            query.disallow_comment = query.disallowComment;
            delete query.disallowComment;
          }

          const response = await fetchListPosts(
            new PaginationQuery({
              paging: {
                page: params.current || 1,
                pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
              },
              formValues: query,
              fieldMask: LIST_FIELD_MASK,
            }),
          );

          return {
            data: response.items || [],
            total: Number(response.total) || 0,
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
        toolBarRender={() => [
          <TableExportButton
            key="export"
            fetcher={fetchListPosts}
            columns={columns}
            filename="posts"
          />,
          <PostTransferButtons
            key="transfer"
            onChanged={() => actionRef.current?.reload()}
          />,
          <Button
            key="create"
            type="primary"
            icon={<PlusOutlined />}
            size="small"
            onClick={() => navigate(`/content/posts/create?lang=${i18n.language}`)}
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
        bordered
        cardBordered={false}
        scroll={{ x: 1300 }}
      />
    </div>
  );
};

export default PostList;
