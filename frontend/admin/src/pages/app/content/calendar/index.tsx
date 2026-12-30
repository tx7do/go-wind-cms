import { useCallback, useEffect, useMemo, useState } from 'react';
import {
  App,
  Button,
  Calendar,
  Empty,
  Modal,
  Segmented,
  Select,
  Spin,
  Tag,
  Tooltip,
} from 'antd';
import type { CalendarMode } from 'antd/es/calendar/generateCalendar';
import {
  ClockCircleOutlined,
  EditOutlined,
  LeftOutlined,
  PlusOutlined,
  ReloadOutlined,
  RightOutlined,
} from '@ant-design/icons';
import dayjs, { type Dayjs } from 'dayjs';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { PaginationQuery } from '@/core';
import { fetchListPosts } from '@/api/hooks/post';
import './calendar.css';

/**
 * 内容日历（排期视图）：按发布时间把「定时排期」与「已发布」文章铺到月历/年历上。
 * 数据走既有 ListPosts（状态过滤 + 大页拉取后前端按日分桶）；
 * 使用不透明卡片容器避免 PageContainer 绝对定位层透出底层标题。
 */

type PostRow = {
  id?: string;
  status?: string;
  publishTime?: string;
  translations?: { title?: string; languageCode?: string }[];
};

const STATUS_COLOR: Record<string, string> = {
  POST_STATUS_SCHEDULED: 'purple',
  POST_STATUS_PUBLISHED: 'green',
};

function statusKey(status?: string): string {
  if (!status) return '';
  return status.startsWith('POST_STATUS_') ? status : `POST_STATUS_${status}`;
}

function postTitle(p: PostRow): string {
  for (const tr of p.translations ?? []) {
    if (tr.title) return tr.title;
  }
  return `#${p.id ?? ''}`;
}

