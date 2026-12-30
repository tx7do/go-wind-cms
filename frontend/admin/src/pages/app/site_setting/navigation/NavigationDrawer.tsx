import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_Navigation } from '@/api/generated/admin/service/v1';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormSelect,
  ProFormText,
} from '@ant-design/pro-components';
import { App, Col, Form, Row, Switch } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import {
  useCreateNavigation,
  useUpdateNavigation,
} from '@/api/hooks/navigation';
import { fetchListLanguages } from '@/api/hooks/language';
import { PaginationQuery } from '@/core';
import { locationOptions } from './constants';

interface NavigationDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: siteservicev1_Navigation | null;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 导航编辑/创建抽屉组件
 */
const NavigationDrawer: React.FC<NavigationDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('navigation');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [languageOptions, setLanguageOptions] = useState<
    { label: string; value: string }[]
  >([]);

  useEffect(() => {
    if (!open) return;
    let active = true;
    (async () => {
      try {
        const resp = await fetchListLanguages(
          new PaginationQuery({ orderBy: ['sortOrder'] }),
        );
        if (!active) return;
        setLanguageOptions(
          resp.items?.map((lang: { nativeName?: string; languageCode?: string }) => ({
            label: lang.nativeName
              ? `${lang.nativeName} (${lang.languageCode || ''})`
              : lang.languageCode || '',
            value: lang.languageCode || '',
          })) || [],
        );
      } catch (error) {
        console.error('Failed to load language list:', error);
      }
    })();
    return () => {
      active = false;
    };
  }, [open]);

  // 编辑模式下设置表单值（destroyOnHidden 时需延迟赋值）
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const timer = setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          location: data.location,
          locale: data.locale || 'zh-CN',
          isActive: data.isActive ?? true,
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, mode, data]);

  // 创建 mutation
  const createMutation = useCreateNavigation({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listNavigations'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdateNavigation({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listNavigations'] });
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
        name: values.name,
        location: values.location,
        locale: values.locale,
        isActive: values.isActive ?? true,
      };

      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({
          id: data.id,
          values: payload as unknown as siteservicev1_Navigation,
        });
      } else {
        await createMutation.mutateAsync({
          data: payload as unknown as siteservicev1_Navigation,
        });
      }
      return true;
    } catch (error) {
      console.error('save navigation failed:', error);
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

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
        locale: 'zh-CN',
        isActive: true,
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
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'left', width: 520 }}
    >
      <div
        style={{
          padding: '16px 16px 4px',
          marginBottom: 14,
          borderRadius: 10,
          border: '1px solid var(--ant-color-border-secondary)',
        }}
      >
        <ProFormText
          name="name"
          label={t('name')}
          placeholder={t('namePlaceholder')}
          rules={[{ required: true, message: t('requiredName') }]}
          fieldProps={{ allowClear: true }}
        />

        <Row gutter={12}>
          <Col span={12}>
            <ProFormSelect
              name="location"
              label={t('location')}
              placeholder={t('locationPlaceholder')}
              rules={[{ required: true, message: t('requiredLocation') }]}
              options={locationOptions(t)}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormSelect
              name="locale"
              label={t('locale')}
              placeholder={t('localePlaceholder')}
              rules={[{ required: true, message: t('requiredLocale') }]}
              options={languageOptions}
              fieldProps={{
                allowClear: true,
                showSearch: true,
                optionFilterProp: 'label',
              }}
            />
          </Col>
        </Row>
      </div>

      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 12,
          padding: '12px 14px',
          borderRadius: 10,
          border: '1px solid var(--ant-color-border-secondary)',
        }}
      >
        <div>
          <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
            {t('isActive')}
          </div>
          <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
            {t('isActiveHint')}
          </div>
        </div>
        <Form.Item name="isActive" valuePropName="checked" noStyle>
          <Switch />
        </Form.Item>
      </div>
    </DrawerForm>
  );
};

export default NavigationDrawer;
