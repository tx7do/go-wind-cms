import { useMemo, useState } from 'react';
import ReactECharts from 'echarts-for-react';
import { useNavigate } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import {
  Button,
  Card,
  Col,
  Empty,
  Row,
  Segmented,
  Skeleton,
  Space,
  Spin,
  Tabs,
  Tag,
  Tooltip,
} from 'antd';
import {
  ApiOutlined,
  AuditOutlined,
  ClockCircleOutlined,
  CommentOutlined,
  EyeOutlined,
  FileTextOutlined,
  HeartOutlined,
  InfoCircleOutlined,
  PictureOutlined,
  ReloadOutlined,
  RightOutlined,
  RobotOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { useI18n } from '@/core/i18n';
import { usePreferencesStore } from '@/core/preferences/store';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import AiInsightsCard from '../components/AiInsightsCard';
import { useUserStore } from '@/stores/user';
import {
  DEFAULT_TREND_DAYS,
  useGetAiUsageTrend,
  useGetApiCallTrend,
  useGetCommentStatusDistribution,
  useGetContentTrend,
  useGetDashboardOverview,
  useGetInteractionStats,
  useGetLoginActivity,
  useGetMediaAssetTypeDistribution,
  useGetPostStatusDistribution,
} from '@/api/hooks/dashboard';

// proto3 int64 经 JSON 序列化为字符串("2")，生成器类型标注为 number 与运行时
// 不符，统一转 number。
function toNum(v: number | string | undefined): number {
  return Number(v ?? 0);
}

// 日期截短为 MM-DD，减小 x 轴密度
function shortDate(date: string | undefined): string {
  return date?.length === 10 ? date.slice(5) : (date ?? '');
}

// HTML 转义：防止帖子标题等外部字符串在 ECharts tooltip HTML 中触发 XSS
function escapeHtml(raw: string): string {
  return raw
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');
}

// 字节数人性化展示
function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  const v = bytes / 1024 ** i;
  return `${v >= 100 ? v.toFixed(0) : v.toFixed(1)} ${units[i]}`;
}

// 无标题帖子与超长标题的兜底展示（合并全宽后放宽到 40 字符）
function displayTitle(title: string | undefined, fallback: string, maxLen = 40): string {
  if (!title) return fallback;
  return title.length > maxLen ? `${title.slice(0, maxLen)}…` : title;
}

const chartBaseStyle = { height: 300, width: '100%' } as const;
const spinStyle = { display: 'block', margin: '80px auto' } as const;

const emptyWrapStyle: React.CSSProperties = {
  alignItems: 'center',
  display: 'flex',
  height: 300,
  justifyContent: 'center',
};

/** 跟随全局明暗主题的 ECharts 通用色板 */
function useChartPalette() {
  const mode = usePreferencesStore((s) => s.preferences.theme.mode);
  const isDark = useMemo(() => {
    if (mode === 'auto') {
      return (
        typeof window !== 'undefined' &&
        window.matchMedia('(prefers-color-scheme: dark)').matches
      );
    }
    return mode === 'dark';
  }, [mode]);

  return useMemo(
    () => ({
      axisLine: isDark ? 'rgba(255,255,255,0.12)' : 'rgba(15,23,42,0.12)',
      splitLine: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(15,23,42,0.06)',
      textColor: isDark ? 'rgba(248,250,252,0.72)' : 'rgba(15,23,42,0.65)',
      legendColor: isDark ? 'rgba(248,250,252,0.78)' : 'rgba(15,23,42,0.72)',
    }),
    [isDark],
  );
}

