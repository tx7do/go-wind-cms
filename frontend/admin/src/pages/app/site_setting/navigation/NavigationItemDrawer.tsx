import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_NavigationItem } from '@/api/generated/admin/service/v1';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormDependency,
  ProFormSelect,
  ProFormText,
} from '@ant-design/pro-components';
import { App, Col, Form, Row, Switch } from 'antd';
import { Icon } from '@iconify/react';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import {
  useCreateNavigationItem,
  useUpdateNavigationItem,
} from '@/api/hooks/navigation-item';
import { linkTypeOptions } from './constants';

interface NavigationItemDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: siteservicev1_NavigationItem | null;
  navigationId: number | null;
  onClose: () => void;
  onSuccess: () => void;
}

function getIconName(icon: string): string {
  if (!icon) return '';
  if (icon.includes(':')) return icon;
  return `carbon:${icon}`;
}

/**
 * 导航项编辑/创建抽屉组件
 */
const NavigationItemDrawer: React.FC<NavigationItemDrawerProps> = ({
  open,
  mode,
  data,
  navigationId,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('navigation-item');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 编辑模式下设置表单值（destroyOnHidden 时需延迟赋值）
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const timer = setTimeout(() => {
        formRef.current?.setFieldsValue({
          title: data.title || '',
          description: data.description || '',
          icon: data.icon || '',
          url: data.url || '',
          linkType: data.linkType || 'LINK_TYPE_CUSTOM',
          isOpenNewTab: data.isOpenNewTab ?? false,
          isInvalid: data.isInvalid ?? false,
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, mode, data]);

  // 创建 mutation
  const createMutation = useCreateNavigationItem({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listNavigationItems'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdateNavigationItem({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listNavigationItems'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: Record<string, unknown>) => {
    const parentNavigationId =
      mode === 'create' ? navigationId : (data?.navigationId ?? navigationId);
    if (mode === 'create' && !parentNavigationId) {
      message.error(t('navigationIdRequired'));
      return false;
    }

    try {
      setConfirmLoading(true);
      const payload: Record<string, unknown> = {
        title: values.title,
        description: values.description,
        icon: values.icon,
        url: values.url,
        linkType: values.linkType,
        isOpenNewTab: values.isOpenNewTab ?? false,
        isInvalid: values.isInvalid ?? false,
        navigationId: parentNavigationId,
      };

      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({
          id: data.id,
          values: payload as unknown as siteservicev1_NavigationItem,
        });
      } else {
        await createMutation.mutateAsync({
          data: payload as unknown as siteservicev1_NavigationItem,
        });
      }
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
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onOpenChange={(visible) => {
        if (!visible) {
          formRef.current?.resetFields();
          onClose();
        }
      }}
      initialValues={{
        linkType: 'LINK_TYPE_CUSTOM',
        isOpenNewTab: false,
        isInvalid: false,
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
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'right', width: 560 }}
    >
      <div
        style={{
          padding: '16px 16px 4px',
          marginBottom: 14,
          borderRadius: 10,
          border: '1px solid var(--ant-color-border-secondary)',
        }}
      >
        <Row gutter={12}>
          <Col span={12}>
            <ProFormText
              name="title"
              label={t('title')}
              placeholder={t('titlePlaceholder')}
              rules={[{ required: true, message: t('requiredTitle') }]}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormSelect
              name="linkType"
              label={t('linkType')}
              placeholder={t('linkTypePlaceholder')}
              rules={[{ required: true, message: t('requiredLinkType') }]}
              options={linkTypeOptions(t)}
              fieldProps={{ allowClear: true }}
            />
          </Col>
        </Row>

        <ProFormDependency name={['icon']}>
          {({ icon }) => {
            const iconName = icon ? getIconName(String(icon)) : '';
            return (
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10 }}>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <ProFormText
                    name="icon"
                    label={t('icon')}
                    placeholder={t('iconPlaceholder')}
                    rules={[{ required: true, message: t('requiredIcon') }]}
                    fieldProps={{
                      allowClear: true,
                      style: {
                        fontFamily:
                          'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                      },
                    }}
                  />
                </div>
                <div
                  title={iconName || undefined}
                  style={{
                    width: 32,
                    height: 32,
                    marginTop: 30,
                    borderRadius: 8,
                    border: '1px solid var(--ant-color-border-secondary)',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    flexShrink: 0,
                    color: iconName
                      ? 'var(--ant-color-primary)'
                      : 'var(--ant-color-text-quaternary)',
                  }}
                >
                  {iconName ? (
                    <Icon icon={iconName} width="1.2em" height="1.2em" />
                  ) : (
                    <span style={{ fontSize: 12 }}>—</span>
                  )}
                </div>
              </div>
            );
          }}
        </ProFormDependency>

        <ProFormText
          name="url"
          label={t('url')}
          placeholder={t('urlPlaceholder')}
          rules={[{ required: true, message: t('requiredUrl') }]}
          fieldProps={{
            allowClear: true,
            style: {
              fontFamily:
                'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            },
          }}
        />

        <ProFormText
          name="description"
          label={t('description')}
          placeholder={t('descriptionPlaceholder')}
          fieldProps={{ allowClear: true }}
        />
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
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
              {t('isOpenNewTab')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              点击链接时在浏览器新窗口/标签页中打开
            </div>
          </div>
          <Form.Item name="isOpenNewTab" valuePropName="checked" noStyle>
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
            borderRadius: 10,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('isInvalid')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              标记为无效后会在列表中高亮提示，前台可跳过渲染
            </div>
          </div>
          <Form.Item name="isInvalid" valuePropName="checked" noStyle>
            <Switch />
          </Form.Item>
        </div>
      </div>
    </DrawerForm>
  );
};

export default NavigationItemDrawer;
