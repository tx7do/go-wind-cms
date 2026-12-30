import { useEffect, useRef, useState } from 'react';
import type { mediaservicev1_MediaAsset } from '@/api/generated/admin/service/v1';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Form, Image, Switch, Tag, Typography } from 'antd';
import { LockOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import {
  useCreateMediaAsset,
  useUpdateMediaAsset,
} from '@/api/hooks/media-asset';
import { formatBytes } from '@/utils';
import {
  assetTypeOptions,
  getAssetTypeColor,
  getAssetTypeLabel,
  getProcessingStatusColor,
  getProcessingStatusLabel,
} from './constants';
import { MediaAssetIcon } from './MediaAssetIcon';

const { Text } = Typography;

interface MediaAssetDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: mediaservicev1_MediaAsset | null;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 媒体资源编辑抽屉组件（媒体文件由上传入口创建，此抽屉仅编辑元数据）
 */
const MediaAssetDrawer: React.FC<MediaAssetDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('media-asset');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 编辑模式下设置表单值（destroyOnHidden 时需延迟赋值）
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const timer = setTimeout(() => {
        formRef.current?.setFieldsValue({
          filename: data.filename || '',
          type: data.type,
          title: data.title || '',
          caption: data.caption || '',
          altText: data.altText || '',
          isPrivate: data.isPrivate ?? false,
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, mode, data]);

  // 创建 mutation
  const createMutation = useCreateMediaAsset({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listMediaAssets'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdateMediaAsset({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listMediaAssets'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: Record<string, unknown>) => {
    try {
      setConfirmLoading(true);
      const payload: Record<string, unknown> = {
        filename: values.filename,
        type: values.type,
        title: values.title,
        caption: values.caption,
        altText: values.altText,
        isPrivate: values.isPrivate ?? false,
      };

      if (mode === 'edit' && data?.id) {
        // filename 是身份字段：进 data 但不进 updateMask（对齐 vben 侧）
        await updateMutation.mutateAsync({
          id: data.id,
          values: payload as unknown as mediaservicev1_MediaAsset,
          maskKeys: Object.keys(payload).filter((k) => k !== 'filename'),
        });
      } else {
        await createMutation.mutateAsync({
          data: payload as unknown as mediaservicev1_MediaAsset,
        });
      }
      return true;
    } catch {
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  const previewSrc =
    mode === 'edit' && data?.type === 'ASSET_TYPE_IMAGE' ? data.url : undefined;

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onOpenChange={(visible) => {
        if (!visible) {
          formRef.current?.resetFields();
          onClose();
        }
      }}
      initialValues={{
        isPrivate: false,
      }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading:
            confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: onClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'right', width: 580 }}
    >
      {mode === 'edit' && data && (
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 14,
            padding: 12,
            marginBottom: 20,
            borderRadius: 10,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          {previewSrc ? (
            <Image
              src={previewSrc}
              width={64}
              height={64}
              style={{
                objectFit: 'cover',
                borderRadius: 8,
                border: '1px solid var(--ant-color-border-secondary)',
                flexShrink: 0,
              }}
            />
          ) : (
            <MediaAssetIcon record={data} size={56} />
          )}

          <div style={{ minWidth: 0, flex: 1 }}>
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 6,
                flexWrap: 'wrap',
                marginBottom: 6,
              }}
            >
              <Tag color={getAssetTypeColor(data.type ?? '')} style={{ marginInlineEnd: 0 }}>
                {getAssetTypeLabel(t, data.type ?? '')}
              </Tag>
              {data.processingStatus && (
                <Tag
                  color={getProcessingStatusColor(data.processingStatus)}
                  style={{ marginInlineEnd: 0 }}
                >
                  {getProcessingStatusLabel(t, data.processingStatus)}
                </Tag>
              )}
              <Text type="secondary" style={{ fontSize: 12, fontVariantNumeric: 'tabular-nums' }}>
                {formatBytes(Number(data.size || 0))}
              </Text>
            </div>
            {data.storagePath && (
              <Text
                copyable={{ text: data.storagePath }}
                ellipsis={{ tooltip: data.storagePath }}
                style={{
                  fontSize: 12,
                  color: 'var(--ant-color-text-secondary)',
                  fontFamily:
                    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                  maxWidth: '100%',
                }}
              >
                {data.storagePath}
              </Text>
            )}
          </div>
        </div>
      )}

      <ProFormText
        name="filename"
        label={t('filename')}
        placeholder={t('filenamePlaceholder')}
        rules={[{ required: true, message: t('requiredFilename') }]}
        fieldProps={{
          allowClear: mode !== 'edit',
          disabled: mode === 'edit',
          suffix:
            mode === 'edit' ? (
              <LockOutlined style={{ color: 'var(--ant-color-text-quaternary)' }} />
            ) : undefined,
        }}
      />

      <ProFormSelect
        name="type"
        label={t('type')}
        placeholder={t('typePlaceholder')}
        options={assetTypeOptions(t)}
        fieldProps={{ allowClear: true, showSearch: true, optionFilterProp: 'label' }}
      />

      <ProFormText
        name="title"
        label={t('title')}
        placeholder={t('titlePlaceholder')}
        fieldProps={{ allowClear: true }}
      />

      <ProFormTextArea
        name="caption"
        label={t('caption')}
        placeholder={t('captionPlaceholder')}
        fieldProps={{ rows: 3, allowClear: true }}
      />

      <ProFormText
        name="altText"
        label={t('altText')}
        placeholder={t('altTextPlaceholder')}
        fieldProps={{ allowClear: true }}
      />

      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '10px 14px',
          borderRadius: 8,
          border: '1px solid var(--ant-color-border-secondary)',
          marginTop: 4,
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <LockOutlined style={{ color: 'var(--ant-color-text-tertiary)' }} />
          <span style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
            {t('isPrivate')}
          </span>
        </div>
        <Form.Item name="isPrivate" valuePropName="checked" noStyle>
          <Switch />
        </Form.Item>
      </div>
    </DrawerForm>
  );
};

export default MediaAssetDrawer;
