import { useEffect, useMemo, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormDateTimePicker,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Col, Row } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import AiGenerateButton from '@/components/common/AiGenerateButton';

import { fetchListPosts } from '@/api/hooks/post';
import { PaginationQuery } from '@/core';
import { fetchListMediaAssets } from '@/api/hooks/media-asset';
import {
  fetchListSocialAccounts,
  useCreateSocialDistribution,
  useUpdateSocialDistribution,
} from '@/api/hooks/social';
import type { socialservicev1_SocialDistribution } from '@/api/generated/admin/service/v1';
import { MAX_POST_CHARS, getPlatformLabel, supportedPlatformOptions } from './constants';

/** 支持配图的平台 */
const MEDIA_PLATFORMS = new Set([
  'PLATFORM_TELEGRAM',
  'PLATFORM_BLUESKY',
  'PLATFORM_MASTODON',
  'PLATFORM_WORDPRESS',
  'PLATFORM_WEIBO',
]);

interface SocialDistributionDrawerProps {
  open: boolean;
  data?: socialservicev1_SocialDistribution | null;
  prefill?: {
    postId?: number;
    postTitle?: string;
    overrideText?: string;
    publishTime?: string;
  };
  onClose: () => void;
  onSuccess: () => void;
}

const sectionCardStyle: React.CSSProperties = {
  padding: '14px 16px 2px',
  marginBottom: 14,
  borderRadius: 10,
  border: '1px solid var(--ant-color-border-secondary)',
};

const sectionTitleStyle: React.CSSProperties = {
  fontSize: 13,
  fontWeight: 600,
  color: 'var(--ant-color-text)',
  marginBottom: 12,
};

/**
 * 内容分发抽屉：选源帖（CMS 文章）+ 平台账号 + 覆盖文案 + 排期。
 */
