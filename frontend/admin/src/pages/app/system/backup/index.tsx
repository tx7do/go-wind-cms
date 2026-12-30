import { useMemo, useState } from 'react';
import { Alert, App, Button, Col, Input, Row, Tag, Typography } from 'antd';
import {
  ClockCircleOutlined,
  DatabaseOutlined,
  DownloadOutlined,
  FileZipOutlined,
  HistoryOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import ListTable from '@/components/common/ListTable';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { formatBytes } from '@/utils';
import { fetchDownloadBackup, useListBackups, type BackupArchive } from '@/api/hooks/backup';

const { Text } = Typography;

/**
 * 备份档案管理页（只读）：backup asynq 任务写入 OSS 的历史档案列表与下载。
 * 恢复无页面入口（有意防误触，走一次性程序 + 演练文档）；保留期清理为任务侧行为。
 */
export default function BackupManagement() {
  const { t } = useTranslation('backup');
  const { message } = App.useApp();
  const listQuery = useListBackups();
  const [downloading, setDownloading] = useState<string | undefined>();
  const [keyword, setKeyword] = useState('');

  const rawItems = useMemo(() => listQuery.data?.items ?? [], [listQuery.data]);

  const stats = useMemo(() => {
    let totalBytes = 0;
    let latestKey = '';
    let latestTs = 0;
    let latestTimeStr = '';

    for (const item of rawItems) {
      totalBytes += Number(item.sizeBytes || 0);
      if (item.lastModified) {
        const ts = dayjs(item.lastModified).valueOf();
        if (Number.isFinite(ts) && ts > latestTs) {
          latestTs = ts;
          latestKey = item.objectKey;
          latestTimeStr = item.lastModified;
        }
      }
    }

    return {
      count: rawItems.length,
      totalBytes,
      latestKey,
      latestTime: latestTimeStr ? dayjs(latestTimeStr).format('YYYY/MM/DD HH:mm') : '—',
    };
  }, [rawItems]);

  const filteredItems = useMemo(() => {
    const kw = keyword.trim().toLowerCase();
    if (!kw) return rawItems;
    return rawItems.filter((item) =>
      `${item.displayName ?? ''} ${item.objectKey ?? ''}`.toLowerCase().includes(kw),
    );
  }, [rawItems, keyword]);

  const handleDownload = async (record: BackupArchive) => {
    setDownloading(record.objectKey);
    try {
      await fetchDownloadBackup(record);
    } catch (error) {
      console.error('Download backup failed:', error);
      message.error((error as Error)?.message || t('downloadFailed'));
    } finally {
      setDownloading(undefined);
    }
  };

  const kpiCards = [
    {
      label: '档案总数',
      value: stats.count.toLocaleString(),
      icon: <DatabaseOutlined style={{ fontSize: 18, color: '#3b82f6' }} />,
      bg: 'rgba(59, 130, 246, 0.12)',
    },
    {
      label: '总占用空间',
      value: stats.totalBytes > 0 ? formatBytes(stats.totalBytes) : '0 B',
      icon: <FileZipOutlined style={{ fontSize: 18, color: '#f59e0b' }} />,
      bg: 'rgba(245, 158, 11, 0.12)',
    },
    {
      label: '最近备份时间',
      value: stats.latestTime,
      icon: <ClockCircleOutlined style={{ fontSize: 18, color: '#22c55e' }} />,
      bg: 'rgba(34, 197, 94, 0.12)',
      small: true,
    },
    {
      label: '自动清理保留策略',
      value: '30 天',
      icon: <HistoryOutlined style={{ fontSize: 18, color: '#a855f7' }} />,
      bg: 'rgba(168, 85, 247, 0.12)',
    },
  ];

  const columns = [
    {
      title: t('displayName'),
      dataIndex: 'displayName',
      ellipsis: true,
      render: (_: unknown, record: BackupArchive) => {
        const isLatest = stats.latestKey !== '' && record.objectKey === stats.latestKey;
        return (
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, maxWidth: '100%' }}>
            <FileZipOutlined style={{ color: '#f59e0b', flexShrink: 0 }} />
            <Text
              copyable={{ text: record.displayName || record.objectKey }}
              ellipsis={{ tooltip: record.objectKey }}
              style={{
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                fontSize: 12,
                fontWeight: 500,
                color: 'var(--ant-color-text)',
              }}
            >
              {record.displayName || record.objectKey}
            </Text>
            {isLatest && (
              <Tag
                color="success"
                icon={<SafetyCertificateOutlined />}
                style={{ marginInlineEnd: 0, flexShrink: 0, fontSize: 11 }}
              >
                最新·受保护
              </Tag>
            )}
          </span>
        );
      },
    },
    {
      title: t('size'),
      dataIndex: 'sizeBytes',
      width: 112,
      align: 'right' as const,
      render: (_: unknown, record: BackupArchive) => (
        <span
          style={{
            fontVariantNumeric: 'tabular-nums',
            color: 'var(--ant-color-text-secondary)',
          }}
        >
          {record.sizeBytes ? formatBytes(Number(record.sizeBytes)) : '—'}
        </span>
      ),
    },
    {
      title: t('lastModified'),
      dataIndex: 'lastModified',
      width: 180,
      render: (_: unknown, record: BackupArchive) =>
        record.lastModified ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(record.lastModified).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('contentType'),
      dataIndex: 'objectKey',
      width: 140,
      render: () => (
        <Tag
          color="blue"
          style={{
            marginInlineEnd: 0,
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 11,
          }}
        >
          application/gzip
        </Tag>
      ),
    },
    {
      title: t('action'),
      width: 112,
      render: (_: unknown, record: BackupArchive) => (
        <Button
          type="link"
          size="small"
          icon={<DownloadOutlined />}
          loading={downloading === record.objectKey}
          onClick={() => handleDownload(record)}
        >
          {t('download')}
        </Button>
      ),
    },
  ];

  return (
    <ContentContainer>
      <Alert
        type="info"
        showIcon
        style={{
          marginBottom: 12,
          borderRadius: 10,
          backgroundColor: 'var(--ant-color-bg-container)',
          borderColor: 'rgba(59, 130, 246, 0.35)',
        }}
        title="平台核心表逻辑备份（仅平台超级管理员可见）"
        description="本页展示对象存储 backups 桶 gowind-cms/ 前缀下的 JSON.GZ 逻辑备份（涵盖 24 张核心身份/权限/组织配置表）。为防止误操作，页面不提供在线恢复入口，恢复仅允许在空库上通过 CLI 与演练文档执行；过期清理默认保留 30 天（由 BACKUP_RETENTION_DAYS 控制）。"
      />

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
              <div style={{ minWidth: 0 }}>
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
                    fontSize: card.small ? 18 : 22,
                    fontWeight: 600,
                    lineHeight: 1.25,
                    fontVariantNumeric: 'tabular-nums',
                    color: 'var(--ant-color-text)',
                    whiteSpace: 'nowrap',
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

      <ListTable<BackupArchive>
        headerTitle={t('title')}
        search={false}
        loading={listQuery.isPending}
        rowKey="objectKey"
        columns={columns}
        request={async () => {
          const resp = await listQuery.refetch();
          const items = resp.data?.items ?? [];
          return {
            data: items,
            total: Number(resp.data?.total) || items.length,
            success: true,
          };
        }}
        dataSource={filteredItems}
        toolBarRender={() => [
          <Input
            key="search"
            allowClear
            prefix={<SearchOutlined style={{ color: 'var(--ant-color-text-quaternary)' }} />}
            placeholder="搜索备份文件名或路径"
            style={{ width: 220 }}
            value={keyword}
            onChange={(e) => setKeyword(e.target.value)}
          />,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: () => void listQuery.refetch(),
        }}
        size="small"
        cardBordered={false}
        pagination={{ pageSize: 15, showSizeChanger: true }}
      />
    </ContentContainer>
  );
}
