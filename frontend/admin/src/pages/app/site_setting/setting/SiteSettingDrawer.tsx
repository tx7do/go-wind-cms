import { useEffect, useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormDependency,
  ProFormDigit,
  ProFormSelect,
  ProFormSwitch,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Col, Form, Row, Switch } from 'antd';
import { LockOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import type { siteservicev1_SiteSetting } from '@/api/generated/admin/service/v1';
import {
  useCreateSiteSetting,
  useUpdateSiteSetting,
} from '@/api/hooks/site-setting';
import { fetchListLanguages } from '@/api/hooks/language';
import { fetchListSites } from '@/api/hooks/site';
import { PaginationQuery } from '@/core';
import { typeOptions } from './constants';

interface SiteSettingDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: siteservicev1_SiteSetting | null;
  onClose: () => void;
  onSuccess: () => void;
}

// 更新时不可变的身份字段：进 data 但不进 updateMask（对齐 vben 侧）
const IDENTITY_FIELDS = ['key', 'locale', 'siteId'];

// options 是后端 map<string,string>；前端用 optionsJson（JSON 文本）桥接编辑。
// 非对象/解析失败一律回退到空对象，避免脏数据落库。
function parseOptionsJson(json: string): Record<string, string> {
  try {
    const parsed = json ? (JSON.parse(json) as unknown) : null;
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      const result: Record<string, string> = {};
      for (const [k, v] of Object.entries(parsed as Record<string, unknown>)) {
        if (typeof v === 'string') result[k] = v;
      }
      return result;
    }
  } catch {
    // 忽略非法 JSON
  }
  return {};
}

