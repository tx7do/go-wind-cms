import { useCallback, useEffect, useState } from 'react';
import {
  App,
  Button,
  Col,
  Divider,
  Drawer,
  Form,
  Input,
  InputNumber,
  Row,
  Select,
  Space,
  Spin,
  Switch,
  Tooltip,
} from 'antd';
import {
  TranslationOutlined,
} from '@ant-design/icons';
import { Icon } from '@iconify/react';
import { useTranslation } from 'react-i18next';

import { apiClient } from '@/api/client';
import { PaginationQuery } from '@/core';
import AiGenerateButton from '@/components/common/AiGenerateButton';
import { useCreateCategory, useUpdateCategory } from '@/api/hooks/category';
import {
  fetchListContentModels,
  fetchListFieldDefinitions,
} from '@/api/hooks/content-model';
import CustomFieldsEditor from '@/components/content/CustomFieldsEditor';
import { fetchListLanguages } from '@/api/hooks/language';
import { useTranslate } from '@/api/hooks/tag';
import { categoryStatusOptions } from '../constants';

interface CategoryFormData {
  id?: string;
  name: string;
  slug: string;
  description: string;
  lang: string;
  parentId?: string;
  icon?: string;
  isNav: boolean;
  sortOrder: number;
  status?: string;
  contentModelId?: string;
  customFields?: Record<string, unknown>;
}

interface LanguageOption {
  label: string;
  value: string;
  hasTranslation?: boolean;
}

export interface CategoryDrawerProps {
  open: boolean;
  /** 为空时为创建模式，否则为编辑模式 */
  categoryId?: string | null;
  initialLang?: string;
  onClose: () => void;
  onSuccess: () => void;
}

function getDraftKey(categoryId: string | null | undefined, lang: string) {
  return categoryId
    ? `category-draft-edit-${categoryId}-${lang}`
    : `category-draft-create-${lang}`;
}

/**
 * 分类创建/编辑抽屉：原地操作不离开分类树，保存后自动刷新列表。
 */
