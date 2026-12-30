import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { App, Button, Input, Modal, Tag, Tooltip, Typography } from 'antd';
import type { commentservicev1_Comment } from '@/api/generated/admin/service/v1';
import AiGenerateButton from '@/components/common/AiGenerateButton';
import {
  DeleteOutlined,
  EditOutlined,
  MessageOutlined,
  MinusSquareOutlined,
  PlusSquareOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { useUserStore } from '@/stores/user';
import {
  fetchListComments,
  useCreateComment,
  useDeleteComment,
} from '@/api/hooks/comment';
import {
  authorTypeOptions,
  contentTypeOptions,
  getAuthorTypeColor,
  getAuthorTypeLabel,
  getContentTypeColor,
  getContentTypeLabel,
  getStatusColor,
  getStatusLabel,
  statusOptions,
} from './constants';
import CommentDrawer from './CommentDrawer';

const { Text } = Typography;

/**
 * 清理空的 children: []，避免 AntD 树形表格对无子回复的评论渲染多余的展开 `+` 图标
 */
function normalizeCommentTree(
  items: commentservicev1_Comment[],
): commentservicev1_Comment[] {
  return items.map((item) => {
    const children = item.children;
    const hasChildren = Array.isArray(children) && children.length > 0;
    return {
      ...item,
      children: hasChildren ? normalizeCommentTree(children) : undefined,
    };
  });
}

function collectParentIds(items: commentservicev1_Comment[]): React.Key[] {
  return items.flatMap((item) =>
    item.children?.length && item.id !== undefined
      ? [item.id, ...collectParentIds(item.children)]
      : [],
  );
}

/**
 * 评论管理列表页
 * 后端返回树形结构（回复挂在父评论 children 下），ProTable 原生渲染树形表格
 */
const CommentList = () => {
  const { t } = useTranslation('comment');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();
  const userInfo = useUserStore((s) => s.userInfo);

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingRow, setEditingRow] = useState<commentservicev1_Comment | null>(null);

  // 回复弹窗状态
  const [replyOpen, setReplyOpen] = useState(false);
  const [replySubmitting, setReplySubmitting] = useState(false);
  const [replyContent, setReplyContent] = useState('');
  const [replyRow, setReplyRow] = useState<commentservicev1_Comment | null>(null);

  // 树形展开受控：数据异步加载后全部展开，并支持一键全部展开/收起
  const [expandedKeys, setExpandedKeys] = useState<readonly React.Key[]>([]);
  const [allParentKeys, setAllParentKeys] = useState<React.Key[]>([]);

  const isAllExpanded =
    allParentKeys.length > 0 && expandedKeys.length >= allParentKeys.length;

  const toggleExpandAll = () => {
    setExpandedKeys(isAllExpanded ? [] : allParentKeys);
  };

  const deleteMutation = useDeleteComment({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listComments'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  const createMutation = useCreateComment({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listComments'] });
      actionRef.current?.reload();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  /* 回复：以管理员身份对选中评论发表回复 */
  const handleReply = (row: commentservicev1_Comment) => {
    setReplyRow(row);
    setReplyContent('');
    setReplyOpen(true);
  };

  const submitReply = async () => {
    const row = replyRow;
    if (!row || !replyContent.trim()) return;

    setReplySubmitting(true);
    try {
      await createMutation.mutateAsync({
        data: {
          parentId: row.id,
          replyToId: row.id,
          contentType: row.contentType,
          objectId: row.objectId,
          content: replyContent,
          authorType: 'AUTHOR_TYPE_ADMIN',
          authorId: userInfo?.id ?? 0,
          authorName: userInfo?.username,
          status: 'STATUS_APPROVED',
        } as Parameters<typeof createMutation.mutateAsync>[0]['data'],
      });
      setReplyOpen(false);
      setReplyContent('');
    } finally {
      setReplySubmitting(false);
    }
  };

  const openEdit = (record: commentservicev1_Comment) => {
    setEditingRow(record);
    setDrawerOpen(true);
  };

  const columns: ProColumns<commentservicev1_Comment>[] = [
    {
      title: t('authorName'),
      dataIndex: 'authorName',
      width: 170,
      fieldProps: {
        allowClear: true,
        placeholder: t('authorNamePlaceholder', { defaultValue: '请输入作者名称' }),
      },
      render: (_, record) => (
        <span style={{ fontWeight: 500, color: 'var(--ant-color-text)' }}>
          {record.authorName || '—'}
        </span>
      ),
    },
    {
      title: t('content'),
      dataIndex: 'content',
      search: false,
      ellipsis: true,
      render: (_, record) => {
        const text = String(record.content ?? '');
        if (!text) return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        return (
          <Tooltip title={text} placement="topLeft">
            <a
              onClick={() => openEdit(record)}
              style={{
                color: 'var(--ant-color-text)',
                display: 'inline-block',
                maxWidth: '100%',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
                verticalAlign: 'middle',
              }}
            >
              {text}
            </a>
          </Tooltip>
        );
      },
    },
    {
      title: t('status'),
      dataIndex: 'status',
      valueType: 'select',
      width: 100,
      fieldProps: {
        options: statusOptions(t),
        allowClear: true,
        showSearch: true,
        placeholder: t('statusPlaceholder'),
      },
      render: (_, record) => (
        <Tag color={getStatusColor(record.status ?? '')} style={{ marginInlineEnd: 0 }}>
          {getStatusLabel(t, record.status ?? '')}
        </Tag>
      ),
    },
    {
      title: t('contentType'),
      dataIndex: 'contentType',
      valueType: 'select',
      width: 96,
      fieldProps: {
        options: contentTypeOptions(t),
        allowClear: true,
        showSearch: true,
      },
      render: (_, record) => (
        <Tag
          color={getContentTypeColor(record.contentType ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getContentTypeLabel(t, record.contentType ?? '')}
        </Tag>
      ),
    },
    {
      title: t('authorType'),
      dataIndex: 'authorType',
      valueType: 'select',
      width: 96,
      fieldProps: {
        options: authorTypeOptions(t),
        allowClear: true,
        showSearch: true,
      },
      render: (_, record) => (
        <Tag
          color={getAuthorTypeColor(record.authorType ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getAuthorTypeLabel(t, record.authorType ?? '')}
        </Tag>
      ),
    },
    {
      title: t('ipAddress'),
      dataIndex: 'ipAddress',
      search: false,
      width: 132,
      render: (_, record) =>
        record.ipAddress ? (
          <Text
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
              fontVariantNumeric: 'tabular-nums',
            }}
          >
            {record.ipAddress}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('location'),
      dataIndex: 'location',
      search: false,
      width: 100,
      render: (_, record) =>
        record.location ? (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>
            {record.location}
          </span>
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
      // 搜索专用：时间范围 → created_at__gte/lte
      title: t('createdAtRange'),
      dataIndex: 'created_at_range',
      valueType: 'dateTimeRange',
      hideInTable: true,
      colSize: 2,
      fieldProps: {
        showTime: true,
        presets: [
          { label: t('dateRange.today'), value: [dayjs().startOf('day'), dayjs().endOf('day')] },
          {
            label: t('dateRange.yesterday'),
            value: [dayjs().subtract(1, 'day').startOf('day'), dayjs().subtract(1, 'day').endOf('day')],
          },
          { label: t('dateRange.thisWeek'), value: [dayjs().startOf('week'), dayjs().endOf('week')] },
          {
            label: t('dateRange.lastWeek'),
            value: [dayjs().subtract(1, 'week').startOf('week'), dayjs().subtract(1, 'week').endOf('week')],
          },
          { label: t('dateRange.thisMonth'), value: [dayjs().startOf('month'), dayjs().endOf('month')] },
          {
            label: t('dateRange.lastMonth'),
            value: [dayjs().subtract(1, 'month').startOf('month'), dayjs().subtract(1, 'month').endOf('month')],
          },
        ],
      },
      search: {
        transform: (value: Parameters<typeof dayjs>[0][]) => ({
          created_at__gte: value?.[0]
            ? dayjs(value[0]).format('YYYY-MM-DD HH:mm:ss')
            : undefined,
          created_at__lte: value?.[1]
            ? dayjs(value[1]).format('YYYY-MM-DD HH:mm:ss')
            : undefined,
        }),
      },
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 248,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'reply',
              label: t('reply'),
              icon: <MessageOutlined />,
              onClick: () => handleReply(record),
            },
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
    <ContentContainer>
      <ListTable<commentservicev1_Comment>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('commentList')}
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

          const response = await fetchListComments(query);
          const normalized = normalizeCommentTree(response.items || []);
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
          showQuickJumper: true,
        }}
        toolBarRender={() => [
          allParentKeys.length > 0 && (
            <Button
              key="toggle-expand"
              icon={isAllExpanded ? <MinusSquareOutlined /> : <PlusSquareOutlined />}
              onClick={toggleExpandAll}
            >
              {isAllExpanded ? t('collapseAll') : t('expandAll')}
            </Button>
          ),
          <TableExportButton
            key="export"
            fetcher={fetchListComments}
            columns={columns}
            filename="comments"
          />,
        ].filter(Boolean)}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: true,
        }}
        size="small"
        cardBordered={false}
        scroll={{ x: 1180 }}
        expandable={{
          expandedRowKeys: expandedKeys,
          onExpandedRowsChange: (keys: readonly React.Key[]) => setExpandedKeys(keys),
        }}
      />

      <CommentDrawer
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

      {/* 回复弹窗：以管理员身份回复选中评论 */}
      <Modal
        open={replyOpen}
        title={replyRow ? t('replyTo', { authorName: replyRow.authorName ?? '' }) : t('reply')}
        confirmLoading={replySubmitting}
        okText={t('reply')}
        cancelText={t('common:button.cancel')}
        okButtonProps={{ disabled: !replyContent.trim() }}
        onOk={submitReply}
        onCancel={() => setReplyOpen(false)}
        width={560}
        destroyOnHidden
      >
        {replyRow?.content && (
          <div
            style={{
              padding: '10px 14px',
              marginBottom: 16,
              borderRadius: '0 8px 8px 0',
              borderLeft: '3px solid var(--ant-color-primary)',
              background: 'var(--ant-color-fill-quaternary)',
            }}
          >
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 8,
                fontSize: 12,
                color: 'var(--ant-color-text-tertiary)',
                marginBottom: 4,
              }}
            >
              <span>{replyRow.authorName || '—'}</span>
              {replyRow.createdAt && (
                <span style={{ fontVariantNumeric: 'tabular-nums' }}>
                  {dayjs(replyRow.createdAt).format('YYYY-MM-DD HH:mm')}
                </span>
              )}
            </div>
            <div
              style={{
                fontSize: 13,
                lineHeight: 1.6,
                color: 'var(--ant-color-text-secondary)',
                whiteSpace: 'pre-wrap',
                wordBreak: 'break-word',
              }}
            >
              {replyRow.content}
            </div>
          </div>
        )}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
            <span style={{ fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('replyContent')}
            </span>
            <AiGenerateButton
              scene="REPLY"
              context={replyRow?.content ? t('replyContextPrefix', { content: replyRow.content }) : undefined}
              onGenerate={(content) => setReplyContent(content)}
            />
          </div>
          <Input.TextArea
            rows={4}
            autoFocus
            showCount
            maxLength={1000}
            placeholder={replyRow ? t('replyPlaceholder', { authorName: replyRow.authorName ?? '' }) : undefined}
            value={replyContent}
            onChange={(e) => setReplyContent(e.target.value)}
          />
        </div>
      </Modal>
    </ContentContainer>
  );
};

export default CommentList;
