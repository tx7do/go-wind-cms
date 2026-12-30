import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { socialservicev1_SocialDistribution } from '@/api/generated/admin/service/v1';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { App, Button, Calendar, Col, Row, Segmented, Tag, Tooltip } from 'antd';
import {
  CheckCircleOutlined,
  DeleteOutlined,
  EditOutlined,
  ExportOutlined,
  FireOutlined,
  HeartOutlined,
  LineChartOutlined,
  MessageOutlined,
  PlusOutlined,
  RetweetOutlined,
  SendOutlined,
  SyncOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import {
  fetchListSocialDistributions,
  useDeleteSocialDistribution,
  useMoveSocialDistribution,
  usePublishSocialDistribution,
  useRefreshSocialDistributionStats,
  useSocialDistributionSummary,
} from '@/api/hooks/social';
import {
  getPlatformColor,
  getPlatformLabel,
  getStatusColor,
  getStatusLabel,
  platformOptions,
  statusOptions,
} from './constants';
import TableExportButton from '@/components/common/TableExportButton';
import SocialDistributionDrawer from './SocialDistributionDrawer';
import StatsTrendModal from './StatsTrendModal';
import '@/pages/app/content/calendar/calendar.css';

/**
 * 内容分发列表页：CMS 文章 → 社交平台的发布记录（状态/统计/失败原因）
 */
const SocialDistributionList = () => {
  const { t } = useTranslation('social');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editingRow, setEditingRow] = useState<socialservicev1_SocialDistribution | null>(null);
  const [calendarPrefillDate, setCalendarPrefillDate] = useState<string | undefined>();

  // KPI 汇总：随列表刷新联动
  const summary = useSocialDistributionSummary();
  const [trendRow, setTrendRow] = useState<socialservicev1_SocialDistribution | null>(null);

  // ── 视图切换 ──
  const [viewMode, setViewMode] = useState<'list' | 'calendar' | 'kanban'>('list');
  const [monthItems, setMonthItems] = useState<socialservicev1_SocialDistribution[]>([]);
  const [calendarMonth, setCalendarMonth] = useState<dayjs.Dayjs>(dayjs());

  const fetchMonthItems = useCallback(async (month: dayjs.Dayjs) => {
    const query = new PaginationQuery({
      paging: { page: 1, pageSize: 100 },
      formValues: {
        publish_time__gte: month.startOf('month').format('YYYY-MM-DD HH:mm:ss'),
        publish_time__lte: month.endOf('month').format('YYYY-MM-DD HH:mm:ss'),
      },
      orderBy: ['publish_time'],
    });
    const resp = await fetchListSocialDistributions(query);
    setMonthItems(resp.items || []);
  }, []);

  const handleViewChange = (mode: 'list' | 'calendar' | 'kanban') => {
    setViewMode(mode);
    if (mode === 'calendar') {
      void fetchMonthItems(calendarMonth);
    }
  };

  // ── 看板视图 ──
  const [kanbanItems, setKanbanItems] = useState<socialservicev1_SocialDistribution[]>([]);
  const fetchKanbanItems = useCallback(async () => {
    const query = new PaginationQuery({
      paging: { page: 1, pageSize: 100 },
      orderBy: ['-created_at'],
    });
    const resp = await fetchListSocialDistributions(query);
    setKanbanItems(resp.items || []);
  }, []);

  useEffect(() => {
    if (viewMode !== 'kanban') return;
    const timer = setTimeout(() => {
      void fetchKanbanItems();
    }, 0);
    return () => clearTimeout(timer);
  }, [viewMode, fetchKanbanItems]);

  const KANBAN_COLUMNS: { status: string; labelKey: string }[] = [
    { status: 'STATUS_DRAFT', labelKey: 'statusMap.STATUS_DRAFT' },
    { status: 'STATUS_SCHEDULED', labelKey: 'statusMap.STATUS_SCHEDULED' },
    { status: 'STATUS_FAILED', labelKey: 'statusMap.STATUS_FAILED' },
    { status: 'STATUS_PUBLISHED', labelKey: 'statusMap.STATUS_PUBLISHED' },
  ];

  const itemsByStatus = useMemo(() => {
    const map: Record<string, socialservicev1_SocialDistribution[]> = {};
    for (const item of kanbanItems) {
      // 发布中归入「已排期」列展示，避免记录从看板静默消失
      const rawStatus = item.status ?? '';
      const status =
        rawStatus === 'STATUS_PUBLISHING' ? 'STATUS_SCHEDULED' : rawStatus;
      (map[status] ??= []).push(item);
    }
    return map;
  }, [kanbanItems]);

  const handleDropToStatus = (record: socialservicev1_SocialDistribution, targetStatus: string) => {
    if (record.status === targetStatus) return;
    if (targetStatus === 'STATUS_PUBLISHED') {
      message.warning(t('moveToPublishedForbidden'));
      return;
    }
    moveMutation.mutate({
      id: String(record.id),
      targetStatus,
    } as Parameters<typeof moveMutation.mutate>[0]);
  };

  const itemsByDay = useMemo(() => {
    const map: Record<string, socialservicev1_SocialDistribution[]> = {};
    for (const item of monthItems) {
      if (!item.publishTime) continue;
      const key = dayjs(item.publishTime).format('YYYY-MM-DD');
      (map[key] ??= []).push(item);
    }
    return map;
  }, [monthItems]);

  const renderDateCell = (current: dayjs.Dayjs, info: { type: string }) => {
    if (info.type !== 'date') return null;
    const dayItems = itemsByDay[current.format('YYYY-MM-DD')] || [];
    if (!dayItems.length) return null;
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
        {dayItems.slice(0, 3).map((item) => (
          <div
            key={item.id}
            style={{
              fontSize: 12,
              lineHeight: '18px',
              overflow: 'hidden',
              textOverflow: 'ellipsis',
              whiteSpace: 'nowrap',
            }}
          >
            <Tag color={getStatusColor(item.status ?? '')} style={{ marginRight: 4 }}>
              {dayjs(item.publishTime).format('HH:mm')}
            </Tag>
            {getPlatformLabel(t, item.platform ?? '')}
          </div>
        ))}
        {dayItems.length > 3 && (
          <span style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)' }}>
            +{dayItems.length - 3}
          </span>
        )}
      </div>
    );
  };

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['listSocialDistributions'] });
    queryClient.invalidateQueries({ queryKey: ['socialDistributionSummary'] });
    actionRef.current?.reload();
  };

  const deleteMutation = useDeleteSocialDistribution({
    onSuccess: () => {
      message.success(t('deleteSuccessDist'));
      invalidate();
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailedDist'));
    },
  });

  const publishMutation = usePublishSocialDistribution({
    onSuccess: () => {
      message.success(t('publishQueued'));
      invalidate();
    },
    onError: (error: Error) => {
      message.error(error.message || t('publishFailed'));
    },
  });

  const moveMutation = useMoveSocialDistribution({
    onSuccess: () => {
      message.success(t('moveSuccess'));
      invalidate();
      void fetchKanbanItems();
    },
    onError: (error: Error) => {
      message.error(error.message || t('moveFailed'));
    },
  });

  const refreshStatsMutation = useRefreshSocialDistributionStats({
    onSuccess: (row) => {
      message.success(
        t('statsRefreshed', {
          likes: row.likes ?? 0,
          replies: row.replies ?? 0,
          reposts: row.reposts ?? 0,
        }),
      );
      invalidate();
    },
    onError: (error: Error) => {
      message.error(error.message || t('statsRefreshFailed'));
    },
  });

  const columns: ProColumns<socialservicev1_SocialDistribution>[] = [
    {
      title: t('platform'),
      dataIndex: 'platform',
      valueType: 'select',
      width: 112,
      fieldProps: {
        options: platformOptions(t),
        allowClear: true,
        showSearch: true,
        optionFilterProp: 'label',
        placeholder: t('platformPlaceholder'),
      },
      render: (_, record) => (
        <Tag
          color={getPlatformColor(record.platform ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getPlatformLabel(t, record.platform ?? '')}
        </Tag>
      ),
    },
    {
      title: t('socialAccount'),
      dataIndex: 'accountName',
      search: false,
      width: 156,
      ellipsis: true,
      render: (_, record) => (
        <span style={{ color: 'var(--ant-color-text)' }}>
          {record.accountName || `#${record.accountId}`}
        </span>
      ),
    },
    {
      title: t('sourcePost'),
      dataIndex: 'postTitle',
      search: false,
      width: 170,
      ellipsis: true,
      render: (_, record) =>
        record.postTitle ? (
          <Tooltip title={record.postTitle}>
            <span style={{ color: 'var(--ant-color-text-secondary)' }}>
              {record.postTitle}
            </span>
          </Tooltip>
        ) : record.postId ? (
          <span style={{ color: 'var(--ant-color-text-tertiary)' }}>#{record.postId}</span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('overrideText'),
      dataIndex: 'overrideText',
      search: false,
      ellipsis: true,
      width: 240,
      render: (_, record) =>
        record.overrideText ? (
          <Tooltip title={record.overrideText}>
            <span style={{ color: 'var(--ant-color-text-secondary)' }}>
              {record.overrideText}
            </span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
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
        placeholder: t('allStatuses'),
      },
      render: (_, record) => (
        <Tooltip title={record.status === 'STATUS_FAILED' ? record.errorMessage : undefined}>
          <Tag
            color={getStatusColor(record.status ?? '')}
            style={{ marginInlineEnd: 0 }}
          >
            {getStatusLabel(t, record.status ?? '')}
          </Tag>
        </Tooltip>
      ),
    },
    {
      title: t('publishTime'),
      dataIndex: 'publishTime',
      search: false,
      width: 120,
      render: (_, record) =>
        record.publishTime ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(record.publishTime).format('MM-DD HH:mm')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('publishedAt'),
      dataIndex: 'publishedAt',
      search: false,
      width: 120,
      render: (_, record) =>
        record.publishedAt ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(record.publishedAt).format('MM-DD HH:mm')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('stats'),
      key: 'stats',
      search: false,
      width: 150,
      render: (_, record) =>
        record.status === 'STATUS_PUBLISHED' ? (
          <span
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 10,
              fontSize: 12,
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 3 }}>
              <HeartOutlined style={{ color: '#f43f5e' }} />
              {record.likes ?? 0}
            </span>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 3 }}>
              <MessageOutlined style={{ color: '#3b82f6' }} />
              {record.replies ?? 0}
            </span>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 3 }}>
              <RetweetOutlined style={{ color: '#22c55e' }} />
              {record.reposts ?? 0}
            </span>
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('externalLink'),
      dataIndex: 'externalUri',
      search: false,
      width: 86,
      render: (_, record) =>
        record.externalUri ? (
          <a
            href={record.externalUri}
            target="_blank"
            rel="noreferrer"
            style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}
          >
            {t('view')}
            <ExportOutlined style={{ fontSize: 11 }} />
          </a>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 256,
      fixed: 'right',
      render: (_, record) => {
        const publishable = ['STATUS_DRAFT', 'STATUS_SCHEDULED', 'STATUS_FAILED'].includes(
          record.status ?? '',
        );
        return (
          <TableActions
            record={record}
            actions={[
              {
                key: 'publish',
                label: t('publishNow'),
                icon: <SendOutlined />,
                success: true,
                hidden: !publishable,
                confirm: {
                  title: t('publishNowConfirmTitle'),
                  description: t('publishNowConfirmDesc', {
                    platform: getPlatformLabel(t, record.platform ?? ''),
                  }),
                },
                onClick: () => record.id && publishMutation.mutate({ id: record.id }),
              },
              {
                key: 'edit',
                label: t('common:button.edit'),
                icon: <EditOutlined />,
                hidden: !publishable,
                onClick: () => {
                  setEditingRow(record);
                  setDrawerOpen(true);
                },
              },
              {
                key: 'stats',
                label: t('refreshStats'),
                icon: <SyncOutlined />,
                hidden: !(record.status === 'STATUS_PUBLISHED' && record.externalId),
                onClick: () => record.id && refreshStatsMutation.mutate({ id: record.id }),
              },
              {
                key: 'trend',
                label: t('trend'),
                icon: <LineChartOutlined />,
                hidden: !(record.status === 'STATUS_PUBLISHED' && record.externalId),
                onClick: () => setTrendRow(record),
              },
              {
                key: 'delete',
                label: t('common:button.delete'),
                icon: <DeleteOutlined />,
                danger: true,
                confirm: {
                  title: t('deleteConfirmTitle'),
                  description: t('deleteDistributionConfirmDesc'),
                },
                onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
              },
            ]}
          />
        );
      },
    },
  ];

  const kpiCards = [
    {
      label: t('kpiPublished'),
      value: Number(summary.data?.totalPublished) || 0,
      icon: <CheckCircleOutlined style={{ fontSize: 18, color: '#22c55e' }} />,
      bg: 'rgba(34, 197, 94, 0.12)',
    },
    {
      label: t('kpiLikes'),
      value: Number(summary.data?.totalLikes) || 0,
      icon: <HeartOutlined style={{ fontSize: 18, color: '#f43f5e' }} />,
      bg: 'rgba(244, 63, 94, 0.12)',
    },
    {
      label: t('kpiReplies'),
      value: Number(summary.data?.totalReplies) || 0,
      icon: <MessageOutlined style={{ fontSize: 18, color: '#3b82f6' }} />,
      bg: 'rgba(59, 130, 246, 0.12)',
    },
    {
      label: t('kpiLast7Days'),
      value: Number(summary.data?.publishedLast7Days) || 0,
      icon: <FireOutlined style={{ fontSize: 18, color: '#a855f7' }} />,
      bg: 'rgba(168, 85, 247, 0.12)',
    },
  ];

  return (
    <ContentContainer>
      <Row gutter={12} style={{ marginBottom: 12 }}>
        {kpiCards.map((card) => (
          <Col span={6} key={card.label}>
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                padding: '14px 16px',
                borderRadius: 10,
                background: 'var(--ant-color-bg-container)',
                border: '1px solid var(--ant-color-border-secondary)',
              }}
            >
              <div>
                <div
                  style={{
                    fontSize: 12,
                    color: 'var(--ant-color-text-tertiary)',
                    marginBottom: 4,
                  }}
                >
                  {card.label}
                </div>
                <div
                  style={{
                    fontSize: 22,
                    fontWeight: 600,
                    lineHeight: 1.2,
                    fontVariantNumeric: 'tabular-nums',
                    color: 'var(--ant-color-text)',
                  }}
                >
                  {card.value}
                </div>
              </div>
              <div
                style={{
                  width: 38,
                  height: 38,
                  borderRadius: 10,
                  background: card.bg,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  flexShrink: 0,
                }}
              >
                {card.icon}
              </div>
            </div>
          </Col>
        ))}
      </Row>

      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: 10,
        }}
      >
        <Segmented
          value={viewMode}
          onChange={(v) => handleViewChange(v as 'list' | 'calendar' | 'kanban')}
          options={[
            { label: t('viewList'), value: 'list' },
            { label: t('viewCalendar'), value: 'calendar' },
            { label: t('viewKanban'), value: 'kanban' },
          ]}
        />
        {viewMode === 'calendar' && (
          <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
            {t('calendarHint')}
          </span>
        )}
      </div>

      {viewMode === 'kanban' ? (
        <Row
          gutter={12}
          align="stretch"
          style={{ flex: 1, minHeight: 0, overflow: 'auto' }}
        >
          {KANBAN_COLUMNS.map((col) => {
            const colItems = itemsByStatus[col.status] || [];
            return (
              <Col
                span={6}
                key={col.status}
                style={{ display: 'flex', flexDirection: 'column' }}
                onDragOver={(e) => e.preventDefault()}
                onDrop={() => {
                  const raw = sessionStorage.getItem('kanbanDragging');
                  if (!raw) return;
                  try {
                    const record = JSON.parse(raw);
                    if (record.id) handleDropToStatus(record, col.status);
                  } finally {
                    sessionStorage.removeItem('kanbanDragging');
                  }
                }}
              >
                <div
                  style={{
                    flex: 1,
                    minHeight: 320,
                    padding: 12,
                    borderRadius: 10,
                    background: 'var(--ant-color-bg-container)',
                    border: '1px solid var(--ant-color-border-secondary)',
                  }}
                >
                  <div
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      marginBottom: 12,
                    }}
                  >
                    <Tag color={getStatusColor(col.status)} style={{ marginInlineEnd: 0 }}>
                      {t(col.labelKey)}
                    </Tag>
                    <span
                      style={{
                        fontSize: 12,
                        color: 'var(--ant-color-text-tertiary)',
                        fontVariantNumeric: 'tabular-nums',
                      }}
                    >
                      {colItems.length}
                    </span>
                  </div>
                  {colItems.length === 0 && (
                    <div
                      style={{
                        color: 'var(--ant-color-text-quaternary)',
                        fontSize: 12,
                        textAlign: 'center',
                        padding: '24px 0',
                      }}
                    >
                      {t('kanbanEmpty')}
                    </div>
                  )}
                  {colItems.map((item) => {
                    const draggable = item.status !== 'STATUS_PUBLISHED';
                    return (
                      <div
                        key={item.id}
                        style={{
                          padding: 10,
                          marginBottom: 8,
                          borderRadius: 8,
                          border: '1px solid var(--ant-color-border-secondary)',
                          cursor: draggable ? 'grab' : 'default',
                        }}
                        draggable={draggable}
                        onDragStart={(e) => {
                          e.dataTransfer.setData('text/plain', String(item.id));
                          sessionStorage.setItem('kanbanDragging', JSON.stringify(item));
                        }}
                      >
                        <div
                          style={{
                            display: 'flex',
                            justifyContent: 'space-between',
                            alignItems: 'center',
                            gap: 4,
                          }}
                        >
                          <div style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                            <Tag
                              color={getPlatformColor(item.platform ?? '')}
                              style={{ marginInlineEnd: 0 }}
                            >
                              {getPlatformLabel(t, item.platform ?? '')}
                            </Tag>
                            {item.status === 'STATUS_PUBLISHING' && (
                              <Tag color="processing" style={{ marginInlineEnd: 0 }}>
                                {getStatusLabel(t, item.status)}
                              </Tag>
                            )}
                          </div>
                          {item.publishTime && (
                            <span
                              style={{
                                fontSize: 11,
                                color: 'var(--ant-color-text-tertiary)',
                                fontVariantNumeric: 'tabular-nums',
                              }}
                            >
                              {dayjs(item.publishTime).format('MM-DD HH:mm')}
                            </span>
                          )}
                        </div>
                        <div
                          style={{
                            fontSize: 12,
                            marginTop: 6,
                            color: 'var(--ant-color-text-secondary)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap',
                          }}
                        >
                          {item.overrideText || '—'}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </Col>
            );
          })}
        </Row>
      ) : viewMode === 'calendar' ? (
        <div
          className="content-calendar-body"
          style={{
            flex: 1,
            minHeight: 0,
            overflow: 'auto',
            borderRadius: 10,
            background: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <Calendar
            cellRender={renderDateCell}
            onPanelChange={(date) => {
              setCalendarMonth(date);
              void fetchMonthItems(date);
            }}
            onSelect={(date, info) => {
              if (info?.source === 'date') {
                setEditingRow(null);
                setCalendarPrefillDate(
                  date.hour(10).minute(0).second(0)
                    .toISOString(),
                );
                setDrawerOpen(true);
              }
            }}
          />
        </div>
      ) : (
        <ListTable<socialservicev1_SocialDistribution>
          actionRef={actionRef}
          columns={columns}
          headerTitle={t('distributionList')}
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

            const response = await fetchListSocialDistributions(query);

            return {
              data: response.items || [],
              total: Number(response.total) || 0,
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
            <TableExportButton
              key="export"
              fetcher={fetchListSocialDistributions}
              columns={columns}
              filename="social-distributions"
            />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditingRow(null);
                setDrawerOpen(true);
              }}
            >
              {t('createDistribution')}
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
          scroll={{ x: 1460 }}
        />
      )}

      <StatsTrendModal
        open={!!trendRow}
        distributionId={trendRow?.id}
        onClose={() => setTrendRow(null)}
      />

      <SocialDistributionDrawer
        open={drawerOpen}
        data={editingRow}
        prefill={editingRow ? undefined : { publishTime: calendarPrefillDate }}
        onClose={() => {
          setDrawerOpen(false);
          setEditingRow(null);
          setCalendarPrefillDate(undefined);
        }}
        onSuccess={() => {
          invalidate();
        }}
      />
    </ContentContainer>
  );
};

export default SocialDistributionList;