/** 概览卡：主数字为总量，footer 支持自定义说明或近 7 天增量，支持点击下钻与加载骨架屏 */
function OverviewCard({
  icon,
  title,
  hint,
  value,
  footerLeft,
  footerDelta,
  tone,
  loading,
  onClick,
}: {
  icon: React.ReactNode;
  title: string;
  hint?: string;
  value: number | string;
  footerLeft: string;
  footerDelta?: string;
  tone: string;
  loading?: boolean;
  onClick?: () => void;
}) {
  const hasDelta = Boolean(footerDelta && footerDelta !== '+0' && footerDelta !== '+0 B');
  return (
    <Card
      hoverable={Boolean(onClick)}
      onClick={onClick}
      styles={{ body: { padding: '18px 20px' } }}
      style={{ cursor: onClick ? 'pointer' : 'default', height: '100%' }}
    >
      {loading ? (
        <Skeleton active paragraph={{ rows: 1 }} title={{ width: '55%' }} />
      ) : (
        <>
          <div style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
            <div
              style={{
                width: 44,
                height: 44,
                borderRadius: 12,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                fontSize: 20,
                color: tone,
                background: `color-mix(in srgb, ${tone} 14%, transparent)`,
                flexShrink: 0,
              }}
            >
              {icon}
            </div>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div
                style={{
                  alignItems: 'center',
                  color: 'var(--ant-color-text-secondary)',
                  display: 'flex',
                  fontSize: 13,
                  gap: 4,
                }}
              >
                <span
                  style={{
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                  }}
                >
                  {title}
                </span>
                {hint && (
                  <Tooltip title={hint}>
                    <InfoCircleOutlined style={{ fontSize: 12, opacity: 0.7 }} />
                  </Tooltip>
                )}
              </div>
              <div
                style={{
                  fontSize: 24,
                  fontVariantNumeric: 'tabular-nums',
                  fontWeight: 600,
                  lineHeight: 1.35,
                  marginTop: 2,
                }}
              >
                {typeof value === 'number' ? value.toLocaleString() : value}
              </div>
            </div>
          </div>
          <div
            style={{
              alignItems: 'center',
              borderTop: '1px solid var(--ant-color-split)',
              color: 'var(--ant-color-text-tertiary)',
              display: 'flex',
              fontSize: 12,
              justifyContent: 'space-between',
              marginTop: 12,
              paddingTop: 10,
            }}
          >
            <span
              style={{
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
            >
              {footerLeft}
              {footerDelta && (
                <span
                  style={{
                    color: hasDelta
                      ? 'var(--ant-color-success)'
                      : 'var(--ant-color-text-tertiary)',
                    fontVariantNumeric: 'tabular-nums',
                    fontWeight: hasDelta ? 600 : 400,
                    marginLeft: 6,
                  }}
                >
                  {footerDelta}
                </span>
              )}
            </span>
            {onClick && (
              <RightOutlined style={{ flexShrink: 0, fontSize: 10, opacity: 0.45 }} />
            )}
          </div>
        </>
      )}
    </Card>
  );
}

/** 内容增长趋势（近 N 天新增用户/帖子/评论三条平滑面积线） */
const ContentTrendChart = ({ days }: { days: number }) => {
  const { t } = useI18n('dashboard');
  const palette = useChartPalette();
  const { data, isLoading } = useGetContentTrend(days);

  const hasAnyValue = useMemo(() => {
    const u = data?.users ?? [];
    const p = data?.posts ?? [];
    const c = data?.comments ?? [];
    return [...u, ...p, ...c].some((item) => toNum(item.value) > 0);
  }, [data]);

  const option = useMemo(() => {
    const seriesDef = [
      { key: 'users' as const, color: '#3b82f6', name: t('analytics.newUsers') },
      { key: 'posts' as const, color: '#10b981', name: t('analytics.newPosts') },
      {
        key: 'comments' as const,
        color: '#f59e0b',
        name: t('analytics.newComments'),
      },
    ];
    const dates = (data?.users ?? []).map((item) => shortDate(item.date));
    return {
      grid: { bottom: 40, containLabel: true, left: '1%', right: '1.5%', top: '8%' },
      legend: {
        bottom: 0,
        data: seriesDef.map((s) => s.name),
        textStyle: { color: palette.legendColor },
      },
      series: seriesDef.map((s) => ({
        areaStyle: { opacity: 0.12 },
        data: (data?.[s.key] ?? []).map((item) => toNum(item.value)),
        itemStyle: { color: s.color },
        lineStyle: { width: 2 },
        name: s.name,
        showSymbol: false,
        smooth: true,
        type: 'line',
      })),
      tooltip: { axisPointer: { type: 'line' }, trigger: 'axis' },
      xAxis: {
        axisLabel: { color: palette.textColor },
        axisLine: { lineStyle: { color: palette.axisLine } },
        axisTick: { show: false },
        boundaryGap: false,
        data: dates,
        type: 'category',
      },
      yAxis: {
        axisLabel: { color: palette.textColor },
        minInterval: 1,
        splitLine: { lineStyle: { color: palette.splitLine } },
        type: 'value',
      },
    };
  }, [data, palette, t]);

  if (isLoading) return <Spin style={spinStyle} />;
  if (!hasAnyValue) {
    return (
      <div style={emptyWrapStyle}>
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={t('analytics.noTrendData')}
        />
      </div>
    );
  }
  return <ReactECharts option={option} notMerge style={chartBaseStyle} />;
};

/** 内容热度 TOP 榜（合并浏览/点赞，Segmented 切换，全宽减少标题截断） */
const ContentHotTopChart = ({ mode }: { mode: 'views' | 'likes' }) => {
  const { t } = useI18n('dashboard');
  const palette = useChartPalette();
  const { data, isLoading } = useGetInteractionStats();

  const items = useMemo(
    () => (mode === 'views' ? data?.topViewedPosts ?? [] : data?.topLikedPosts ?? []),
    [data, mode],
  );
  const metricLabel = mode === 'views' ? t('analytics.totalViews') : t('analytics.totalLikes');
  const barColor = mode === 'views' ? '#3b82f6' : '#10b981';

  const option = useMemo(() => {
    const titles = items
      .map((item) => displayTitle(item.title, t('analytics.titleFallback')))
      .reverse();
    const counts = items.map((item) => toNum(item.likeCount)).reverse();
    const fullTitles = items
      .map((item) => item.title || t('analytics.titleFallback'))
      .reverse();
    return {
      grid: { bottom: 16, containLabel: true, left: '1%', right: '6%', top: '4%' },
      series: [
        {
          barMaxWidth: 24,
          data: counts,
          itemStyle: { borderRadius: [0, 6, 6, 0], color: barColor },
          label: { color: palette.textColor, position: 'right', show: true },
          name: metricLabel,
          type: 'bar',
        },
      ],
      tooltip: {
        formatter: (params: unknown) => {
          const p = params as { dataIndex: number } | { dataIndex: number }[];
          const idx = Array.isArray(p) ? p[0].dataIndex : p.dataIndex;
          return `${escapeHtml(fullTitles[idx])}<br/>${metricLabel}: ${counts[idx]}`;
        },
        trigger: 'axis',
      },
      xAxis: {
        axisLabel: { color: palette.textColor },
        minInterval: 1,
        splitLine: { lineStyle: { color: palette.splitLine } },
        type: 'value',
      },
      yAxis: {
        axisLabel: { color: palette.textColor },
        axisLine: { lineStyle: { color: palette.axisLine } },
        axisTick: { show: false },
        data: titles,
        type: 'category',
      },
    };
  }, [barColor, items, metricLabel, palette, t]);

  if (isLoading) return <Spin style={spinStyle} />;
  if (items.length === 0) {
    return (
      <div style={emptyWrapStyle}>
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={
            mode === 'views' ? t('analytics.noViewData') : t('analytics.noInteractionData')
          }
        />
      </div>
    );
  }
  return <ReactECharts option={option} notMerge style={chartBaseStyle} />;
};

/** 环形分布图数据项 */
interface DonutDatum {
  color?: string;
  name: string;
  value: number;
}

/**
 * 环形分布图：无扇区标注，中心总量走 HTML 叠加层（随明暗主题换色），底部图例带计数。
 */
const DonutChart = ({ data, unitText }: { data: DonutDatum[]; unitText: string }) => {
  const { t } = useI18n('dashboard');
  const palette = useChartPalette();
  const total = useMemo(() => data.reduce((sum, d) => sum + d.value, 0), [data]);
  const byName = useMemo(
    () => Object.fromEntries(data.map((d) => [d.name, d.value])) as Record<string, number>,
    [data],
  );

  const option = useMemo(
    () => ({
      legend: {
        bottom: 0,
        formatter: (name: string) => `${name} ${byName[name] ?? 0}`,
        icon: 'circle',
        itemHeight: 8,
        itemWidth: 8,
        textStyle: { color: palette.legendColor },
      },
      series: [
        {
          avoidLabelOverlap: true,
          center: ['50%', '42%'],
          data: data.map((d) => ({
            itemStyle: d.color ? { color: d.color } : undefined,
            name: d.name,
            value: d.value,
          })),
          itemStyle: { borderColor: 'transparent', borderRadius: 5, borderWidth: 2 },
          label: { show: false },
          labelLine: { show: false },
          radius: ['52%', '74%'],
          type: 'pie',
        },
      ],
      tooltip: { trigger: 'item' },
    }),
    [data, byName, palette.legendColor],
  );

  if (total === 0) {
    return (
      <div style={emptyWrapStyle}>
        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('analytics.noData')} />
      </div>
    );
  }

  return (
    <div style={{ position: 'relative' }}>
      <ReactECharts option={option} notMerge style={chartBaseStyle} />
      <div
        style={{
          alignItems: 'center',
          display: 'flex',
          flexDirection: 'column',
          inset: 0,
          justifyContent: 'center',
          pointerEvents: 'none',
          position: 'absolute',
          transform: 'translateY(-8%)',
        }}
      >
        <span
          style={{
            fontSize: 24,
            fontVariantNumeric: 'tabular-nums',
            fontWeight: 600,
            lineHeight: 1.2,
          }}
        >
          {total.toLocaleString()}
        </span>
        <span
          style={{
            fontSize: 12,
            color: 'var(--ant-color-text-secondary)',
            marginTop: 2,
          }}
        >
          {unitText}
        </span>
      </div>
    </div>
  );
};

/** 互动类型分布（点赞/收藏/浏览环形，中心为交互与浏览累计总量） */
const InteractionDistributionChart = () => {
  const { t } = useI18n('dashboard');
  const { data, isLoading } = useGetInteractionStats();

  if (isLoading) return <Spin style={spinStyle} />;
  const items: DonutDatum[] = [
    { color: '#10b981', name: t('analytics.totalLikes'), value: toNum(data?.totalLikes) },
    { color: '#3b82f6', name: t('analytics.totalWatches'), value: toNum(data?.totalWatches) },
    { color: '#f59e0b', name: t('analytics.totalViews'), value: toNum(data?.totalViews) },
  ];
  return <DonutChart data={items} unitText={t('analytics.unitInteractions')} />;
};

/** 登录活跃趋势（近 N 天成功/失败/活跃用户三线） */
const LoginActivityChart = ({ days }: { days: number }) => {
  const { t } = useI18n('dashboard');
  const palette = useChartPalette();
  const { data, isLoading } = useGetLoginActivity(days);

  const hasAnyValue = useMemo(() => {
    return [
      ...(data?.success ?? []),
      ...(data?.failed ?? []),
      ...(data?.activeUsers ?? []),
    ].some((item) => toNum(item.value) > 0);
  }, [data]);

  const option = useMemo(() => {
    const success = data?.success ?? [];
    const seriesDef = [
      { data: success, color: '#10b981', name: t('analytics.loginSuccess') },
      {
        data: data?.failed ?? [],
        color: '#ef4444',
        name: t('analytics.loginFailed'),
      },
      {
        data: data?.activeUsers ?? [],
        color: '#8b5cf6',
        name: t('analytics.activeUsers'),
      },
    ];
    return {
      grid: { bottom: 40, containLabel: true, left: '1%', right: '1.5%', top: '8%' },
      legend: {
        bottom: 0,
        data: seriesDef.map((s) => s.name),
        textStyle: { color: palette.legendColor },
      },
      series: seriesDef.map((s) => ({
        areaStyle: { opacity: 0.12 },
        data: s.data.map((item) => toNum(item.value)),
        itemStyle: { color: s.color },
        lineStyle: { width: 2 },
        name: s.name,
        showSymbol: false,
        smooth: true,
        type: 'line',
      })),
      tooltip: { axisPointer: { type: 'line' }, trigger: 'axis' },
      xAxis: {
        axisLabel: { color: palette.textColor },
        axisLine: { lineStyle: { color: palette.axisLine } },
        axisTick: { show: false },
        boundaryGap: false,
        data: success.map((item) => shortDate(item.date)),
        type: 'category',
      },
      yAxis: {
        axisLabel: { color: palette.textColor },
        minInterval: 1,
        splitLine: { lineStyle: { color: palette.splitLine } },
        type: 'value',
      },
    };
  }, [data, palette, t]);

  if (isLoading) return <Spin style={spinStyle} />;
  if (!hasAnyValue) {
    return (
      <div style={emptyWrapStyle}>
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={t('analytics.noTrendData')}
        />
      </div>
    );
  }
  return <ReactECharts option={option} notMerge style={chartBaseStyle} />;
};

/** AI 用量趋势（近 N 天调用次数柱 + Token 消耗线，双 Y 轴） */
const AiUsageChart = ({ days }: { days: number }) => {
  const { t } = useI18n('dashboard');
  const palette = useChartPalette();
  const { data, isLoading } = useGetAiUsageTrend(days);

  const hasAnyValue = useMemo(() => {
    return [...(data?.calls ?? []), ...(data?.tokens ?? [])].some(
      (item) => toNum(item.value) > 0,
    );
  }, [data]);

  const option = useMemo(() => {
    const calls = data?.calls ?? [];
    const tokens = data?.tokens ?? [];
    return {
      grid: { bottom: 40, containLabel: true, left: '1%', right: '1.5%', top: '8%' },
      legend: {
        bottom: 0,
        data: [t('analytics.aiCalls'), t('analytics.aiTokens')],
        textStyle: { color: palette.legendColor },
      },
      series: [
        {
          barMaxWidth: 24,
          data: calls.map((item) => toNum(item.value)),
          itemStyle: { borderRadius: [4, 4, 0, 0], color: '#3b82f6' },
          name: t('analytics.aiCalls'),
          type: 'bar',
          yAxisIndex: 0,
        },
        {
          areaStyle: { opacity: 0.12 },
          data: tokens.map((item) => toNum(item.value)),
          itemStyle: { color: '#f59e0b' },
          lineStyle: { width: 2 },
          name: t('analytics.aiTokens'),
          showSymbol: false,
          smooth: true,
          type: 'line',
          yAxisIndex: 1,
        },
      ],
      tooltip: { axisPointer: { type: 'shadow' }, trigger: 'axis' },
      xAxis: {
        axisLabel: { color: palette.textColor },
        axisLine: { lineStyle: { color: palette.axisLine } },
        axisTick: { show: false },
        boundaryGap: true,
        data: calls.map((item) => shortDate(item.date)),
        type: 'category',
      },
      yAxis: [
        {
          axisLabel: { color: palette.textColor },
          minInterval: 1,
          splitLine: { lineStyle: { color: palette.splitLine } },
          type: 'value',
        },
        {
          axisLabel: { color: palette.textColor },
          splitLine: { show: false },
          type: 'value',
        },
      ],
    };
  }, [data, palette, t]);

  if (isLoading) return <Spin style={spinStyle} />;
  if (!hasAnyValue) {
    return (
      <div style={emptyWrapStyle}>
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={t('analytics.noTrendData')}
        />
      </div>
    );
  }
  return <ReactECharts option={option} notMerge style={chartBaseStyle} />;
};

/** API 调用量趋势（近 N 天网关请求单线面积图） */
const ApiCallChart = ({ days }: { days: number }) => {
  const { t } = useI18n('dashboard');
  const palette = useChartPalette();
  const { data, isLoading } = useGetApiCallTrend(days);

  const hasAnyValue = useMemo(
    () => (data?.calls ?? []).some((item) => toNum(item.value) > 0),
    [data],
  );

  const option = useMemo(() => {
    const calls = data?.calls ?? [];
    return {
      grid: { bottom: 40, containLabel: true, left: '1%', right: '1.5%', top: '8%' },
      legend: {
        bottom: 0,
        data: [t('analytics.apiCalls')],
        textStyle: { color: palette.legendColor },
      },
      series: [
        {
          areaStyle: { opacity: 0.14 },
          data: calls.map((item) => toNum(item.value)),
          itemStyle: { color: '#10b981' },
          lineStyle: { width: 2 },
          name: t('analytics.apiCalls'),
          showSymbol: false,
          smooth: true,
          type: 'line',
        },
      ],
      tooltip: { axisPointer: { type: 'line' }, trigger: 'axis' },
      xAxis: {
        axisLabel: { color: palette.textColor },
        axisLine: { lineStyle: { color: palette.axisLine } },
        axisTick: { show: false },
        boundaryGap: false,
        data: calls.map((item) => shortDate(item.date)),
        type: 'category',
      },
      yAxis: {
        axisLabel: { color: palette.textColor },
        minInterval: 1,
        splitLine: { lineStyle: { color: palette.splitLine } },
        type: 'value',
      },
    };
  }, [data, palette, t]);

  if (isLoading) return <Spin style={spinStyle} />;
  if (!hasAnyValue) {
    return (
      <div style={emptyWrapStyle}>
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description={t('analytics.noTrendData')}
        />
      </div>
    );
  }
  return <ReactECharts option={option} notMerge style={chartBaseStyle} />;
};

// 帖子状态 → 环形图颜色/i18n 键；未识别状态回退原始值展示
const POST_STATUS_META: Record<string, { color: string; labelKey: string }> = {
  POST_STATUS_DRAFT: { color: '#3b82f6', labelKey: 'analytics.statusDraft' },
  POST_STATUS_PUBLISHED: { color: '#10b981', labelKey: 'analytics.statusPublished' },
  POST_STATUS_SCHEDULED: { color: '#f59e0b', labelKey: 'analytics.statusScheduled' },
};

/** 帖子状态分布（环形图，排除回收站） */
const PostStatusChart = () => {
  const { t } = useI18n('dashboard');
  const { data, isLoading } = useGetPostStatusDistribution();

  if (isLoading) return <Spin style={spinStyle} />;
  const items: DonutDatum[] = (data?.items ?? []).map((item) => {
    const meta = item.status ? POST_STATUS_META[item.status] : undefined;
    return {
      color: meta?.color,
      name: meta ? t(meta.labelKey) : (item.status ?? ''),
      value: toNum(item.count),
    };
  });
  return <DonutChart data={items} unitText={t('analytics.unitPosts')} />;
};

// 评论状态 → 环形图颜色/i18n 键（后端把 NULL 状态归并为已通过）
const COMMENT_STATUS_META: Record<string, { color: string; labelKey: string }> = {
  STATUS_PENDING: { color: '#f59e0b', labelKey: 'analytics.statusPending' },
  STATUS_APPROVED: { color: '#10b981', labelKey: 'analytics.statusApproved' },
  STATUS_REJECTED: { color: '#ef4444', labelKey: 'analytics.statusRejected' },
  STATUS_SPAM: { color: '#8c8c8c', labelKey: 'analytics.statusSpam' },
};

/** 评论状态分布（环形图，NULL 状态按已通过计） */
const CommentStatusChart = () => {
  const { t } = useI18n('dashboard');
  const { data, isLoading } = useGetCommentStatusDistribution();

  if (isLoading) return <Spin style={spinStyle} />;
  const items: DonutDatum[] = (data?.items ?? []).map((item) => {
    const meta = item.status ? COMMENT_STATUS_META[item.status] : undefined;
    return {
      color: meta?.color,
      name: meta ? t(meta.labelKey) : (item.status ?? ''),
      value: toNum(item.count),
    };
  });
  return <DonutChart data={items} unitText={t('analytics.unitComments')} />;
};

// 媒体类型 → 环形图颜色/i18n 键（后端把 NULL 类型归并为其他）
const MEDIA_TYPE_META: Record<string, { color: string; labelKey: string }> = {
  ASSET_TYPE_IMAGE: { color: '#3b82f6', labelKey: 'analytics.assetImage' },
  ASSET_TYPE_VIDEO: { color: '#8b5cf6', labelKey: 'analytics.assetVideo' },
  ASSET_TYPE_DOCUMENT: { color: '#f59e0b', labelKey: 'analytics.assetDocument' },
  ASSET_TYPE_AUDIO: { color: '#ec4899', labelKey: 'analytics.assetAudio' },
  ASSET_TYPE_ARCHIVE: { color: '#8c8c8c', labelKey: 'analytics.assetArchive' },
  ASSET_TYPE_OTHER: { color: '#14b8a6', labelKey: 'analytics.assetOther' },
};

/** 媒体类型分布（环形图，NULL 类型按其他计） */
const MediaTypeChart = () => {
  const { t } = useI18n('dashboard');
  const { data, isLoading } = useGetMediaAssetTypeDistribution();

  if (isLoading) return <Spin style={spinStyle} />;
  const items: DonutDatum[] = (data?.items ?? []).map((item) => {
    const meta = item.status ? MEDIA_TYPE_META[item.status] : undefined;
    return {
      color: meta?.color,
      name: meta ? t(meta.labelKey) : (item.status ?? ''),
      value: toNum(item.count),
    };
  });
  return <DonutChart data={items} unitText={t('analytics.unitAssets')} />;
};

/** 待办提醒条：待审评论/草稿/定时发布，点击跳转对应列表页 */
const TodoStrip = () => {
  const { t } = useI18n('dashboard');
  const navigate = useNavigate();
  const { data, isLoading } = useGetDashboardOverview();

  if (isLoading) return null;
  const items = [
    {
      count: toNum(data?.pendingCommentCount),
      icon: <AuditOutlined />,
      key: 'pendingComments',
      path: '/engagement/comments',
    },
    {
      count: toNum(data?.draftPostCount),
      icon: <FileTextOutlined />,
      key: 'draftPosts',
      path: '/content/posts',
    },
    {
      count: toNum(data?.scheduledPostCount),
      icon: <ClockCircleOutlined />,
      key: 'scheduledPosts',
      path: '/content/posts',
    },
  ];
  return (
    <Card styles={{ body: { padding: '12px 20px' } }}>
      <div style={{ alignItems: 'center', display: 'flex', flexWrap: 'wrap', gap: 10 }}>
        <span
          style={{
            color: 'var(--ant-color-text-secondary)',
            fontSize: 13,
            fontWeight: 500,
            marginRight: 4,
          }}
        >
          {t('analytics.todoTitle')}
        </span>
        {items.map((item) => (
          <Button
            key={item.key}
            onClick={() => navigate(item.path)}
            shape="round"
            size="middle"
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 6,
            }}
            type={item.count > 0 ? 'default' : 'text'}
          >
            {item.icon}
            <span>{t(`analytics.${item.key}`)}</span>
            <Tag
              color={item.count > 0 ? 'warning' : 'default'}
              style={{
                borderRadius: 999,
                fontVariantNumeric: 'tabular-nums',
                fontWeight: 600,
                marginInlineEnd: 0,
              }}
            >
              {item.count.toLocaleString()}
            </Tag>
          </Button>
        ))}
      </div>
    </Card>
  );
};

