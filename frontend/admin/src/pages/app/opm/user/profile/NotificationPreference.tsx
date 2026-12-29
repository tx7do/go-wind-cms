import { useCallback, useState } from 'react';
import { Button, Checkbox, DatePicker, Spin, Switch, Tag, App } from 'antd';
import { BellOutlined, ClockCircleOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/api/client';
import dayjs, { type Dayjs } from 'dayjs';

/**
 * 个人中心「通知偏好」：实时推送静音时段 + 站内信分类退订（仅全员广播）。
 *
 * 后端语义（通知域）：
 *  - 静音时段只抑制 SSE 实时推送（角标即时性），收件行照常落库，
 *    用户打开收件中心仍能看到全部消息；
 *  - 分类退订只约束全员广播，点对点定向发送不受影响。
 *  - 全链 fail-open：偏好读不到 = 不静音。
 * 验证码等事务性出站邮件不经偏好层，不受本页任何配置影响。
 */

const minutesToDayjs = (minutes: number) => dayjs().startOf('day').add(minutes, 'minute');

const dayjsToMinutes = (value: Dayjs | undefined): number | undefined => {
  if (!value?.isValid?.()) return undefined;
  return value.hour() * 60 + value.minute();
};

// 从未知错误对象取本地化 message（request-client 拦截器已把 reason 译文写进 message）
const errMessage = (error: unknown, fallback: string): string => {
  if (error && typeof error === 'object' && 'message' in error) {
    const m = (error as { message?: unknown }).message;
    if (typeof m === 'string' && m) return m;
  }
  return fallback;
};

const NotificationPreference = () => {
  const prefQuery = useQuery({
    queryKey: ['myNotificationPreference'],
    queryFn: () => apiClient.notificationPreferenceService.GetMyNotificationPreference({}),
  });
  const categoriesQuery = useQuery({
    queryKey: ['myNotifiableCategories'],
    queryFn: () => apiClient.notificationPreferenceService.ListMyNotificationCategories({}),
  });

  if (prefQuery.isPending) {
    return <Spin className="my-12 block" />;
  }

  // 数据就绪后才挂表单：initial values 一次给定，改动都在表单内部状态，
  // 保存成功靠 key 重挂以服务端返回为准（避免 effect 里同步 setState 的级联渲染）。
  const pref = prefQuery.data;
  return (
    <QuietHoursForm
      key={pref?.updatedAt ?? 'default'}
      initialEnabled={!!pref?.quietEnabled}
      initialRange={[
        minutesToDayjs(pref?.quietStartMinute ?? 1320),
        minutesToDayjs(pref?.quietEndMinute ?? 480),
      ]}
      initialMutedCategoryIds={pref?.mutedCategoryIds ?? []}
      categoryOptions={(categoriesQuery.data?.items ?? []).map((c) => ({
        label: c.name ?? '',
        value: c.id ?? '',
      }))}
      onSaved={() => prefQuery.refetch()}
    />
  );
};

type QuietHoursFormProps = {
  initialEnabled: boolean;
  initialRange: [Dayjs | undefined, Dayjs | undefined];
  initialMutedCategoryIds: string[];
  categoryOptions: { label: string; value: string }[];
  onSaved: () => void;
};

const QuietHoursForm = ({
  initialEnabled,
  initialRange,
  initialMutedCategoryIds,
  categoryOptions,
  onSaved,
}: QuietHoursFormProps) => {
  const { t } = useTranslation('profile');
  const { message } = App.useApp();
  const [saving, setSaving] = useState(false);
  const [quietEnabled, setQuietEnabled] = useState<boolean>(initialEnabled);
  const [quietRange, setQuietRange] = useState<[Dayjs | undefined, Dayjs | undefined]>(initialRange);
  const [mutedCategoryIds, setMutedCategoryIds] = useState<string[]>(initialMutedCategoryIds);

  const handleSave = useCallback(async () => {
    const startMinute = dayjsToMinutes(quietRange[0]);
    const endMinute = dayjsToMinutes(quietRange[1]);
    if (quietEnabled && (startMinute === undefined || endMinute === undefined)) {
      message.warning(t('notification.quietTimeRequired'));
      return;
    }
    if (quietEnabled && startMinute === endMinute) {
      message.warning(t('notification.quietZeroWidth'));
      return;
    }

    setSaving(true);
    try {
      const saved = await apiClient.notificationPreferenceService.UpdateMyNotificationPreference({
        quietEnabled,
        quietStartMinute: startMinute,
        quietEndMinute: endMinute,
        mutedCategoryIds,
      });
      message.success(t('notification.saveSuccess'));
      // 以服务端返回为准刷新（重挂表单），而不是本地假设
      if (saved) {
        onSaved();
      }
    } catch (error) {
      console.error('save notification preference failed', error);
      message.error(errMessage(error, t('notification.saveFailed')));
    } finally {
      setSaving(false);
    }
  }, [quietEnabled, quietRange, mutedCategoryIds, message, t, onSaved]);

  const allCategoryIds = categoryOptions.map((c) => c.value);

  return (
    <div className="max-w-[760px] space-y-4">
      {/* 卡片 1：静音时段 */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex items-start justify-between gap-4">
          <div className="flex items-start gap-3">
            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-blue-500/10 text-blue-600 dark:bg-blue-500/15 dark:text-blue-400">
              <ClockCircleOutlined />
            </div>
            <div>
              <div className="text-sm font-semibold text-slate-900 dark:text-slate-100">
                {t('notification.quietTitle')}
              </div>
              <div className="mt-1 text-xs leading-relaxed text-slate-500 dark:text-slate-400">
                {t('notification.quietDesc')}
              </div>
            </div>
          </div>
          <div className="flex shrink-0 items-center gap-2">
            <Switch
              checked={quietEnabled}
              onChange={(checked) => setQuietEnabled(checked)}
              checkedChildren={t('notification.on')}
              unCheckedChildren={t('notification.off')}
            />
            <span className="text-xs text-slate-500 dark:text-slate-400">
              {t('notification.quietEnable')}
            </span>
          </div>
        </div>

        {quietEnabled && (
          <div className="mt-4 flex flex-wrap items-center gap-3 border-t border-slate-200 pt-4 dark:border-[#243247]">
            <span className="text-xs text-slate-500 dark:text-slate-400">
              {t('notification.quietTimeRange')}
            </span>
            {/* antd6 的 TimePicker.RangePicker 类型面已移除，时间范围走 DatePicker.RangePicker + picker="time" */}
            <DatePicker.RangePicker
              picker="time"
              value={quietRange}
              onChange={(values) => setQuietRange([values?.[0] ?? undefined, values?.[1] ?? undefined])}
              format="HH:mm"
              minuteStep={5}
              allowClear={false}
              className="w-[260px] font-mono tabular-nums"
            />
          </div>
        )}
      </div>

      {/* 卡片 2：分类退订（网格勾选卡片 + 全选/清空） */}
      <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 pb-3 dark:border-[#243247]">
          <div className="flex items-center gap-2">
            <BellOutlined className="text-slate-500 dark:text-slate-400" />
            <span className="text-sm font-semibold text-slate-900 dark:text-slate-100">
              {t('notification.muteTitle')}
            </span>
            <Tag color="blue" className="!m-0 !rounded-full font-mono text-[11px]">
              {mutedCategoryIds.length}/{allCategoryIds.length}
            </Tag>
          </div>
          {categoryOptions.length > 0 && (
            <div className="flex items-center gap-1">
              <Button
                type="link"
                size="small"
                className="!h-auto !px-1.5 !py-0 !text-xs"
                onClick={() => setMutedCategoryIds(allCategoryIds)}
              >
                {t('notification.selectAll')}
              </Button>
              <Button
                type="link"
                size="small"
                className="!h-auto !px-1.5 !py-0 !text-xs"
                onClick={() => setMutedCategoryIds([])}
              >
                {t('notification.clearAll')}
              </Button>
            </div>
          )}
        </div>

        <p className="mb-3 text-xs text-slate-500 dark:text-slate-400">
          {t('notification.muteDesc')}
        </p>

        {categoryOptions.length > 0 ? (
          <Checkbox.Group
            className="!grid w-full grid-cols-2 gap-2.5 sm:grid-cols-3 md:grid-cols-4"
            value={mutedCategoryIds}
            onChange={(values) => setMutedCategoryIds(values as string[])}
          >
            {categoryOptions.map((opt) => {
              const checked = mutedCategoryIds.includes(opt.value);
              return (
                <label
                  key={opt.value}
                  className={
                    'flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2.5 text-xs transition-colors ' +
                    (checked
                      ? 'border-blue-500/70 bg-blue-500/15 text-slate-900 dark:border-blue-400/70 dark:bg-blue-500/20 dark:text-white'
                      : 'border-slate-200 bg-white text-slate-700 hover:border-blue-400/60 dark:border-[#2c3d57] dark:bg-[#0d1424] dark:text-slate-300 dark:hover:border-[#3f5578] dark:hover:bg-[#131d31]')
                  }
                >
                  <Checkbox value={opt.value} />
                  <span className="truncate font-medium">{opt.label}</span>
                </label>
              );
            })}
          </Checkbox.Group>
        ) : (
          <div className="py-4 text-center text-xs text-slate-400">
            {t('notification.noCategories')}
          </div>
        )}
      </div>

      {/* 底部操作栏 */}
      <div className="flex flex-wrap items-center justify-between gap-2 pt-1">
        <span className="text-xs text-slate-500 dark:text-slate-400">
          {t('notification.transactionalNote')}
        </span>
        <Button type="primary" onClick={handleSave} loading={saving}>
          {t('notification.save')}
        </Button>
      </div>
    </div>
  );
};

export default NotificationPreference;
