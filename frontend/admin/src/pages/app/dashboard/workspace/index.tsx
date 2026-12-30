import { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Avatar,
  Badge,
  Button,
  Card,
  Col,
  Empty,
  List,
  Row,
  Skeleton,
  Space,
  Tag,
  Typography,
} from 'antd';
import {
  BarChartOutlined,
  ClockCircleOutlined,
  CommentOutlined,
  DesktopOutlined,
  FileSearchOutlined,
  FileTextOutlined,
  LaptopOutlined,
  MailOutlined,
  PictureOutlined,
  PlusOutlined,
  RightOutlined,
  TeamOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { PaginationQuery } from '@/core';
import { useI18n } from '@/core/i18n';
import { useUserStore } from '@/stores/user';
import { useAuthStore } from '@/stores/auth';
import { usePreferencesStore } from '@/core/preferences/store';
import { fetchListUserInbox } from '@/api/hooks/internal-message';
import { useListMyOnlineSessions } from '@/api/hooks/online-session';
import { useGetDashboardOverview } from '@/api/hooks/dashboard';
import { formatDateTime } from '@/utils/date';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';

const { Text, Title } = Typography;

function toNum(v: number | string | undefined): number {
  return Number(v ?? 0);
}

/**
 * 快捷入口：取 CMS 高频叶子路由，label 复用 routes 命名空间的既有菜单文案。
 * 每个入口配独立语义色圆角图标徽章，增强扫视辨识度。
 */
const QUICK_LINKS = [
  { path: '/content/posts', labelKey: 'content-posts', icon: <FileTextOutlined />, tone: '#3b82f6' },
  { path: '/media/media-assets', labelKey: 'media-assets', icon: <PictureOutlined />, tone: '#f59e0b' },
  { path: '/engagement/comments', labelKey: 'comments', icon: <CommentOutlined />, tone: '#8b5cf6' },
  { path: '/internal-message/inbox', labelKey: 'inbox', icon: <MailOutlined />, tone: '#0ea5e9' },
  { path: '/opm/users', labelKey: 'users', icon: <UserOutlined />, tone: '#10b981' },
  { path: '/permission/roles', labelKey: 'roles', icon: <TeamOutlined />, tone: '#ec4899' },
  { path: '/system/tasks', labelKey: 'tasks', icon: <ClockCircleOutlined />, tone: '#14b8a6' },
  { path: '/log/login-audit-log', labelKey: 'login-audit-log', icon: <FileSearchOutlined />, tone: '#64748b' },
];

/** 按本地时段返回问候语 key（与 en/zh 各四条文案一一对应） */
const greetingKeyByHour = (hour: number) => {
  if (hour < 6) return 'workspace.greeting.night';
  if (hour < 12) return 'workspace.greeting.morning';
  if (hour < 18) return 'workspace.greeting.afternoon';
  return 'workspace.greeting.evening';
};

/**
 * 工作台：个人效率与操作入口聚合页。
 * 布局：顶部品牌感 Hero 横幅（问候 + 待办数字 + 主行动按钮）+ 非对称双栏
 *（左：快捷入口 4×2 图标卡 + 我的站内信；右：内容概况 2×2 + 我的活跃会话）。
 */
const Workspace = () => {
  const { t } = useI18n('dashboard');
  const { t: tRoutes } = useI18n('routes');
  const navigate = useNavigate();

  const userInfo = useUserStore((s) => s.userInfo);
  const locale = usePreferencesStore((s) => s.preferences.app.locale);
  const themeMode = usePreferencesStore((s) => s.preferences.theme.mode);

  const isDark = useMemo(() => {
    if (themeMode === 'auto') {
      return (
        typeof window !== 'undefined' &&
        window.matchMedia('(prefers-color-scheme: dark)').matches
      );
    }
    return themeMode === 'dark';
  }, [themeMode]);

  const greetingKey = useMemo(() => greetingKeyByHour(new Date().getHours()), []);
  const displayName = userInfo?.nickname || userInfo?.username || '';
  const greetingText = displayName
    ? t(`${greetingKey}With`, { name: displayName })
    : t(greetingKey);
  const avatarInitial = displayName ? displayName.slice(0, 1).toUpperCase() : undefined;

  const todayText = useMemo(() => {
    const date = new Intl.DateTimeFormat(locale, {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      weekday: 'long',
    }).format(new Date());
    return t('workspace.today', { date });
  }, [locale, t]);

  // 概览计数（与分析页共用缓存，零额外开销）
  const overviewQuery = useGetDashboardOverview();
  const o = overviewQuery.data;

  // 站内信未读数与最近消息
  const { data: inboxUnread } = useQuery({
    queryKey: ['inboxPreview', userInfo?.id],
    queryFn: async () => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 1 },
        // recipient_user_id 必传：不传会查到同租户其他用户的收件记录
        formValues: { recipient_user_id: String(userInfo?.id), status: 'RECEIVED' },
      });
      return fetchListUserInbox(query);
    },
    enabled: Boolean(userInfo?.id),
  });

  const inboxRecentQuery = useQuery({
    queryKey: ['inboxPreviewList', userInfo?.id],
    queryFn: async () => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 6 },
        formValues: { recipient_user_id: String(userInfo?.id) },
      });
      return fetchListUserInbox(query);
    },
    enabled: Boolean(userInfo?.id),
  });

  // 我的活跃会话：从 access token 解析当前 jti 用于标记“当前设备”
  const accessToken = useAuthStore((s) => s.accessToken);
  const currentJti = useMemo(() => {
    try {
      const payload = JSON.parse(
        atob((accessToken ?? '').split('.')[1].replace(/-/g, '+').replace(/_/g, '/')),
      );
      return typeof payload.jti === 'string' ? payload.jti : undefined;
    } catch {
      // 本地 best-effort 解析：token 为空或格式异常时仅不标记当前设备
      return undefined;
    }
  }, [accessToken]);
  const sessionsQuery = useListMyOnlineSessions(currentJti, userInfo?.id);

  const unreadCount = Number(inboxUnread?.total ?? 0);
  const inboxItems = inboxRecentQuery.data?.items ?? [];
  const sessions = sessionsQuery.data?.items ?? [];

  const pendingItems = [
    {
      count: toNum(o?.pendingCommentCount),
      label: t('workspace.pendingSummary.pendingComments'),
      path: '/engagement/comments',
      warn: true,
    },
    {
      count: toNum(o?.draftPostCount),
      label: t('workspace.pendingSummary.draftPosts'),
      path: '/content/posts',
      warn: false,
    },
    {
      count: toNum(o?.scheduledPostCount),
      label: t('workspace.pendingSummary.scheduledPosts'),
      path: '/content/posts',
      warn: false,
    },
  ];

  const snapshotItems = [
    {
      label: t('workspace.contentPulse.published'),
      path: '/content/posts',
      tone: '#10b981',
      value: toNum(o?.publishedPostCount),
    },
    {
      label: t('workspace.contentPulse.drafts'),
      path: '/content/posts',
      tone: '#3b82f6',
      value: toNum(o?.draftPostCount),
    },
    {
      label: t('workspace.contentPulse.comments'),
      path: '/engagement/comments',
      tone: '#f59e0b',
      value: toNum(o?.pendingCommentCount),
    },
    {
      label: t('workspace.contentPulse.media'),
      path: '/media/media-assets',
      tone: '#8b5cf6',
      value: toNum(o?.mediaAssetCount),
    },
  ];

  return (
    <ContentContainer heightMode="auto" scrollable padding="16px">
      {/* 顶部 Hero 欢迎横幅 */}
      <Card
        styles={{
          body: {
            padding: '22px 24px',
          },
        }}
        style={{
          background: isDark
            ? 'linear-gradient(125deg, color-mix(in srgb, var(--ant-color-primary) 16%, #111827) 0%, #111827 65%)'
            : 'linear-gradient(125deg, color-mix(in srgb, var(--ant-color-primary) 9%, #ffffff) 0%, #ffffff 68%)',
          overflow: 'hidden',
        }}
      >
        <div
          style={{
            alignItems: 'center',
            display: 'flex',
            flexWrap: 'wrap',
            gap: 20,
            justifyContent: 'space-between',
          }}
        >
          {/* 左侧：头像 + 问候 + 日期 */}
          <div style={{ alignItems: 'center', display: 'flex', gap: 16, minWidth: 240 }}>
            <Avatar
              size={56}
              src={userInfo?.avatar}
              style={{
                background: 'linear-gradient(135deg, var(--ant-color-primary), #60a5fa)',
                flexShrink: 0,
                fontSize: 22,
                fontWeight: 600,
              }}
            >
              {avatarInitial || <UserOutlined />}
            </Avatar>
            <div style={{ minWidth: 0 }}>
              <Title level={4} style={{ margin: 0, lineHeight: 1.35 }}>
                {greetingText}
              </Title>
              <Text type="secondary" style={{ fontSize: 13 }}>
                {todayText}
              </Text>
            </div>
          </div>

          {/* 右侧：待办速览 + 主行动按钮 */}
          <div
            style={{
              alignItems: 'center',
              display: 'flex',
              flexWrap: 'wrap',
              gap: 24,
            }}
          >
            <div style={{ alignItems: 'center', display: 'flex', gap: 20 }}>
              {pendingItems.map((item) => (
                <div
                  key={item.label}
                  role="button"
                  tabIndex={0}
                  onClick={() => navigate(item.path)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') navigate(item.path);
                  }}
                  style={{
                    cursor: 'pointer',
                    minWidth: 56,
                    textAlign: 'center',
                  }}
                >
                  <div
                    style={{
                      color:
                        item.warn && item.count > 0
                          ? 'var(--ant-color-warning)'
                          : 'var(--ant-color-text)',
                      fontSize: 22,
                      fontVariantNumeric: 'tabular-nums',
                      fontWeight: 600,
                      lineHeight: 1.25,
                    }}
                  >
                    {overviewQuery.isLoading ? '—' : item.count.toLocaleString()}
                  </div>
                  <div
                    style={{
                      color: 'var(--ant-color-text-secondary)',
                      fontSize: 12,
                      marginTop: 2,
                      whiteSpace: 'nowrap',
                    }}
                  >
                    {item.label}
                  </div>
                </div>
              ))}
            </div>

            <Space size={8}>
              <Button
                icon={<PlusOutlined />}
                onClick={() => navigate('/content/posts/create')}
                type="primary"
              >
                {t('workspace.actions.newPost')}
              </Button>
              <Button
                icon={<BarChartOutlined />}
                onClick={() => navigate('/dashboard/analytics')}
              >
                {t('workspace.actions.viewAnalytics')}
              </Button>
            </Space>
          </div>
        </div>
      </Card>

      {/* 第一行：快捷入口 + 内容概况（等高齐平） */}
      <Row gutter={[16, 16]} align="stretch" style={{ marginTop: 16 }}>
        <Col xs={24} lg={16}>
          <Card
            title={
              <div style={{ alignItems: 'baseline', display: 'flex', gap: 8 }}>
                <span>{t('workspace.quickAccess.title')}</span>
                <Text type="secondary" style={{ fontSize: 12, fontWeight: 400 }}>
                  {t('workspace.quickAccess.subtitle')}
                </Text>
              </div>
            }
            style={{ display: 'flex', flexDirection: 'column', height: '100%' }}
            styles={{
              body: {
                display: 'flex',
                flex: 1,
                flexDirection: 'column',
                justifyContent: 'center',
                padding: '16px 20px',
              },
            }}
          >
            <Row gutter={[12, 12]}>
              {QUICK_LINKS.map((link) => (
                <Col xs={12} sm={8} md={6} key={link.path}>
                  <div
                    role="button"
                    tabIndex={0}
                    onClick={() => navigate(link.path)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') navigate(link.path);
                    }}
                    style={{
                      alignItems: 'center',
                      background: 'var(--ant-color-fill-quaternary)',
                      border: '1px solid transparent',
                      borderRadius: 12,
                      cursor: 'pointer',
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 10,
                      justifyContent: 'center',
                      padding: '16px 12px',
                      textAlign: 'center',
                      transition: 'all 0.18s ease',
                    }}
                    onMouseEnter={(e) => {
                      e.currentTarget.style.borderColor = `color-mix(in srgb, ${link.tone} 45%, transparent)`;
                      e.currentTarget.style.background = `color-mix(in srgb, ${link.tone} 7%, var(--ant-color-bg-container))`;
                      e.currentTarget.style.transform = 'translateY(-1px)';
                    }}
                    onMouseLeave={(e) => {
                      e.currentTarget.style.borderColor = 'transparent';
                      e.currentTarget.style.background = 'var(--ant-color-fill-quaternary)';
                      e.currentTarget.style.transform = 'translateY(0)';
                    }}
                  >
                    <span
                      style={{
                        alignItems: 'center',
                        background: `color-mix(in srgb, ${link.tone} 14%, transparent)`,
                        borderRadius: 10,
                        color: link.tone,
                        display: 'inline-flex',
                        fontSize: 18,
                        height: 40,
                        justifyContent: 'center',
                        width: 40,
                      }}
                    >
                      {link.icon}
                    </span>
                    <Text
                      style={{
                        fontSize: 13,
                        fontWeight: 500,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        width: '100%',
                      }}
                    >
                      {tRoutes(link.labelKey)}
                    </Text>
                  </div>
                </Col>
              ))}
            </Row>
          </Card>
        </Col>

        <Col xs={24} lg={8}>
          <Card
            title={t('workspace.contentPulse.title')}
            style={{ display: 'flex', flexDirection: 'column', height: '100%' }}
            styles={{
              body: {
                display: 'flex',
                flex: 1,
                flexDirection: 'column',
                justifyContent: 'center',
                padding: '16px 20px',
              },
            }}
          >
            {overviewQuery.isLoading ? (
              <Skeleton active paragraph={{ rows: 2 }} title={false} />
            ) : (
              <Row gutter={[12, 12]}>
                {snapshotItems.map((item) => (
                  <Col span={12} key={item.label}>
                    <div
                      role="button"
                      tabIndex={0}
                      onClick={() => navigate(item.path)}
                      onKeyDown={(e) => {
                        if (e.key === 'Enter') navigate(item.path);
                      }}
                      style={{
                        background: 'var(--ant-color-fill-quaternary)',
                        borderRadius: 10,
                        cursor: 'pointer',
                        padding: '18px 16px',
                        transition: 'background 0.15s',
                      }}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.background = 'var(--ant-color-fill-tertiary)';
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.background = 'var(--ant-color-fill-quaternary)';
                      }}
                    >
                      <div
                        style={{
                          alignItems: 'center',
                          color: 'var(--ant-color-text-secondary)',
                          display: 'flex',
                          fontSize: 12,
                          gap: 6,
                        }}
                      >
                        <span
                          style={{
                            background: item.tone,
                            borderRadius: '50%',
                            display: 'inline-block',
                            height: 6,
                            width: 6,
                          }}
                        />
                        <span>{item.label}</span>
                      </div>
                      <div
                        style={{
                          fontSize: 24,
                          fontVariantNumeric: 'tabular-nums',
                          fontWeight: 600,
                          lineHeight: 1.35,
                          marginTop: 6,
                        }}
                      >
                        {item.value.toLocaleString()}
                      </div>
                    </div>
                  </Col>
                ))}
              </Row>
            )}
          </Card>
        </Col>
      </Row>

      {/* 第二行：我的站内信 + 我的活跃会话（等高齐平） */}
      <Row gutter={[16, 16]} align="stretch" style={{ marginTop: 16 }}>
        <Col xs={24} lg={16}>
          <Card
            title={
              <Space size={8}>
                <span>{t('workspace.myMessages.title')}</span>
                {unreadCount > 0 && (
                  <Badge count={unreadCount} overflowCount={99} size="small" />
                )}
              </Space>
            }
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPosition="end"
                onClick={() => navigate('/internal-message/inbox')}
              >
                {t('workspace.myMessages.viewAll')}
              </Button>
            }
            style={{ height: '100%' }}
            styles={{ body: { padding: '8px 20px 16px' } }}
          >
            {inboxRecentQuery.isLoading ? (
              <Skeleton
                active
                paragraph={{ rows: 3 }}
                title={false}
                style={{ padding: '12px 0' }}
              />
            ) : inboxRecentQuery.isError ? (
              <Empty description={inboxRecentQuery.error.message} />
            ) : (
              <List
                size="small"
                dataSource={inboxItems}
                locale={{
                  emptyText: (
                    <Empty
                      image={Empty.PRESENTED_IMAGE_SIMPLE}
                      description={t('workspace.myMessages.empty')}
                    />
                  ),
                }}
                renderItem={(item) => {
                  const unread = item.status === 'RECEIVED';
                  return (
                    <List.Item
                      style={{
                        borderRadius: 8,
                        cursor: 'pointer',
                        gap: 10,
                        padding: '10px 8px',
                        transition: 'background 0.15s',
                      }}
                      onClick={() => navigate('/internal-message/inbox')}
                      onMouseEnter={(e) => {
                        e.currentTarget.style.background = 'var(--ant-color-fill-quaternary)';
                      }}
                      onMouseLeave={(e) => {
                        e.currentTarget.style.background = 'transparent';
                      }}
                    >
                      <span
                        style={{
                          background: unread
                            ? 'var(--ant-color-primary)'
                            : 'var(--ant-color-border)',
                          borderRadius: '50%',
                          flexShrink: 0,
                          height: 6,
                          width: 6,
                        }}
                      />
                      <span
                        style={{
                          flex: 1,
                          fontSize: 13,
                          fontWeight: unread ? 600 : 400,
                          minWidth: 0,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {item.title || '-'}
                      </span>
                      <Text
                        type="secondary"
                        style={{
                          flexShrink: 0,
                          fontSize: 12,
                          fontVariantNumeric: 'tabular-nums',
                        }}
                      >
                        {formatDateTime(item.createdAt)}
                      </Text>
                    </List.Item>
                  );
                }}
              />
            )}
          </Card>
        </Col>

        <Col xs={24} lg={8}>
          <Card
            title={
              <Space size={8}>
                <span>{t('workspace.mySessions.title')}</span>
                {sessions.length > 0 && (
                  <Tag
                    color="blue"
                    style={{ borderRadius: 999, fontWeight: 400, marginInlineEnd: 0 }}
                  >
                    {t('workspace.mySessions.count', { count: sessions.length })}
                  </Tag>
                )}
              </Space>
            }
            extra={
              <Button
                type="link"
                size="small"
                icon={<RightOutlined />}
                iconPosition="end"
                onClick={() => navigate('/system/online-sessions')}
              >
                {t('workspace.mySessions.manage')}
              </Button>
            }
            style={{ height: '100%' }}
            styles={{ body: { padding: '8px 20px 16px' } }}
          >
            {sessionsQuery.isLoading ? (
              <Skeleton
                active
                paragraph={{ rows: 3 }}
                title={false}
                style={{ padding: '12px 0' }}
              />
            ) : sessionsQuery.isError ? (
              <Empty description={sessionsQuery.error.message} />
            ) : (
              <List
                size="small"
                dataSource={sessions}
                locale={{
                  emptyText: (
                    <Empty
                      image={Empty.PRESENTED_IMAGE_SIMPLE}
                      description={t('workspace.mySessions.empty')}
                    />
                  ),
                }}
                renderItem={(item) => {
                  const isApp = item.clientType === 'app';
                  return (
                    <List.Item style={{ gap: 10, padding: '10px 4px' }}>
                      <span
                        style={{
                          alignItems: 'center',
                          background: isApp
                            ? 'color-mix(in srgb, #8b5cf6 14%, transparent)'
                            : 'color-mix(in srgb, #3b82f6 14%, transparent)',
                          borderRadius: 8,
                          color: isApp ? '#8b5cf6' : '#3b82f6',
                          display: 'inline-flex',
                          flexShrink: 0,
                          fontSize: 15,
                          height: 32,
                          justifyContent: 'center',
                          width: 32,
                        }}
                      >
                        {isApp ? <LaptopOutlined /> : <DesktopOutlined />}
                      </span>
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <div style={{ alignItems: 'center', display: 'flex', gap: 6 }}>
                          <Text style={{ fontSize: 13, fontWeight: 500 }}>
                            {isApp
                              ? t('workspace.mySessions.clientApp')
                              : t('workspace.mySessions.clientAdmin')}
                          </Text>
                          {item.current && (
                            <Tag
                              color="success"
                              style={{
                                borderRadius: 999,
                                fontSize: 11,
                                lineHeight: '16px',
                                marginInlineEnd: 0,
                                paddingInline: 6,
                              }}
                            >
                              {t('workspace.mySessions.current')}
                            </Tag>
                          )}
                        </div>
                        <Text
                          type="secondary"
                          style={{ fontSize: 12, fontVariantNumeric: 'tabular-nums' }}
                        >
                          {item.ipAddress || '-'} · {formatDateTime(item.loginAt)}
                        </Text>
                      </div>
                    </List.Item>
                  );
                }}
              />
            )}
          </Card>
        </Col>
      </Row>
    </ContentContainer>
  );
};

export default Workspace;