function parseSelectOptions(optionsJson: string): { label: string; value: string }[] {
  const parsed = parseOptionsJson(optionsJson);
  return Object.entries(parsed).map(([value, label]) => ({ label, value }));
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
 * 站点配置编辑/创建抽屉组件
 */
const SiteSettingDrawer: React.FC<SiteSettingDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('site-setting');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [languageOptions, setLanguageOptions] = useState<
    { label: string; value: string }[]
  >([]);
  const [siteOptions, setSiteOptions] = useState<
    { label: string; value: number }[]
  >([]);

  useEffect(() => {
    if (!open) return;
    let active = true;
    (async () => {
      try {
        const [langResp, siteResp] = await Promise.all([
          fetchListLanguages(new PaginationQuery({ orderBy: ['sortOrder'] })),
          fetchListSites(new PaginationQuery({ paging: { page: 1, pageSize: 100 } })),
        ]);
        if (!active) return;
        setLanguageOptions(
          langResp.items?.map((lang: { nativeName?: string; languageCode?: string }) => ({
            label: lang.nativeName
              ? `${lang.nativeName} (${lang.languageCode || ''})`
              : lang.languageCode || '',
            value: lang.languageCode || '',
          })) || [],
        );
        const mappedSites =
          siteResp.items?.map((site) => ({
            label: site.slug
              ? `${site.name || `#${site.id}`} (${site.slug})`
              : site.name || `#${site.id}`,
            value: Number(site.id),
          })) || [];
        setSiteOptions(mappedSites);
        // 新建态默认选中首个真实站点，避免硬编码不存在的 siteId: 1
        if (mode === 'create' && mappedSites.length > 0) {
          const current = formRef.current?.getFieldValue('siteId');
          if (!current || !mappedSites.some((opt) => opt.value === current)) {
            formRef.current?.setFieldValue('siteId', mappedSites[0].value);
          }
        }
      } catch (error) {
        console.error('Failed to load languages or sites:', error);
      }
    })();
    return () => {
      active = false;
    };
  }, [open, mode]);

  // 编辑模式下设置表单值（destroyOnHidden 时需延迟赋值）。
  // value 在后端是 string，按类型还原为 number/boolean 供对应控件回显。
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const timer = setTimeout(() => {
        let value: unknown = data.value;
        if (data.type === 'SETTING_TYPE_NUMBER') {
          value =
            data.value === '' || data.value === null || data.value === undefined
              ? undefined
              : Number(data.value);
        } else if (data.type === 'SETTING_TYPE_BOOLEAN') {
          value = String(data.value) === 'true';
        }
        formRef.current?.setFieldsValue({
          siteId: data.siteId ? Number(data.siteId) : 1,
          type: data.type,
          key: data.key || '',
          label: data.label || '',
          placeholder: data.placeholder || '',
          group: data.group || '',
          locale: data.locale || 'zh-CN',
          validationRegex: data.validationRegex || '',
          description: data.description || '',
          isRequired: data.isRequired ?? false,
          value,
          optionsJson: data.options ? JSON.stringify(data.options) : '',
        });
      }, 0);
      return () => clearTimeout(timer);
    }
    return undefined;
  }, [open, mode, data]);

  // 创建 mutation
  const createMutation = useCreateSiteSetting({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listSiteSettings'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdateSiteSetting({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listSiteSettings'] });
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
        siteId: values.siteId,
        type: values.type,
        key: values.key,
        label: values.label,
        placeholder: values.placeholder,
        group: values.group,
        locale: values.locale,
        validationRegex: values.validationRegex,
        description: values.description,
        isRequired: values.isRequired ?? false,
        options:
          values.type === 'SETTING_TYPE_SELECT'
            ? parseOptionsJson(String(values.optionsJson ?? ''))
            : {},
      };

      switch (values.type) {
        case 'SETTING_TYPE_BOOLEAN':
          payload.value = values.value ? 'true' : 'false';
          break;
        case 'SETTING_TYPE_NUMBER':
          payload.value =
            values.value === null || values.value === undefined ? '' : String(values.value);
          break;
        default:
          payload.value = values.value ?? '';
      }

      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({
          id: data.id,
          values: payload as unknown as siteservicev1_SiteSetting,
          maskKeys: Object.keys(payload).filter(
            (k) => !IDENTITY_FIELDS.includes(k),
          ),
        });
      } else {
        await createMutation.mutateAsync({
          data: payload as unknown as siteservicev1_SiteSetting,
        });
      }
      return true;
    } catch {
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  const isEdit = mode === 'edit';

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
        isRequired: false,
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
      <div style={sectionCardStyle}>
        <div style={sectionTitleStyle}>{t('sectionBasic')}</div>
        <Row gutter={12}>
          <Col span={12}>
            <ProFormSelect
              name="siteId"
              label={t('siteLabel')}
              placeholder={t('selectSitePlaceholder')}
              rules={[{ required: true, message: t('requiredSiteId') }]}
              options={siteOptions}
              fieldProps={{
                allowClear: false,
                showSearch: true,
                optionFilterProp: 'label',
                disabled: isEdit,
              }}
            />
          </Col>
          <Col span={12}>
            <ProFormSelect
              name="locale"
              label={t('locale')}
              placeholder={t('localePlaceholder')}
              rules={[{ required: true, message: t('requiredLocale') }]}
              options={languageOptions}
              fieldProps={{ allowClear: !isEdit, disabled: isEdit }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="key"
              label={t('key')}
              placeholder={t('keyPlaceholder')}
              rules={[{ required: true, message: t('requiredKey') }]}
              fieldProps={{
                allowClear: !isEdit,
                disabled: isEdit,
                suffix: isEdit ? (
                  <LockOutlined style={{ color: 'var(--ant-color-text-quaternary)' }} />
                ) : undefined,
                style: {
                  fontFamily:
                    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                },
              }}
            />
          </Col>
          <Col span={12}>
            <ProFormSelect
              name="type"
              label={t('type')}
              placeholder={t('typePlaceholder')}
              rules={[{ required: true, message: t('requiredType') }]}
              options={typeOptions(t)}
              fieldProps={{ allowClear: true, showSearch: true, optionFilterProp: 'label' }}
            />
          </Col>
        </Row>
      </div>

      <ProFormDependency name={['type', 'optionsJson']}>
        {({ type, optionsJson }) => {
          if (!type) return null;
          return (
            <div style={sectionCardStyle}>
              <div style={sectionTitleStyle}>{t('sectionValue')}</div>
              {(() => {
                switch (type) {
                  case 'SETTING_TYPE_BOOLEAN':
                    return <ProFormSwitch name="value" label={t('value')} />;
                  case 'SETTING_TYPE_NUMBER':
                    return (
                      <ProFormDigit
                        name="value"
                        label={t('value')}
                        fieldProps={{ precision: 0 }}
                      />
                    );
                  case 'SETTING_TYPE_TEXTAREA':
                  case 'SETTING_TYPE_JSON':
                    return (
                      <ProFormTextArea
                        name="value"
                        label={t('value')}
                        placeholder={t('valuePlaceholder')}
                        fieldProps={{
                          rows: 4,
                          allowClear: true,
                          style:
                            type === 'SETTING_TYPE_JSON'
                              ? {
                                  fontFamily:
                                    'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                                  fontSize: 12,
                                }
                              : undefined,
                        }}
                      />
                    );
                  case 'SETTING_TYPE_SELECT': {
                    const options = parseSelectOptions(optionsJson ?? '');
                    return (
                      <ProFormSelect
                        name="value"
                        label={t('value')}
                        options={options}
                        help={t('helpSelectValue')}
                        fieldProps={{ allowClear: true }}
                      />
                    );
                  }
                  default:
                    return (
                      <ProFormText
                        name="value"
                        label={t('value')}
                        placeholder={t('valuePlaceholder')}
                        fieldProps={{ allowClear: true }}
                      />
                    );
                }
              })()}

              {type === 'SETTING_TYPE_SELECT' && (
                <ProFormTextArea
                  name="optionsJson"
                  label={t('options')}
                  placeholder={t('optionsPlaceholder')}
                  help={t('helpOptions')}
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
              )}
            </div>
          );
        }}
      </ProFormDependency>

      <div style={{ ...sectionCardStyle, paddingBottom: 14 }}>
        <div style={sectionTitleStyle}>{t('sectionDisplayValidation')}</div>
        <Row gutter={12}>
          <Col span={12}>
            <ProFormText
              name="label"
              label={t('label')}
              placeholder={t('labelPlaceholder')}
              rules={[{ required: true, message: t('requiredLabel') }]}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="group"
              label={t('group')}
              placeholder={t('groupPlaceholder')}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="placeholder"
              label={t('placeholderLabel')}
              placeholder={t('placeholderFieldPlaceholder')}
              fieldProps={{ allowClear: true }}
            />
          </Col>
          <Col span={12}>
            <ProFormText
              name="validationRegex"
              label={t('validationRegex')}
              placeholder={t('validationRegexPlaceholder')}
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
          name="description"
          label={t('description')}
          placeholder={t('descriptionPlaceholder')}
          fieldProps={{ rows: 2, allowClear: true }}
        />

        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 12,
            padding: '10px 14px',
            borderRadius: 8,
            border: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--ant-color-text)' }}>
              {t('isRequired')}
            </div>
            <div style={{ fontSize: 12, color: 'var(--ant-color-text-tertiary)', marginTop: 2 }}>
              {t('helpIsRequired')}
            </div>
          </div>
          <Form.Item name="isRequired" valuePropName="checked" noStyle>
            <Switch />
          </Form.Item>
        </div>
      </div>
    </DrawerForm>
  );
};

export default SiteSettingDrawer;
