import { useEffect, useMemo, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Col, Form, Row, Switch } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { useCreateSocialAccount, useUpdateSocialAccount } from '@/api/hooks/social';
import { PLATFORM_CREDENTIAL_FIELDS, platformOptions } from './constants';

interface SocialAccountDrawerProps {
  open: boolean;
  data?: {
    id?: string;
    platform?: string;
    name?: string;
    handle?: string;
    isEnabled?: boolean;
    remark?: string;
  } | null;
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
 * 社交账号抽屉（新建 = 连接平台账号；编辑 = 改名称/启停/重输凭据）。
 */
const SocialAccountDrawer: React.FC<SocialAccountDrawerProps> = ({
  open,
  data,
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

  useEffect(() => {
    if (open) {
      const timer = setTimeout(() => {
        setPlatform(data?.platform);
        formRef.current?.setFieldsValue({
          platform: data?.platform,
          name: data?.name || '',
          handle: data?.handle || '',
          isEnabled: data ? data.isEnabled !== false : true,
          remark: data?.remark || '',
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, data]);

  const credFields = useMemo(
    () => (platform ? PLATFORM_CREDENTIAL_FIELDS[platform] ?? [] : []),
    [platform],
  );

  const createMutation = useCreateSocialAccount({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listSocialAccounts'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateSocialAccount({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listSocialAccounts'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const credFormKey = (key: string) => `cred_${key}`;

  const handleSubmit = async (values: Record<string, unknown>) => {
    try {
      setConfirmLoading(true);

      const platformVal = String(values.platform ?? '');
      const fields = PLATFORM_CREDENTIAL_FIELDS[platformVal] ?? [];
      const credentialValues: Record<string, string> = {};
      for (const f of fields) {
        const v = values[credFormKey(f.key)];
        if (v !== undefined && v !== null && String(v).trim() !== '') {
          credentialValues[f.key] = String(v).trim();
        }
      }

      const alsoHandleKey = fields.find((f) => f.alsoHandle)?.key;

      if (isEdit && data?.id) {
        const maskKeys: string[] = ['name', 'isEnabled', 'remark'];
        const payload: Record<string, unknown> = {
          name: values.name,
          isEnabled: values.isEnabled ?? true,
          remark: values.remark,
        };
        const nextHandle =
          (alsoHandleKey && credentialValues[alsoHandleKey]) || values.handle;
        if (nextHandle && nextHandle !== data.handle) {
          payload.handle = nextHandle;
          maskKeys.push('handle');
        }
        if (Object.keys(credentialValues).length !== 0) {
          payload.credentials = JSON.stringify(credentialValues);
          maskKeys.push('credentials');
        }
        await updateMutation.mutateAsync({ id: data.id, values: payload, maskKeys });
      } else {
        await createMutation.mutateAsync({
          data: {
            platform: values.platform,
            name: values.name,
            handle: (alsoHandleKey && credentialValues[alsoHandleKey]) || values.handle,
            isEnabled: values.isEnabled ?? true,
            remark: values.remark,
            credentials: JSON.stringify(credentialValues),
          } as Parameters<typeof createMutation.mutateAsync>[0]['data'],
        });
      }
      return true;
    } catch (error) {
      console.error('save social account failed:', error);
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={isEdit ? t('editAccount') : t('createAccount')}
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
          loading:
            confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: onClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'right', width: 580 }}
    >
      <div style={sectionCardStyle}>
        <div style={sectionTitleStyle}>{t('sectionAccountInfo')}</div>
        <Row gutter={12}>
          <Col span={12}>
            <ProFormSelect
              name="platform"
              label={t('platform')}
              placeholder={t('platformPlaceholder')}
              rules={[{ required: true, message: t('requiredPlatform') }]}
              options={platformOptions(t)}
              disabled={isEdit}
              tooltip={t('helpPlatform')}
              fieldProps={{
                allowClear: false,
                showSearch: true,
                optionFilterProp: 'label',
                onChange: (value: string) => {
                  setPlatform(value);
                  Object.values(PLATFORM_CREDENTIAL_FIELDS)
                    .flat()
                    .forEach((f) =>
                      formRef.current?.setFieldValue(credFormKey(f.key), undefined),
                    );
                },
              }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="name"
              label={t('accountName')}
              placeholder={t('accountNamePlaceholder')}
              rules={[{ required: true, message: t('requiredAccountName') }]}
              fieldProps={{ allowClear: true }}
            />
          </Col>
        </Row>

        {platform === 'PLATFORM_BLUESKY' && (
          <ProFormText
            name="handle"
            label={t('handle')}
            placeholder={t('handlePlaceholder')}
            rules={[{ required: true, message: t('requiredHandle') }]}
            extra={t('helpHandle')}
            fieldProps={{ allowClear: true }}
          />
        )}
      </div>

      {credFields.length > 0 && (
        <div style={sectionCardStyle}>
          <div style={sectionTitleStyle}>{t('sectionCredentials')}</div>
          {credFields.map((f) => {
            const name = credFormKey(f.key);
            const label = t(`credentialFields.${f.key}`);
            const helpKey = `helpCred.${f.key}`;
            const help = t(helpKey, { defaultValue: '' });
            const commonProps = {
              name,
              key: name,
              label,
              extra: help !== helpKey ? help : undefined,
            };
            if (f.secret) {
              return (
                <ProFormText.Password
                  {...commonProps}
                  placeholder={
                    isEdit ? t('credentialEditPlaceholder') : t('credentialPlaceholder')
                  }
                  rules={
                    isEdit
                      ? []
                      : [{ required: f.required, message: t('requiredCredential', { label }) }]
                  }
                  fieldProps={{ allowClear: true, autoComplete: 'new-password' }}
                />
              );
            }
            return (
              <ProFormText
                {...commonProps}
                placeholder={t('credentialPlaceholder')}
                rules={
                  isEdit
                    ? []
                    : [{ required: f.required, message: t('requiredCredential', { label }) }]
                }
                fieldProps={{ allowClear: true }}
              />
            );
          })}
        </div>
      )}

      <div style={{ ...sectionCardStyle, paddingBottom: 14 }}>
        <div style={sectionTitleStyle}>{t('sectionStatusRemark')}</div>
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            padding: '10px 14px',
            marginBottom: 14,
            borderRadius: 8,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('isEnabled')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              {t('helpIsEnabled')}
            </div>
          </div>
          <Form.Item name="isEnabled" valuePropName="checked" noStyle>
            <Switch />
          </Form.Item>
        </div>

        <ProFormTextArea
          name="remark"
          label={t('remark')}
          placeholder={t('remarkPlaceholder')}
          fieldProps={{ rows: 3, allowClear: true }}
        />
      </div>
    </DrawerForm>
  );
};

export default SocialAccountDrawer;
