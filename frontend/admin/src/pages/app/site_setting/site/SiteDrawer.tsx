import { useEffect, useRef, useState } from 'react';
import type { siteservicev1_Site } from '@/api/generated/admin/service/v1';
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

import { useCreateSite, useUpdateSite } from '@/api/hooks/site';
import { fetchListLanguages } from '@/api/hooks/language';
import { PaginationQuery } from '@/core';
import { statusOptions } from './constants';

interface SiteDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: siteservicev1_Site | null;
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
 * 站点编辑/创建抽屉组件
 */
const SiteDrawer: React.FC<SiteDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('site');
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
          slug: data.slug || '',
          domain: data.domain || '',
          status: data.status || 'SITE_STATUS_ACTIVE',
          isDefault: data.isDefault ?? false,
          defaultLocale: data.defaultLocale || 'zh-CN',
          template: data.template || '',
          theme: data.theme || '',
          alternateDomainsText: Array.isArray(data.alternateDomains)
            ? data.alternateDomains.join('\n')
            : '',
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, mode, data]);

  // 创建 mutation
  const createMutation = useCreateSite({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listSites'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdateSite({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listSites'] });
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
      const alternateDomains = String(values.alternateDomainsText ?? '')
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean);

      const payload: Record<string, unknown> = {
        name: values.name,
        slug: values.slug,
        domain: values.domain,
        status: values.status,
        isDefault: values.isDefault,
        defaultLocale: values.defaultLocale,
        template: values.template,
        theme: values.theme,
        alternateDomains,
      };

      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({
          id: data.id,
          values: payload as unknown as siteservicev1_Site,
        });
      } else {
        await createMutation.mutateAsync({
          data: payload as unknown as siteservicev1_Site,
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
        status: 'SITE_STATUS_ACTIVE',
        isDefault: false,
        defaultLocale: 'zh-CN',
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
      drawerProps={{ destroyOnHidden: true, onClose, placement: 'right', width: 640 }}
    >
      <div style={{ ...sectionCardStyle, paddingBottom: 14 }}>
        <div style={sectionTitleStyle}>{t('sectionBasic')}</div>
        <Row gutter={12}>
          <Col span={12}>
            <ProFormText
              name="name"
              label={t('name')}
              placeholder={t('namePlaceholder')}
              rules={[{ required: true, message: t('requiredName') }]}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="slug"
              label={t('slug')}
              tooltip={t('slugTooltip')}
              placeholder={t('slugExample')}
              rules={[{ required: true, message: t('requiredSlug') }]}
              fieldProps={{
                allowClear: true,
                style: {
                  fontFamily:
                    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                },
              }}
            />
          </Col>
          <Col span={12}>
            <ProFormSelect
              name="status"
              label={t('status')}
              placeholder={t('statusPlaceholder')}
              rules={[{ required: true, message: t('requiredStatus') }]}
              options={statusOptions(t)}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormSelect
              name="defaultLocale"
              label={t('defaultLocale')}
              placeholder={t('defaultLocalePlaceholder')}
              options={languageOptions}
              fieldProps={{
                allowClear: true,
                showSearch: true,
                optionFilterProp: 'label',
              }}
              help={t('helpDefaultLocale')}
            />
          </Col>
        </Row>

        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            padding: '10px 14px',
            marginTop: 6,
            borderRadius: 8,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('isDefault')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              {t('helpIsDefault')}
            </div>
          </div>
          <Form.Item name="isDefault" valuePropName="checked" noStyle>
            <Switch />
          </Form.Item>
        </div>
      </div>

      <div style={sectionCardStyle}>
        <div style={sectionTitleStyle}>{t('sectionDomainTheme')}</div>
        <ProFormText
          name="domain"
          label={t('domain')}
          tooltip={t('domainTooltip')}
          placeholder={t('domainExample')}
          rules={[
            {
              pattern: /^https?:\/\/.+/i,
              message: t('domainProtocolInvalid'),
            },
          ]}
          fieldProps={{
            allowClear: true,
            style: {
              fontFamily:
                'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            },
          }}
        />

        <Row gutter={12}>
          <Col span={12}>
            <ProFormText
              name="template"
              label={t('template')}
              tooltip={t('templateTooltip')}
              placeholder={t('templateExample')}
              rules={[{ required: true, message: t('requiredTemplate') }]}
              fieldProps={{
                allowClear: true,
                style: {
                  fontFamily:
                    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                },
              }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="theme"
              label={t('theme')}
              tooltip={t('themeTooltip')}
              placeholder={t('themeExample')}
              fieldProps={{
                allowClear: true,
                style: {
                  fontFamily:
                    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                },
              }}
            />
          </Col>
        </Row>

        <ProFormTextArea
          name="alternateDomainsText"
          label={t('alternateDomains')}
          placeholder={t('placeholderAlternateDomains')}
          help={t('helpAlternateDomains')}
          fieldProps={{
            rows: 3,
            allowClear: true,
            style: {
              fontFamily:
                'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
            },
          }}
        />
      </div>
    </DrawerForm>
  );
};

export default SiteDrawer;
