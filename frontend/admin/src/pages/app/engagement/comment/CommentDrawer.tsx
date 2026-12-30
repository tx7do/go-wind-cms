import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormSelect,
} from '@ant-design/pro-components';
import { App, Form, Switch, Tag, Typography } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { useUpdateComment } from '@/api/hooks/comment';
import type { commentservicev1_Comment } from '@/api/generated/admin/service/v1';
import {
  getAuthorTypeColor,
  getAuthorTypeLabel,
  getContentTypeColor,
  getContentTypeLabel,
  statusOptions,
} from './constants';

const { Text } = Typography;

interface CommentDrawerProps {
  open: boolean;
  data?: commentservicev1_Comment | null;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 评论审核抽屉（仅用于审核：状态/垃圾/置顶；
 * 评论原文不在审核路径中修改）
 */
const CommentDrawer: React.FC<CommentDrawerProps> = ({
  open,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('comment');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 编辑模式下设置表单值（destroyOnHidden 时需延迟赋值）
  useEffect(() => {
    if (open && data) {
      const timer = setTimeout(() => {
        formRef.current?.setFieldsValue({
          status: data.status,
          isSpam: data.isSpam ?? false,
          isSticky: data.isSticky ?? false,
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, data]);

  // 更新 mutation
  const updateMutation = useUpdateComment({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listComments'] });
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
      if (!data?.id) return false;

      await updateMutation.mutateAsync({
        id: data.id,
        values: {
          status: values.status,
          isSpam: values.isSpam ?? false,
          isSticky: values.isSticky ?? false,
        },
        // content（评论原文）不在审核路径中修改，排除以避免误改用户原文
        maskKeys: ['status', 'isSpam', 'isSticky'],
      });
      return true;
    } catch {
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={t('edit')}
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
          loading: confirmLoading || updateMutation.isPending,
        },
        resetButtonProps: { onClick: onClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'right', width: 560 }}
    >
      {data && (
        <div
          style={{
            padding: 14,
            marginBottom: 20,
            borderRadius: 10,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div
            style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 8,
              flexWrap: 'wrap',
              marginBottom: 10,
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
              <span style={{ fontWeight: 600, fontSize: 14, color: 'var(--ant-color-text)' }}>
                {data.authorName || '—'}
              </span>
              {data.authorType && (
                <Tag
                  color={getAuthorTypeColor(data.authorType)}
                  style={{ marginInlineEnd: 0 }}
                >
                  {getAuthorTypeLabel(t, data.authorType)}
                </Tag>
              )}
              {data.contentType && (
                <Tag
                  color={getContentTypeColor(data.contentType)}
                  style={{ marginInlineEnd: 0 }}
                >
                  {getContentTypeLabel(t, data.contentType)}
                </Tag>
              )}
            </div>
            {data.createdAt && (
              <Text
                type="secondary"
                style={{ fontSize: 12, fontVariantNumeric: 'tabular-nums' }}
              >
                {dayjs(data.createdAt).format('YYYY-MM-DD HH:mm')}
              </Text>
            )}
          </div>

          <div
            style={{
              fontSize: 13,
              lineHeight: 1.7,
              color: 'var(--ant-color-text)',
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-word',
            }}
          >
            {data.content || '—'}
          </div>

          {(data.ipAddress || data.location) && (
            <div
              style={{
                marginTop: 10,
                paddingTop: 8,
                borderTop: '1px solid var(--ant-color-border-secondary)',
                fontSize: 12,
                color: 'var(--ant-color-text-tertiary)',
                display: 'flex',
                gap: 12,
                fontVariantNumeric: 'tabular-nums',
              }}
            >
              {data.ipAddress && (
                <span style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace' }}>
                  {data.ipAddress}
                </span>
              )}
              {data.location && <span>{data.location}</span>}
            </div>
          )}
        </div>
      )}

      <ProFormSelect
        name="status"
        label={t('status')}
        placeholder={t('statusPlaceholder')}
        rules={[{ required: true, message: t('requiredStatus') }]}
        options={statusOptions(t)}
        fieldProps={{ allowClear: true, showSearch: true, optionFilterProp: 'label' }}
      />

      <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginTop: 8 }}>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            padding: '12px 14px',
            borderRadius: 8,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('isSpam')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              {t('helpIsSpam')}
            </div>
          </div>
          <Form.Item name="isSpam" valuePropName="checked" noStyle>
            <Switch />
          </Form.Item>
        </div>

        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            padding: '12px 14px',
            borderRadius: 8,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('isSticky')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              {t('helpIsSticky')}
            </div>
          </div>
          <Form.Item name="isSticky" valuePropName="checked" noStyle>
            <Switch />
          </Form.Item>
        </div>
      </div>
    </DrawerForm>
  );
};

export default CommentDrawer;
