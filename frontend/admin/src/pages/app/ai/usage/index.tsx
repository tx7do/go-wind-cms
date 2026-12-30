import { useRef } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import ListTable from '@/components/common/ListTable';
import TableExportButton from '@/components/common/TableExportButton';
import { Empty, Progress, Table, Tag } from 'antd';
import {
  ApiOutlined,
  DashboardOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import { PaginationQuery } from '@/core';
import { fetchListAiUsageLogs, useGetAiUsageSummary } from '@/api/hooks/ai-usage';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { TABLE } from '@/config/constants';

interface UsageRow {
  id?: string;
  modelName?: string;
  promptTokens?: number;
  completionTokens?: number;
  totalTokens?: number;
  durationMs?: number;
  createdAt?: string;
}

/**
 * AI 用量页：当月汇总（tokens/调用次数/配额进度）+ 用量流水列表。
 * 两者口径相同：平台用户见全量，租户用户由后端租户隔离自动限定本租户。
 */
export default function AiUsagePage() {
  const { t } = useTranslation('aiUsage');
  const actionRef = useRef<ActionType>(null);
  const summary = useGetAiUsageSummary();

  const tabularNumsCell = () => ({ style: { fontVariantNumeric: 'tabular-nums' } });

  const intCell =
    (key: 'promptTokens' | 'completionTokens' | 'totalTokens') =>
    (_: unknown, record: UsageRow) =>
      Number(record[key] ?? 0).toLocaleString();

  const columns: ProColumns<UsageRow>[] = [
    {
      title: t('model'),
      dataIndex: 'modelName',
      minWidth: 180,
      render: (_, record) =>
        record.modelName ? (
          <Tag
            style={{
              marginInlineEnd: 0,
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
            }}
          >
            {record.modelName}
          </Tag>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('promptTokens'),
      dataIndex: 'promptTokens',
      width: 120,
      align: 'right',
      onCell: tabularNumsCell,
      render: intCell('promptTokens'),
    },
    {
      title: t('completionTokens'),
      dataIndex: 'completionTokens',
      width: 120,
      align: 'right',
      onCell: tabularNumsCell,
      render: intCell('completionTokens'),
    },
    {
      title: t('totalTokens'),
      dataIndex: 'totalTokens',
      width: 110,
      align: 'right',
      onCell: tabularNumsCell,
      render: (_, record) => (
        <span style={{ fontWeight: 500 }}>
          {Number(record.totalTokens ?? 0).toLocaleString()}
        </span>
      ),
    },
    {
      title: t('duration'),
      dataIndex: 'durationMs',
      width: 100,
      align: 'right',
      onCell: tabularNumsCell,
      render: (_, record) =>
        record.durationMs === null || record.durationMs === undefined ? (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>
            {record.durationMs} ms
          </span>
        ),
    },
    {
      title: t('time'),
      dataIndex: 'createdAt',
      width: 170,
      onCell: tabularNumsCell,
      render: (_, record) =>
        record.createdAt ? (
          <span style={{ color: 'var(--ant-color-text-secondary)' }}>
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
  ];

  const summaryData = summary.data;
  const quotaPct =
    summaryData?.quotaConfigured && Number(summaryData.quotaLimit ?? 0) > 0
      ? Math.min(
          100,
          Math.round(
            (Number(summaryData.monthTokens ?? 0) * 100) /
              (Number(summaryData.quotaLimit) || 1),
          ),
        )
      : 0;

  const cards = [
    {
      label: t('summary.monthTokens'),
      value: Number(summaryData?.monthTokens ?? 0).toLocaleString(),
      icon: <ThunderboltOutlined style={{ fontSize: 18, color: '#3b82f6' }} />,
      bg: 'rgba(59, 130, 246, 0.12)',
    },
    {
      label: t('summary.monthCalls'),
      value: Number(summaryData?.monthCalls ?? 0).toLocaleString(),
      icon: <ApiOutlined style={{ fontSize: 18, color: '#06b6d4' }} />,
      bg: 'rgba(6, 182, 212, 0.12)',
    },
  ];

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        {/* 汇总卡 */}
        <div className="mb-3 grid grid-cols-1 gap-3 sm:grid-cols-3">
          {cards.map((c) => (
            <div
              key={c.label}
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
                  {c.label}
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
                  {c.value}
                </div>
              </div>
              <div
                style={{
                  width: 38,
                  height: 38,
                  borderRadius: 10,
                  background: c.bg,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  flexShrink: 0,
                }}
              >
                {c.icon}
              </div>
            </div>
          ))}

          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 12,
              padding: '14px 16px',
              borderRadius: 10,
              background: 'var(--ant-color-bg-container)',
              border: '1px solid var(--ant-color-border-secondary)',
            }}
          >
            <div style={{ flex: 1, minWidth: 0 }}>
              <div
                style={{
                  fontSize: 12,
                  color: 'var(--ant-color-text-tertiary)',
                  marginBottom: 4,
                }}
              >
                {t('summary.quota')}
              </div>
              {summaryData?.quotaConfigured ? (
                <>
                  <Progress
                    percent={quotaPct}
                    size="small"
                    status={quotaPct > 80 ? 'exception' : 'normal'}
                  />
                  <div
                    style={{
                      marginTop: 2,
                      fontSize: 12,
                      fontVariantNumeric: 'tabular-nums',
                      color: 'var(--ant-color-text-secondary)',
                    }}
                  >
                    {Number(summaryData.monthTokens ?? 0).toLocaleString()} /{' '}
                    {Number(summaryData.quotaLimit ?? 0).toLocaleString()}
                  </div>
                </>
              ) : (
                <div
                  style={{
                    fontSize: 22,
                    fontWeight: 600,
                    lineHeight: 1.2,
                    color: 'var(--ant-color-text-secondary)',
                  }}
                >
                  ∞
                </div>
              )}
            </div>
            <div
              style={{
                width: 38,
                height: 38,
                borderRadius: 10,
                background: 'rgba(168, 85, 247, 0.12)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                flexShrink: 0,
              }}
            >
              <DashboardOutlined style={{ fontSize: 18, color: '#a855f7' }} />
            </div>
          </div>
        </div>

        {/* 按 Provider × 模型 细分（当月） */}
        <div
          style={{
            marginBottom: 12,
            padding: '14px 16px',
            borderRadius: 10,
            background: 'var(--ant-color-bg-container)',
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 8 }}>
            {t('breakdownTitle')}
          </div>
          {(summaryData?.breakdown?.length ?? 0) > 0 ? (
            <Table
              rowKey={(row) => `${row.providerId ?? ''}-${row.modelName ?? ''}`}
              size="small"
              pagination={false}
              dataSource={summaryData?.breakdown ?? []}
              columns={[
                {
                  title: t('breakdownProvider'),
                  dataIndex: 'providerName',
                  render: (_: unknown, row) => row.providerName || `#${row.providerId}`,
                },
                {
                  title: t('breakdownModel'),
                  dataIndex: 'modelName',
                  render: (val: unknown) => (
                    <span className="font-mono text-xs">{String(val || '—')}</span>
                  ),
                },
                {
                  title: t('breakdownPrompt'),
                  dataIndex: 'promptTokens',
                  align: 'right' as const,
                  render: (val: unknown) => (
                    <span className="tabular-nums">{Number(val ?? 0).toLocaleString()}</span>
                  ),
                },
                {
                  title: t('breakdownCompletion'),
                  dataIndex: 'completionTokens',
                  align: 'right' as const,
                  render: (val: unknown) => (
                    <span className="tabular-nums">{Number(val ?? 0).toLocaleString()}</span>
                  ),
                },
                {
                  title: t('breakdownTotal'),
                  dataIndex: 'totalTokens',
                  align: 'right' as const,
                  render: (val: unknown) => (
                    <span className="font-medium tabular-nums">
                      {Number(val ?? 0).toLocaleString()}
                    </span>
                  ),
                },
                {
                  title: t('breakdownCalls'),
                  dataIndex: 'calls',
                  align: 'right' as const,
                  render: (val: unknown) => (
                    <span className="tabular-nums">{Number(val ?? 0).toLocaleString()}</span>
                  ),
                },
              ]}
            />
          ) : (
            <div style={{ padding: '12px 0' }}>
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={
                  <span style={{ color: 'var(--ant-color-text-tertiary)' }}>
                    {t('breakdownEmpty')}
                  </span>
                }
              />
            </div>
          )}
        </div>

        {/* 流水列表 */}
        <ListTable<UsageRow>
          headerTitle={t('usageLogsTitle')}
          actionRef={actionRef}
          rowKey="id"
          search={false}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
            showQuickJumper: true,
          }}
          toolBarRender={() => [
            <TableExportButton
              key="export"
              fetcher={fetchListAiUsageLogs}
              columns={columns}
              filename="ai-usage-logs"
              serverExport={{
                url: 'admin/v1/ai/usage-logs:export',
                buildQuery: () => new PaginationQuery({}),
              }}
            />,
          ]}
          scroll={{ x: 800 }}
          size="small"
          cardBordered={false}
          request={async (params) => {
            const { current, pageSize } = params;
            const query = new PaginationQuery({
              paging: { page: current || 1, pageSize: pageSize || TABLE.DEFAULT_PAGE_SIZE },
            });
            const res = await fetchListAiUsageLogs(query);
            return { data: res.items || [], total: Number(res.total ?? 0), success: true };
          }}
          columns={columns}
        />
      </div>
    </ContentContainer>
  );
}