export default function ContentCalendarPage() {
  const { t } = useTranslation('content-calendar');
  const { message } = App.useApp();
  const navigate = useNavigate();

  const [loading, setLoading] = useState(false);
  const [posts, setPosts] = useState<PostRow[]>([]);
  const [viewDate, setViewDate] = useState<Dayjs>(() => dayjs());
  const [mode, setMode] = useState<CalendarMode>('month');
  const [dayOpen, setDayOpen] = useState<Dayjs | undefined>();

  const loadPosts = useCallback(async () => {
    setLoading(true);
    try {
      const scheduled = await fetchListPosts(
        new PaginationQuery({
          paging: { page: 1, pageSize: 200 },
          formValues: { status: 'POST_STATUS_SCHEDULED' },
          orderBy: ['publishTime'],
        }),
      );
      const published = await fetchListPosts(
        new PaginationQuery({
          paging: { page: 1, pageSize: 100 },
          formValues: { status: 'POST_STATUS_PUBLISHED' },
          orderBy: ['-publishTime'],
        }),
      );
      setPosts([...(scheduled.items ?? []), ...(published.items ?? [])] as PostRow[]);
    } catch (error) {
      console.error('Load calendar posts failed:', error);
      message.error(t('loadFailed'));
    } finally {
      setLoading(false);
    }
  }, [message, t]);

  useEffect(() => {
    // 经宏任务拉起：loadPosts 首行同步 setLoading 会被 set-state-in-effect 规则命中
    const timer = setTimeout(() => void loadPosts(), 0);
    return () => clearTimeout(timer);
  }, [loadPosts]);

  const { byDay, byMonth, unscheduledCount } = useMemo(() => {
    const dayMap = new Map<string, PostRow[]>();
    const monthMap = new Map<string, { published: number; scheduled: number }>();
    let missing = 0;

    for (const p of posts) {
      if (!p.publishTime) {
        missing += 1;
        continue;
      }
      const d = dayjs(p.publishTime);
      if (!d.isValid()) {
        missing += 1;
        continue;
      }
      const dayKey = d.format('YYYY-MM-DD');
      const list = dayMap.get(dayKey) ?? [];
      list.push(p);
      dayMap.set(dayKey, list);

      const mKey = d.format('YYYY-MM');
      const mStat = monthMap.get(mKey) ?? { published: 0, scheduled: 0 };
      if (statusKey(p.status) === 'POST_STATUS_SCHEDULED') {
        mStat.scheduled += 1;
      } else {
        mStat.published += 1;
      }
      monthMap.set(mKey, mStat);
    }

    return { byDay: dayMap, byMonth: monthMap, unscheduledCount: missing };
  }, [posts]);

  const currentMonthStats = useMemo(() => {
    return byMonth.get(viewDate.format('YYYY-MM')) ?? { published: 0, scheduled: 0 };
  }, [byMonth, viewDate]);

  const dayPosts = dayOpen ? byDay.get(dayOpen.format('YYYY-MM-DD')) ?? [] : [];

  const statusTag = (status?: string) => {
    const sk = statusKey(status);
    return (
      <Tag color={STATUS_COLOR[sk] ?? 'default'} style={{ marginInlineEnd: 0 }}>
        {t(sk === 'POST_STATUS_SCHEDULED' ? 'scheduled' : 'published')}
      </Tag>
    );
  };

  const renderDateCell = (value: Dayjs) => {
    const list = byDay.get(value.format('YYYY-MM-DD')) ?? [];
    if (list.length === 0) return null;
    return (
      <ul className="content-calendar-events">
        {list.slice(0, 3).map((p) => {
          const isScheduled = statusKey(p.status) === 'POST_STATUS_SCHEDULED';
          const title = postTitle(p);
          const timeText = p.publishTime ? dayjs(p.publishTime).format('HH:mm') : '';
          return (
            <Tooltip
              key={p.id}
              title={`${t(isScheduled ? 'scheduled' : 'published')} · ${timeText ? `${timeText} ` : ''}${title}`}
            >
              <li
                className={`content-calendar-event ${
                  isScheduled
                    ? 'content-calendar-event--scheduled'
                    : 'content-calendar-event--published'
                }`}
                onClick={(e) => {
                  e.stopPropagation();
                  if (p.id) navigate(`/content/posts/edit/${p.id}`);
                }}
              >
                <span
                  className={`content-calendar-dot ${
                    isScheduled
                      ? 'content-calendar-dot--scheduled'
                      : 'content-calendar-dot--published'
                  }`}
                />
                <span className="content-calendar-event-title">{title}</span>
                {timeText && <span className="content-calendar-event-time">{timeText}</span>}
              </li>
            </Tooltip>
          );
        })}
        {list.length > 3 && (
          <li className="content-calendar-more">
            {t('moreItems', { count: list.length - 3 })}
          </li>
        )}
      </ul>
    );
  };

  const renderMonthCell = (value: Dayjs) => {
    const stat = byMonth.get(value.format('YYYY-MM'));
    if (!stat || (stat.published === 0 && stat.scheduled === 0)) return null;
    return (
      <div className="content-calendar-month-summary">
        {stat.published > 0 && (
          <span className="content-calendar-month-pill">
            <span className="content-calendar-dot content-calendar-dot--published" />
            {t('published')} {stat.published}
          </span>
        )}
        {stat.scheduled > 0 && (
          <span className="content-calendar-month-pill">
            <span className="content-calendar-dot content-calendar-dot--scheduled" />
            {t('scheduled')} {stat.scheduled}
          </span>
        )}
      </div>
    );
  };

  const renderHeader = ({
    value,
    type,
    onChange,
    onTypeChange,
  }: {
    value: Dayjs;
    type: CalendarMode;
    onChange: (date: Dayjs) => void;
    onTypeChange: (nextType: CalendarMode) => void;
  }) => {
    const currentYear = value.year();
    const yearOptions = Array.from({ length: 11 }, (_, i) => {
      const y = currentYear - 5 + i;
      return { value: y, label: `${y}${t('yearSuffix')}` };
    });
    const monthOptions = Array.from({ length: 12 }, (_, m) => ({
      value: m,
      label: `${m + 1}${t('monthSuffix')}`,
    }));

    const shift = (delta: number) => {
      const next = type === 'month' ? value.add(delta, 'month') : value.add(delta, 'year');
      onChange(next);
    };

    return (
      <div className="content-calendar-header">
        <div className="content-calendar-title-row">
          <h2 className="content-calendar-title">{t('title')}</h2>
          <div className="content-calendar-legend">
            <span className="content-calendar-legend-pill">
              <span className="content-calendar-dot content-calendar-dot--published" />
              {t('published')} {currentMonthStats.published}
            </span>
            <span className="content-calendar-legend-pill">
              <span className="content-calendar-dot content-calendar-dot--scheduled" />
              {t('scheduled')} {currentMonthStats.scheduled}
            </span>
            {unscheduledCount > 0 && (
              <Tooltip title={t('unscheduledTooltip', { count: unscheduledCount })}>
                <button
                  type="button"
                  className="content-calendar-legend-pill content-calendar-legend-pill--link"
                  onClick={() => navigate('/content/posts')}
                >
                  <span className="content-calendar-dot content-calendar-dot--muted" />
                  {t('unscheduledHint', { count: unscheduledCount })}
                </button>
              </Tooltip>
            )}
          </div>
        </div>

        <div className="content-calendar-controls">
          <Button.Group>
            <Button icon={<LeftOutlined />} onClick={() => shift(-1)} />
            <Button onClick={() => onChange(dayjs())}>{t('today')}</Button>
            <Button icon={<RightOutlined />} onClick={() => shift(1)} />
          </Button.Group>

          <Select
            size="middle"
            style={{ width: 92 }}
            value={currentYear}
            options={yearOptions}
            onChange={(y) => onChange(value.year(y))}
          />
          {type === 'month' && (
            <Select
              size="middle"
              style={{ width: 78 }}
              value={value.month()}
              options={monthOptions}
              onChange={(m) => onChange(value.month(m))}
            />
          )}

          <Segmented<CalendarMode>
            value={type}
            onChange={onTypeChange}
            options={[
              { label: t('monthMode'), value: 'month' },
              { label: t('yearMode'), value: 'year' },
            ]}
          />

          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void loadPosts()}
          >
            {t('reload')}
          </Button>
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => navigate('/content/posts/create')}
          >
            {t('newPost')}
          </Button>
        </div>
      </div>
    );
  };

  return (
    <ContentContainer>
      <div className="content-calendar-card">
        <Spin spinning={loading} style={{ flex: 1 }}>
          <div className="content-calendar-body">
            <Calendar
              value={viewDate}
              mode={mode}
              onPanelChange={(nextDate, nextMode) => {
                setViewDate(nextDate);
                setMode(nextMode);
              }}
              onSelect={(value, info) => {
                setViewDate(value);
                if (
                  info.source === 'date' &&
                  (byDay.get(value.format('YYYY-MM-DD')) ?? []).length > 0
                ) {
                  setDayOpen(value);
                }
              }}
              headerRender={renderHeader}
              cellRender={(value, info) => {
                if (info.type === 'date') return renderDateCell(value);
                if (info.type === 'month') return renderMonthCell(value);
                return info.originNode;
              }}
            />
          </div>
        </Spin>
      </div>

      <Modal
        title={
          dayOpen ? (
            <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
              <span>{dayOpen.format('YYYY-MM-DD')}</span>
              <Tag style={{ marginInlineEnd: 0 }}>
                {t('dayCount', { count: dayPosts.length })}
              </Tag>
            </div>
          ) : (
            ''
          )
        }
        open={!!dayOpen}
        onCancel={() => setDayOpen(undefined)}
        footer={null}
        width={560}
        destroyOnHidden
      >
        {dayPosts.length === 0 ? (
          <Empty description={t('emptyDay')} />
        ) : (
          <div style={{ marginTop: 8 }}>
            {dayPosts.map((p) => (
              <div
                key={p.id}
                className="content-calendar-modal-item"
                onClick={() => p.id && navigate(`/content/posts/edit/${p.id}`)}
              >
                <div style={{ minWidth: 0, flex: 1 }}>
                  <div
                    style={{
                      fontSize: 14,
                      fontWeight: 500,
                      color: 'var(--ant-color-text)',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                      marginBottom: 6,
                    }}
                  >
                    {postTitle(p)}
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    {statusTag(p.status)}
                    {p.publishTime && (
                      <span
                        style={{
                          fontSize: 12,
                          color: 'var(--ant-color-text-secondary)',
                          fontVariantNumeric: 'tabular-nums',
                          display: 'inline-flex',
                          alignItems: 'center',
                          gap: 4,
                        }}
                      >
                        <ClockCircleOutlined />
                        {dayjs(p.publishTime).format('HH:mm')}
                      </span>
                    )}
                  </div>
                </div>
                <Button type="link" size="small" icon={<EditOutlined />}>
                  {t('editPost')}
                </Button>
              </div>
            ))}
          </div>
        )}
      </Modal>
    </ContentContainer>
  );
}