/**
 * 分析页：8 张对称概览卡（4×2，含总浏览/已发布/AI 与 API 汇总，支持下钻）
 * + 待办提醒 + AI 洞察（平台专属）+ 趋势 Tab 卡（7/30/90 天可切换）
 * + 内容热度 TOP 榜（浏览/点赞切换）+ 四分布环形图。
 */
const Dashboard = () => {
  const { t } = useI18n('dashboard');
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const isTenantUser = useUserStore((st) => st.isTenantUser);
  const [trendDays, setTrendDays] = useState<number>(DEFAULT_TREND_DAYS);
  const [topMode, setTopMode] = useState<'views' | 'likes'>('views');
  const [refreshing, setRefreshing] = useState(false);

  const overviewQuery = useGetDashboardOverview();
  const aiTrendQuery = useGetAiUsageTrend(trendDays);
  const apiTrendQuery = useGetApiCallTrend(trendDays);
  const o = overviewQuery.data;

  const handleRefresh = async () => {
    setRefreshing(true);
    try {
      await queryClient.invalidateQueries({
        predicate: (query) => {
          const key = String(query.queryKey[0] ?? '');
          return [
            'getDashboardOverview',
            'getContentTrend',
            'getInteractionStats',
            'getLoginActivity',
            'getAiUsageTrend',
            'getApiCallTrend',
            'getPostStatusDistribution',
            'getCommentStatusDistribution',
            'getMediaAssetTypeDistribution',
          ].includes(key);
        },
      });
    } finally {
      setRefreshing(false);
    }
  };

  const overviewItems: Array<{
    icon: React.ReactNode;
    title: string;
    hint?: string;
    footerLeft: string;
    footerDelta?: string;
    tone: string;
    value: number | string;
    loading?: boolean;
    path?: string;
  }> = [
    {
      footerDelta: `+${toNum(o?.newUserCountWeek).toLocaleString()}`,
      footerLeft: t('analytics.weeklyNew'),
      icon: <UserOutlined />,
      loading: overviewQuery.isLoading,
      path: '/opm/users',
      title: t('analytics.userCountTotal'),
      tone: '#3b82f6',
      value: toNum(o?.userCount),
    },
    {
      footerDelta: `+${toNum(o?.newPostCountWeek).toLocaleString()}`,
      footerLeft: t('analytics.publishedPostsCount', {
        count: toNum(o?.publishedPostCount).toLocaleString(),
      }),
      icon: <FileTextOutlined />,
      loading: overviewQuery.isLoading,
      path: '/content/posts',
      title: t('analytics.postCountTotal'),
      tone: '#10b981',
      value: toNum(o?.postCount),
    },
    {
      footerDelta: `+${toNum(o?.newCommentCountWeek).toLocaleString()}`,
      footerLeft: t('analytics.weeklyNew'),
      icon: <CommentOutlined />,
      loading: overviewQuery.isLoading,
      path: '/engagement/comments',
      title: t('analytics.commentCountTotal'),
      tone: '#8b5cf6',
      value: toNum(o?.commentCount),
    },
    {
      footerLeft: t('analytics.viewsFooter'),
      hint: t('analytics.viewsHint'),
      icon: <EyeOutlined />,
      loading: overviewQuery.isLoading,
      title: t('analytics.viewsTotal'),
      tone: '#0ea5e9',
      value: toNum(o?.totalViews),
    },
    {
      footerDelta: `+${toNum(o?.newLikeCountWeek).toLocaleString()}`,
      footerLeft: t('analytics.weeklyLikes'),
      hint: t('analytics.interactionCountHint'),
      icon: <HeartOutlined />,
      loading: overviewQuery.isLoading,
      title: t('analytics.interactionCountTotal'),
      tone: '#16a34a',
      value: toNum(o?.interactionCount),
    },
    {
      footerDelta: `+${formatBytes(toNum(o?.newMediaStorageBytesWeek))}`,
      footerLeft: t('analytics.storageFooter', {
        size: formatBytes(toNum(o?.mediaStorageBytes)),
      }),
      icon: <PictureOutlined />,
      loading: overviewQuery.isLoading,
      path: '/media/media-assets',
      title: t('analytics.mediaCountTotal'),
      tone: '#f59e0b',
      value: toNum(o?.mediaAssetCount),
    },
    {
      footerLeft: t('analytics.aiTokensFooter', {
        days: trendDays,
        tokens: toNum(aiTrendQuery.data?.totalTokens).toLocaleString(),
      }),
      icon: <RobotOutlined />,
      loading: aiTrendQuery.isLoading,
      path: '/ai/usage',
      title: t('analytics.aiCallsTotal'),
      tone: '#ec4899',
      value: toNum(aiTrendQuery.data?.totalCalls),
    },
    {
      footerLeft: t('analytics.apiCallsFooter', { days: trendDays }),
      icon: <ApiOutlined />,
      loading: apiTrendQuery.isLoading,
      path: '/log/api-audit-logs',
      title: t('analytics.apiCallsTotal'),
      tone: '#14b8a6',
      value: toNum(apiTrendQuery.data?.totalCalls),
    },
  ];

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      {/* 概览卡：4×2 对称网格（支持点击下钻） */}
      <Row gutter={[16, 16]}>
        {overviewItems.map((item) => (
          <Col key={item.title} lg={12} sm={12} xl={6} xs={24}>
            <OverviewCard
              footerDelta={item.footerDelta}
              footerLeft={item.footerLeft}
              hint={item.hint}
              icon={item.icon}
              loading={item.loading}
              onClick={item.path ? () => navigate(item.path as string) : undefined}
              title={item.title}
              tone={item.tone}
              value={item.value}
            />
          </Col>
        ))}
      </Row>

      {/* 待办提醒：待审评论 / 草稿 / 定时发布 */}
      <div style={{ marginTop: 16 }}>
        <TodoStrip />
      </div>

      {/* AI 安全与异常洞察（平台用户专属） */}
      {!isTenantUser && (
        <div style={{ marginTop: 16 }}>
          <AiInsightsCard />
        </div>
      )}

      {/* 趋势卡：内容增长 / 登录活跃 / AI 用量 / API 调用 + 时间范围与刷新 */}
      <Card style={{ marginTop: 16 }} styles={{ body: { paddingTop: 12 } }}>
        <Tabs
          tabBarExtraContent={
            <Space size={8}>
              <Segmented
                onChange={(val) => setTrendDays(Number(val))}
                options={[
                  { label: t('analytics.days7'), value: 7 },
                  { label: t('analytics.days30'), value: 30 },
                  { label: t('analytics.days90'), value: 90 },
                ]}
                size="small"
                value={trendDays}
              />
              <Button
                icon={<ReloadOutlined />}
                loading={refreshing}
                onClick={handleRefresh}
                size="small"
              >
                {t('analytics.refresh')}
              </Button>
            </Space>
          }
          items={[
            {
              key: 'contentTrend',
              label: t('analytics.contentTrend'),
              children: <ContentTrendChart days={trendDays} />,
            },
            {
              key: 'loginActivity',
              label: t('analytics.loginActivity'),
              children: <LoginActivityChart days={trendDays} />,
            },
            {
              key: 'aiUsage',
              label: t('analytics.aiUsageTrend'),
              children: <AiUsageChart days={trendDays} />,
            },
            {
              key: 'apiCalls',
              label: t('analytics.apiCallTrend'),
              children: <ApiCallChart days={trendDays} />,
            },
          ]}
        />
      </Card>

      {/* 内容热度 TOP 榜（合并浏览/点赞，全宽避免标题截断） */}
      <Card
        extra={
          <Segmented
            onChange={(val) => setTopMode(val as 'views' | 'likes')}
            options={[
              { label: t('analytics.tabViews'), value: 'views' },
              { label: t('analytics.tabLikes'), value: 'likes' },
            ]}
            size="small"
            value={topMode}
          />
        }
        style={{ marginTop: 16 }}
        styles={{ body: { paddingTop: 12 } }}
        title={t('analytics.contentHotTop')}
      >
        <ContentHotTopChart mode={topMode} />
      </Card>

      {/* 四分布环形图（满排 4 列） */}
      <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
        <Col lg={6} sm={12} xs={24}>
          <Card
            title={t('analytics.interactionDistribution')}
            styles={{ body: { paddingTop: 12 } }}
          >
            <InteractionDistributionChart />
          </Card>
        </Col>
        <Col lg={6} sm={12} xs={24}>
          <Card
            title={t('analytics.postStatusDistribution')}
            styles={{ body: { paddingTop: 12 } }}
          >
            <PostStatusChart />
          </Card>
        </Col>
        <Col lg={6} sm={12} xs={24}>
          <Card
            title={t('analytics.commentStatusDistribution')}
            styles={{ body: { paddingTop: 12 } }}
          >
            <CommentStatusChart />
          </Card>
        </Col>
        <Col lg={6} sm={12} xs={24}>
          <Card
            title={t('analytics.mediaTypeDistribution')}
            styles={{ body: { paddingTop: 12 } }}
          >
            <MediaTypeChart />
          </Card>
        </Col>
      </Row>
    </ContentContainer>
  );
};

export default Dashboard;