export default function CategoryDrawer({
  open,
  categoryId,
  initialLang = 'zh-CN',
  onClose,
  onSuccess,
}: CategoryDrawerProps) {
  const { t } = useTranslation('category');
  const { message } = App.useApp();
  const [form] = Form.useForm();

  const isCreateMode = !categoryId;
  const [lang, setLang] = useState(initialLang);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [needTranslate, setNeedTranslate] = useState(false);
  const [languageOptions, setLanguageOptions] = useState<LanguageOption[]>([]);
  const [contentModelOptions, setContentModelOptions] = useState<
    { label: string; value: string }[]
  >([]);
  const [fieldDefinitions, setFieldDefinitions] = useState<Array<Record<string, unknown>>>([]);

  const translateMutation = useTranslate();
  const createMutation = useCreateCategory();
  const updateMutation = useUpdateCategory();

  const iconValue = Form.useWatch('icon', form) as string | undefined;
  const nameValue = Form.useWatch('name', form) as string | undefined;
  const contentModelId = Form.useWatch('contentModelId', form) as string | undefined;

  const loadDraft = useCallback(
    (currentLang: string): Partial<CategoryFormData> | null => {
      const raw = localStorage.getItem(getDraftKey(categoryId, currentLang));
      if (!raw) return null;
      try {
        return JSON.parse(raw) as Partial<CategoryFormData>;
      } catch {
        // 本地草稿 JSON 损坏时忽略并回退服务端/空表单
        return null;
      }
    },
    [categoryId],
  );

  const saveDraft = (data: CategoryFormData) => {
    localStorage.setItem(getDraftKey(categoryId, data.lang), JSON.stringify(data));
  };

  const clearDraft = (currentLang: string) => {
    localStorage.removeItem(getDraftKey(categoryId, currentLang));
  };

  const applyFormValues = (values: Partial<CategoryFormData>) => {
    form.setFieldsValue({
      name: values.name ?? '',
      slug: values.slug ?? '',
      icon: values.icon,
      status: values.status,
      sortOrder: values.sortOrder ?? 0,
      isNav: values.isNav ?? false,
      description: values.description ?? '',
      contentModelId: values.contentModelId,
      customFields: values.customFields ?? {},
    });
  };

  const getFormValues = (): CategoryFormData => {
    const v = form.getFieldsValue();
    return {
      id: categoryId ?? undefined,
      name: v.name ?? '',
      slug: v.slug ?? '',
      description: v.description ?? '',
      lang,
      parentId: v.parentId,
      icon: v.icon,
      isNav: v.isNav ?? false,
      sortOrder: v.sortOrder ?? 0,
      status: v.status,
      contentModelId: v.contentModelId,
      customFields: v.customFields ?? {},
    };
  };

  // 打开时按需拉取语言与内容模型选项
  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    (async () => {
      try {
        const resp = await fetchListLanguages(new PaginationQuery({ orderBy: ['sortOrder'] }));
        if (!cancelled) {
          setLanguageOptions(
            resp.items?.map((l: { nativeName?: string; languageCode?: string }) => ({
              label: l.nativeName || '',
              value: l.languageCode || '',
            })) || [],
          );
        }
      } catch (error) {
        console.error('Failed to load language list:', error);
        message.error(t('loadLanguageFailed'));
      }
      try {
        const models = await fetchListContentModels(
          new PaginationQuery({ paging: { page: 1, pageSize: 100 } }),
        );
        if (!cancelled) {
          setContentModelOptions(
            models.items?.map(
              (m: { id?: string; name?: string; translations?: Array<{ name?: string }> }) => ({
                label: m.translations?.[0]?.name || m.name || `Model #${m.id}`,
                value: m.id ?? '',
              }),
            ) || [],
          );
        }
      } catch (error) {
        console.error('Failed to load content models:', error);
      }
    })();
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  // 内容模型变化时拉取动态字段定义
  useEffect(() => {
    if (!open || !contentModelId) {
      const timer = setTimeout(() => setFieldDefinitions([]), 0);
      return () => clearTimeout(timer);
    }
    let cancelled = false;
    (async () => {
      try {
        const resp = await fetchListFieldDefinitions({ contentModelId });
        if (!cancelled) setFieldDefinitions((resp.items ?? []) as Array<Record<string, unknown>>);
      } catch (error) {
        console.error('Failed to load field definitions:', error);
        if (!cancelled) setFieldDefinitions([]);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [open, contentModelId]);

  const fetchCategory = useCallback(
    async (targetId: string, currentLang: string) => {
      setLoading(true);
      try {
        const item = await apiClient.categoryService.Get({ id: targetId });
        if (!item?.translations?.length) {
          throw new Error('No translations found for category');
        }

        let langItem = item.translations.find((tr) => tr.languageCode === currentLang);
        let missing = false;
        if (!langItem) {
          langItem = item.translations[0];
          missing = true;
          setNeedTranslate(true);
        } else {
          setNeedTranslate(false);
        }

        const availableLanguages = item.availableLanguages || [];
        setLanguageOptions((prev) =>
          prev.map((option) => ({
            ...option,
            hasTranslation: availableLanguages.includes(option.value),
          })),
        );

        const base: Partial<CategoryFormData> = {
          id: item.id,
          parentId: item.parentId ?? undefined,
          icon: item.icon ?? undefined,
          isNav: item.isNav ?? false,
          sortOrder: item.sortOrder ?? 0,
          status: item.status,
          contentModelId: item.contentModelId ?? undefined,
          customFields: item.customFields ?? {},
          name: langItem.name || '',
          slug: langItem.slug || '',
          description: langItem.description || '',
        };

        const draft = loadDraft(currentLang);
        applyFormValues(draft ?? base);
        if (missing) message.info(t('translationNotExists'));
      } catch (error) {
        console.error('Failed to load category:', error);
        message.error(t('loadFailed'));
      } finally {
        setLoading(false);
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [loadDraft],
  );

  // 每次打开抽屉时重置语言并加载数据
  useEffect(() => {
    if (!open) return;
    const timer = setTimeout(() => {
      setLang(initialLang);
      setNeedTranslate(false);
      if (isCreateMode) {
        const draft = loadDraft(initialLang);
        applyFormValues(draft ?? { sortOrder: 0, isNav: false });
      } else if (categoryId) {
        fetchCategory(categoryId, initialLang);
      }
    }, 0);
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, categoryId, initialLang]);

  const handleLanguageChange = async (newLang: string) => {
    setLang(newLang);
    if (!isCreateMode && categoryId) {
      await fetchCategory(categoryId, newLang);
    } else {
      const draft = loadDraft(newLang);
      applyFormValues(draft ?? { sortOrder: 0, isNav: false });
    }
  };

  const handleTranslate = async () => {
    const values = getFormValues();
    try {
      const name = await translateMutation.mutateAsync({
        sourceLanguage: 'auto',
        targetLanguage: lang,
        content: values.name,
      });
      form.setFieldValue('name', name);
    } catch {
      message.error(t('translateNameFailed'));
      return;
    }
    try {
      const description = await translateMutation.mutateAsync({
        sourceLanguage: 'auto',
        targetLanguage: lang,
        content: values.description,
      });
      form.setFieldValue('description', description);
    } catch {
      message.error(t('translateDescriptionFailed'));
    }
  };

  const handleSaveDraft = () => {
    try {
      saveDraft({ ...getFormValues(), lang });
      message.success(t('saveDraftSuccess'));
    } catch (error) {
      console.error('Save draft failed:', error);
      message.error(t('saveDraftFailed'));
    }
  };

  const handleSubmit = async () => {
    const values = getFormValues();
    if (!values.name) {
      message.error(t('requiredName'));
      return;
    }
    if (!values.slug) {
      message.error(t('requiredSlug'));
      return;
    }

    setSaving(true);
    try {
      const data: Record<string, unknown> = {
        parentId: values.parentId,
        icon: values.icon,
        isNav: values.isNav,
        sortOrder: values.sortOrder,
        status: values.status || 'CATEGORY_STATUS_ACTIVE',
        contentModelId: values.contentModelId,
        customFields: values.customFields,
        translations: [
          {
            name: values.name,
            slug: values.slug,
            description: values.description,
            languageCode: values.lang,
          },
        ],
      };

      if (isCreateMode) {
        await createMutation.mutateAsync({ data });
      } else {
        await updateMutation.mutateAsync({
          id: values.id || '0',
          data,
          excludeMaskKeys: ['translations'],
        });
      }

      clearDraft(lang);
      message.success(t('publishSuccess'));
      onSuccess();
    } catch (error) {
      console.error('Failed to save category:', error);
      message.error(t('publishFailed'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Drawer
      open={open}
      onClose={onClose}
      width={600}
      destroyOnHidden
      title={isCreateMode ? t('createTitle') : t('editTitle')}
      extra={
        <Space size={8}>
          <Select
            value={lang}
            size="small"
            style={{ width: 128 }}
            onChange={handleLanguageChange}
            options={languageOptions.map((option) => ({
              label: (
                <span style={{ alignItems: 'center', display: 'inline-flex', gap: 6 }}>
                  <span
                    title={option.hasTranslation ? t('hasTranslation') : t('noTranslation')}
                    style={{
                      background: option.hasTranslation
                        ? 'var(--ant-color-success)'
                        : 'var(--ant-color-warning)',
                      borderRadius: '50%',
                      display: 'inline-block',
                      flexShrink: 0,
                      height: 6,
                      width: 6,
                    }}
                  />
                  <span>{option.label}</span>
                </span>
              ),
              value: option.value,
            }))}
          />
          {needTranslate && (
            <Tooltip title={t('oneClickTranslate')}>
              <Button
                size="small"
                icon={<TranslationOutlined />}
                loading={translateMutation.isPending}
                onClick={handleTranslate}
              />
            </Tooltip>
          )}
        </Space>
      }
      footer={
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <Button onClick={onClose}>{t('common:button.cancel')}</Button>
          <Button onClick={handleSaveDraft}>{t('saveDraft')}</Button>
          <Button type="primary" loading={saving} onClick={handleSubmit}>
            {t('publish')}
          </Button>
        </div>
      }
    >
      <Spin spinning={loading}>
        <Form
          form={form}
          layout="vertical"
          initialValues={{ sortOrder: 0, isNav: false }}
        >
          <Form.Item
            name="name"
            label={t('name')}
            rules={[{ required: true, message: t('requiredName') }]}
          >
            <Input placeholder={t('namePlaceholder')} allowClear />
          </Form.Item>

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="slug"
                label={t('slug')}
                rules={[{ required: true, message: t('requiredSlug') }]}
              >
                <Input placeholder={t('slugPlaceholder')} allowClear />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="icon" label={t('icon')}>
                <Input
                  placeholder={t('iconPlaceholder')}
                  allowClear
                  prefix={
                    iconValue ? (
                      <Icon
                        icon={iconValue}
                        width={16}
                        height={16}
                        style={{ color: 'var(--gowind-primary-text)' }}
                      />
                    ) : undefined
                  }
                />
              </Form.Item>
            </Col>
          </Row>

          <Form.Item
            name="description"
            label={
              <div
                style={{
                  alignItems: 'center',
                  display: 'flex',
                  gap: 10,
                  justifyContent: 'space-between',
                  width: '100%',
                }}
              >
                <span style={{ whiteSpace: 'nowrap' }}>{t('description')}</span>
                <AiGenerateButton
                  scene="DESCRIPTION"
                  defaultTopic={nameValue}
                  onGenerate={(content) => form.setFieldValue('description', content)}
                />
              </div>
            }
          >
            <Input.TextArea rows={3} placeholder={t('descriptionPlaceholder')} />
          </Form.Item>

          <Divider style={{ margin: '16px 0' }} />

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item name="status" label={t('status')}>
                <Select
                  options={categoryStatusOptions(t)}
                  placeholder={t('statusPlaceholder')}
                  allowClear
                />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="contentModelId" label={t('contentModel')}>
                <Select
                  options={contentModelOptions}
                  placeholder={t('contentModelPlaceholder')}
                  allowClear
                />
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={16} align="bottom">
            <Col span={12}>
              <Form.Item name="sortOrder" label={t('sortOrder')} style={{ marginBottom: 8 }}>
                <InputNumber min={0} precision={0} style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <div
                style={{
                  alignItems: 'center',
                  background: 'var(--ant-color-fill-quaternary)',
                  borderRadius: 8,
                  display: 'flex',
                  justifyContent: 'space-between',
                  marginBottom: 8,
                  padding: '5px 12px',
                }}
              >
                <span style={{ color: 'var(--ant-color-text-secondary)', fontSize: 13 }}>
                  {t('isNav')}
                </span>
                <Form.Item name="isNav" valuePropName="checked" noStyle>
                  <Switch size="small" />
                </Form.Item>
              </div>
            </Col>
          </Row>

          {fieldDefinitions.length > 0 && (
            <>
              <Divider style={{ margin: '16px 0' }} />
              <Form.Item
                noStyle
                shouldUpdate={(prev, cur) =>
                  prev.contentModelId !== cur.contentModelId ||
                  prev.customFields !== cur.customFields
                }
              >
                {() => (
                  <CustomFieldsEditor
                    fields={fieldDefinitions}
                    value={form.getFieldValue('customFields')}
                    onChange={(next) => form.setFieldValue('customFields', next)}
                  />
                )}
              </Form.Item>
            </>
          )}
        </Form>
      </Spin>
    </Drawer>
  );
}
