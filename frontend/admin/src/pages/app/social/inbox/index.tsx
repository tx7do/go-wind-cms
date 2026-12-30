import { useMemo, useState } from 'react';
import {
  App,
  Badge,
  Button,
  Empty,
  Input,
  Segmented,
  Select,
  Spin,
  Tag,
} from 'antd';
import {
  CheckOutlined,
  ExportOutlined,
  MessageOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { useListSocialInbox, useMarkSocialInboxRead } from '@/api/hooks/social';
import { getPlatformColor, getPlatformLabel, platformOptions } from '../account/constants';

interface InboxItem {
  id?: string;
  readAt?: string;
  platform?: string;
  url?: string;
  type?: string;
  authorName?: string;
  authorHandle?: string;
  content?: string;
  occurredAt?: string;
}

const TYPE_LABEL_MAP: Record<string, { labelKey: string; color: string }> = {
  reply: { labelKey: 'inboxTypeReply', color: 'blue' },
  mention: { labelKey: 'inboxTypeMention', color: 'purple' },
};

/**
 * 社交收件箱：回拉平台侧的回复/提及（Bluesky/Mastodon/Telegram）。
 * 周期任务每 15 分钟自动回拉；条目可标记已读。
 */
const SocialInboxList = () => {
  const { t } = useTranslation('social');
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [filter, setFilter] = useState<'all' | 'unread'>('all');
  const [platformFilter, setPlatformFilter] = useState<string | undefined>();
  const [keyword, setKeyword] = useState('');

  const { data, isLoading, isFetching, refetch } = useListSocialInbox({
    unreadOnly: filter === 'unread',
    limit: 100,
  });

  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ['listSocialInbox'] });
  };

  const markRead = useMarkSocialInboxRead({
    onSuccess: () => {
      message.success(t('inboxMarkReadSuccess'));
      invalidate();
    },
    onError: (err: Error) => {
      console.error('Mark inbox item read failed:', err);
      message.error(err.message || t('inboxActionFailed'));
    },
  });

  const rawItems = useMemo(() => (data?.items ?? []) as InboxItem[], [data]);
  const unreadCount = Number(data?.unreadCount) || 0;

  const filteredItems = useMemo(() => {
    const kw = keyword.trim().toLowerCase();
    return rawItems.filter((item) => {
      if (platformFilter && item.platform !== platformFilter) return false;
      if (kw) {
        const hay = `${item.authorName ?? ''} ${item.authorHandle ?? ''} ${item.content ?? ''}`.toLowerCase();
        if (!hay.includes(kw)) return false;
      }
      return true;
    });
  }, [rawItems, platformFilter, keyword]);

  return (
    <ContentContainer scrollable>
      <div
        style={{
          display: 'flex',
          flexDirection: 'column',
          flex: 1,
          minHeight: 0,
          background: 'var(--ant-color-bg-container)',
          border: '1px solid var(--ant-color-border-secondary)',
          borderRadius: 10,
          overflow: 'hidden',
        }}
      >
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            flexWrap: 'wrap',
            gap: 12,
            padding: '14px 20px',
            borderBottom: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div style={{ display: 'flex', alignItems: 'center', gap: 14, flexWrap: 'wrap' }}>
            <span style={{ fontSize: 16, fontWeight: 600, color: 'var(--ant-color-text)' }}>
              {t('inboxTitle')}
            </span>
            <Segmented
              value={filter}
              onChange={(v) => setFilter(v as 'all' | 'unread')}
              options={[
                { label: t('inboxAll'), value: 'all' },
                {
                  label: (
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                      {t('inboxUnread')}
                      {unreadCount > 0 && (
                        <Badge
                          count={unreadCount}
                          size="small"
                          overflowCount={99}
                          style={{ boxShadow: 'none' }}
                        />
                      )}
                    </span>
                  ),
                  value: 'unread',
                },
              ]}
            />
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <Select
              allowClear
              placeholder={t('allPlatforms')}
              style={{ width: 140 }}
              value={platformFilter}
              onChange={setPlatformFilter}
              options={platformOptions(t)}
            />
            <Input
              allowClear
              prefix={<SearchOutlined style={{ color: 'var(--ant-color-text-quaternary)' }} />}
              placeholder={t('inboxSearchPlaceholder')}
              style={{ width: 220 }}
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
            />
            <Button
              icon={<ReloadOutlined />}
              loading={isFetching}
              onClick={() => void refetch()}
            >
              {t('refresh')}
            </Button>
          </div>
        </div>

        <div style={{ flex: 1, minHeight: 0, overflow: 'auto', padding: 16 }}>
          {isLoading ? (
            <div style={{ textAlign: 'center', padding: '64px 0' }}>
              <Spin />
            </div>
          ) : filteredItems.length === 0 ? (
            <div style={{ padding: '64px 0' }}>
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={
                  <span style={{ color: 'var(--ant-color-text-secondary)' }}>
                    {t('inboxEmpty')}
                  </span>
                }
              />
            </div>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              {filteredItems.map((item) => {
                const isUnread = !item.readAt;
                const rawMeta = TYPE_LABEL_MAP[item.type || ''];
                const typeMeta = rawMeta
                  ? { label: t(rawMeta.labelKey), color: rawMeta.color }
                  : { label: item.type || t('inboxTypeMessage'), color: 'default' };
                return (
                  <div
                    key={item.id}
                    style={{
                      display: 'flex',
                      alignItems: 'flex-start',
                      justifyContent: 'space-between',
                      gap: 16,
                      padding: '14px 16px',
                      borderRadius: 10,
                      border: '1px solid var(--ant-color-border-secondary)',
                      borderLeft: isUnread
                        ? '3px solid var(--ant-color-primary)'
                        : '1px solid var(--ant-color-border-secondary)',
                    }}
                  >
                    <div style={{ minWidth: 0, flex: 1 }}>
                      <div
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          flexWrap: 'wrap',
                          gap: 8,
                          marginBottom: 8,
                        }}
                      >
                        {isUnread && <Badge status="processing" />}
                        <Tag
                          color={getPlatformColor(item.platform ?? '')}
                          style={{ marginInlineEnd: 0 }}
                        >
                          {getPlatformLabel(t, item.platform ?? '')}
                        </Tag>
                        <Tag
                          color={typeMeta.color}
                          icon={<MessageOutlined />}
                          style={{ marginInlineEnd: 0 }}
                        >
                          {typeMeta.label}
                        </Tag>
                        <span
                          style={{
                            fontWeight: isUnread ? 600 : 500,
                            color: 'var(--ant-color-text)',
                            fontSize: 13,
                          }}
                        >
                          {item.authorName || item.authorHandle || '—'}
                        </span>
                        {item.authorHandle && item.authorName && (
                          <span
                            style={{
                              fontSize: 12,
                              color: 'var(--ant-color-text-tertiary)',
                              fontFamily:
                                'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                            }}
                          >
                            {item.authorHandle}
                          </span>
                        )}
                      </div>

                      <div
                        style={{
                          fontSize: 13,
                          lineHeight: 1.65,
                          color: isUnread
                            ? 'var(--ant-color-text)'
                            : 'var(--ant-color-text-secondary)',
                          whiteSpace: 'pre-wrap',
                          wordBreak: 'break-word',
                        }}
                      >
                        {item.content || '—'}
                      </div>

                      {item.occurredAt && (
                        <div
                          style={{
                            fontSize: 12,
                            color: 'var(--ant-color-text-tertiary)',
                            marginTop: 8,
                            fontVariantNumeric: 'tabular-nums',
                          }}
                        >
                          {dayjs(item.occurredAt).format('YYYY-MM-DD HH:mm')}
                        </div>
                      )}
                    </div>

                    <div
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: 6,
                        flexShrink: 0,
                      }}
                    >
                      {isUnread && (
                        <Button
                          size="small"
                          icon={<CheckOutlined />}
                          loading={markRead.isPending}
                          onClick={() => markRead.mutate({ id: item.id })}
                        >
                          {t('markRead')}
                        </Button>
                      )}
                      {item.url && (
                        <Button
                          size="small"
                          type="link"
                          icon={<ExportOutlined />}
                          href={item.url}
                          target="_blank"
                          rel="noreferrer"
                        >
                          {t('view')}
                        </Button>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>
    </ContentContainer>
  );
};

export default SocialInboxList;