const SocialDistributionDrawer: React.FC<SocialDistributionDrawerProps> = ({
  open,
  data,
  prefill,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('social');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [platform, setPlatform] = useState<string | undefined>();

  const isEdit = !!data?.id;
  const prefillPostId = prefill?.postId;
  const prefillPostTitle = prefill?.postTitle;
  const immutable =
    isEdit && ['STATUS_PUBLISHED', 'STATUS_PUBLISHING'].includes(data?.status ?? '');

  useEffect(() => {
    if (open) {
      const timer = setTimeout(() => {
        setPlatform(data?.platform);
        formRef.current?.setFieldsValue({
          platform: data?.platform,
          accountId: data?.accountId,
          postId: data?.postId,
          title: data?.title || '',
          mediaIds: data?.mediaIds || [],
          overrideText: data?.overrideText || prefill?.overrideText || '',
          publishTime: data?.publishTime
            ? dayjs(data.publishTime)
            : prefill?.publishTime
              ? dayjs(prefill.publishTime)
              : undefined,
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, data, prefill]);

  const accountOptions = useMemo(() => {
    return async () => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 100 },
        orderBy: ['-created_at'],
      });
      const resp = await fetchListSocialAccounts(query);
      const items = (resp.items || []).filter(
        (item: { isEnabled?: boolean }) => isEdit || item.isEnabled !== false,
      );
      const groups = new Map<string, { label: string; value: number; platform: string }[]>();
      items.forEach(
        (item: { id?: string | number; name?: string; handle?: string; platform?: string }) => {
          const plt = item.platform ?? '';
          const label = `${item.name ?? ''}（${item.handle || getPlatformLabel(t, plt)}）`;
          const list = groups.get(plt) || [];
          list.push({ label, value: Number(item.id), platform: plt });
          groups.set(plt, list);
        },
      );
      return Array.from(groups.entries()).map(([plt, opts]) => ({
        label: getPlatformLabel(t, plt),
        title: getPlatformLabel(t, plt),
        options: opts,
      }));
    };
  }, [isEdit, t]);

  const mediaOptions = useMemo(() => {
    return async (keywords?: string) => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 100 },
        formValues: keywords ? { filename: keywords } : null,
        orderBy: ['-created_at'],
      });
      const resp = await fetchListMediaAssets(query);
      return (resp.items || [])
        .filter((item: { mimeType?: string }) => (item.mimeType || '').startsWith('image/'))
        .map((item: { id?: string | number; filename?: string; title?: string }) => ({
          label: `${item.filename || item.title || `#${item.id}`}`,
          value: item.id,
        }));
    };
  }, []);

  const postOptions = useMemo(() => {
    return async (keywords?: string) => {
      const query = new PaginationQuery({
        paging: { page: 1, pageSize: 50 },
        formValues: keywords ? { title: keywords } : null,
        orderBy: ['-created_at'],
      });
      const resp = await fetchListPosts(query);
      const options = (resp.items || []).map(
        (item: { id?: string | number; code?: string; translations?: Array<{ title?: string }> }) => {
          const title = item.translations?.find((tr) => tr.title)?.title;
          return {
            label: `${title || item.code || `#${item.id}`}`,
            value: item.id,
          };
        },
      );
      if (
        prefillPostId &&
        !options.some((o: { value?: string | number }) => Number(o.value) === prefillPostId)
      ) {
        options.unshift({
          label: prefillPostTitle || `#${prefillPostId}`,
          value: prefillPostId,
        });
      }
      return options;
    };
  }, [prefillPostId, prefillPostTitle]);

  const createMutation = useCreateSocialDistribution({
    onSuccess: () => {
      message.success(t('createSuccessDist'));
      queryClient.invalidateQueries({ queryKey: ['listSocialDistributions'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailedDist'));
    },
  });

  const updateMutation = useUpdateSocialDistribution({
    onSuccess: () => {
      message.success(t('updateSuccessDist'));
      queryClient.invalidateQueries({ queryKey: ['listSocialDistributions'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailedDist'));
    },
  });

  const handleSubmit = async (values: Record<string, unknown>) => {
    try {
      setConfirmLoading(true);
      const publishTime = values.publishTime
        ? dayjs(values.publishTime as string | number | Date | dayjs.Dayjs).toISOString()
        : undefined;

      const mediaIdsVal = (values.mediaIds as string[] | undefined) ?? [];
      if (mediaIdsVal.length && !MEDIA_PLATFORMS.has(String(values.platform ?? ''))) {
        message.error(t('mediaUnsupported'));
        return false;
      }
      const mediaIds: string[] = mediaIdsVal;

      if (isEdit && data?.id) {
        const maskKeys: string[] = ['overrideText', 'publishTime'];
        const payload: Record<string, unknown> = {
          overrideText: values.overrideText,
          publishTime: publishTime ?? null,
        };
        if (platform === 'PLATFORM_DEVTO') {
          payload.title = values.title || null;
          maskKeys.push('title');
        }
        if (values.accountId && values.accountId !== data.accountId) {
          payload.accountId = values.accountId;
          maskKeys.push('accountId');
        }
        if (values.postId && values.postId !== data.postId) {
          payload.postId = values.postId;
          maskKeys.push('postId');
        }
        if (MEDIA_PLATFORMS.has(platform || '')) {
          payload.mediaIds = mediaIds;
          maskKeys.push('mediaIds');
        }
        await updateMutation.mutateAsync({ id: String(data.id), values: payload, maskKeys });
      } else {
        await createMutation.mutateAsync({
          data: {
            platform: values.platform,
            accountId: values.accountId,
            postId: values.postId,
            title: values.title,
            mediaIds,
            overrideText: values.overrideText,
            status: 'STATUS_SCHEDULED',
            publishTime,
          } as Parameters<typeof createMutation.mutateAsync>[0]['data'],
        });
      }
      return true;
    } catch (error) {
      console.error('save social distribution failed:', error);
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={isEdit ? t('editDistribution') : t('createDistribution')}
      open={open}
      onOpenChange={(visible) => {
        if (!visible) {
          formRef.current?.resetFields();
          onClose();
        }
      }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
          disabled: immutable,
        },
        resetButtonProps: { onClick: onClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'right', width: 620 }}
    >
      <div style={sectionCardStyle}>
        <div style={sectionTitleStyle}>{t('sectionTarget')}</div>
        <Row gutter={12}>
          <Col span={14}>
            <ProFormSelect
              name="accountId"
              label={t('socialAccount')}
              placeholder={t('socialAccountPlaceholder')}
              rules={[{ required: true, message: t('requiredSocialAccount') }]}
              tooltip={t('helpSocialAccount')}
              request={() => accountOptions()}
              disabled={isEdit}
              fieldProps={{
                showSearch: true,
                optionFilterProp: 'label',
                onChange: (
                  _: unknown,
                  option?: { platform?: string } | { platform?: string }[],
                ) => {
                  const picked = Array.isArray(option) ? option[0] : option;
                  const plt = picked?.platform;
                  if (!plt || plt === platform) return;
                  setPlatform(plt);
                  formRef.current?.setFieldValue('platform', plt);
                  if (!MEDIA_PLATFORMS.has(plt)) {
                    formRef.current?.setFieldValue('mediaIds', undefined);
                  }
                  if (plt !== 'PLATFORM_DEVTO') {
                    formRef.current?.setFieldValue('title', undefined);
                  }
                },
              }}
            />
          </Col>
          <Col span={10}>
            <ProFormSelect
              name="platform"
              label={t('platform')}
              placeholder={t('platformDerivedPlaceholder')}
              tooltip={t('helpPlatformDerived')}
              options={supportedPlatformOptions(t)}
              disabled
            />
          </Col>
        </Row>

        <ProFormSelect
          name="postId"
          label={t('sourcePost')}
          placeholder={t('sourcePostPlaceholder')}
          tooltip={t('helpSourcePost')}
          request={() => postOptions()}
          fieldProps={{ showSearch: true, optionFilterProp: 'label', allowClear: true }}
        />
      </div>

      <div style={sectionCardStyle}>
        <div style={sectionTitleStyle}>{t('sectionContent')}</div>
        {platform === 'PLATFORM_DEVTO' && (
          <ProFormText
            name="title"
            label={t('title')}
            placeholder={t('titlePlaceholder')}
            rules={[{ required: true, message: t('requiredTitle') }]}
            fieldProps={{ allowClear: true, maxLength: 128, showCount: true }}
          />
        )}

        {MEDIA_PLATFORMS.has(platform || '') && (
          <ProFormSelect
            name="mediaIds"
            label={t('mediaIds')}
            placeholder={t('mediaIdsPlaceholder')}
            tooltip={t('helpMediaIds')}
            request={() => mediaOptions()}
            fieldProps={{
              mode: 'multiple',
              showSearch: true,
              optionFilterProp: 'label',
              allowClear: true,
              maxCount: 4,
            }}
          />
        )}

        <ProFormTextArea
          name="overrideText"
          label={
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8 }}>
              {t('overrideText')}
              <AiGenerateButton
                scene="SOCIAL_POST"
                context={platform ? `${t('platform')}：${t(`platformMap.${platform}`)}` : undefined}
                defaultTopic={data?.postTitle || undefined}
                onGenerate={(content: string) =>
                  formRef.current?.setFieldValue('overrideText', content)
                }
              />
            </span>
          }
          placeholder={t('overrideTextPlaceholder')}
          rules={[{ required: true, message: t('requiredOverrideText') }]}
          extra={t('helpOverrideText', { max: MAX_POST_CHARS })}
          fieldProps={{
            rows: 5,
            showCount: true,
            maxLength: MAX_POST_CHARS,
            allowClear: true,
          }}
        />
      </div>

      <div style={sectionCardStyle}>
        <div style={sectionTitleStyle}>{t('sectionSchedule')}</div>
        <ProFormDateTimePicker
          name="publishTime"
          label={t('publishTime')}
          placeholder={t('publishTimePlaceholder')}
          extra={t('helpPublishTime')}
          fieldProps={{
            style: { width: '100%' },
            showTime: { format: 'HH:mm' },
            format: 'YYYY-MM-DD HH:mm',
          }}
          disabled={immutable}
        />
      </div>
    </DrawerForm>
  );
};

export default SocialDistributionDrawer;
