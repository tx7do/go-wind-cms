import { useCallback, useEffect, useState } from 'react';
import {
  App,
  Button,
  Card,
  Col,
  Divider,
  Form,
  Input,
  InputNumber,
  Row,
  Select,
  Switch,
  Tooltip,
} from 'antd';
import {
  ArrowLeftOutlined,
  TranslationOutlined,
} from '@ant-design/icons';
import { Icon } from '@iconify/react';
import { useNavigate, useParams, useSearchParams } from 'react-router-dom';
import { useTranslation } from 'react-i18next';

import { apiClient } from '@/api/client';
import { PaginationQuery } from '@/core';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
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

interface CategoryEditProps {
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

const EMPTY_FORM: CategoryEditProps = {
  name: '',
  slug: '',
  description: '',
  lang: 'zh-CN',
  sortOrder: 0,
  isNav: false,
};

function getDraftKey(categoryId: null | string, lang: string, isCreateMode: boolean) {
  return isCreateMode
    ? `category-draft-create-${lang}`
    : `category-draft-edit-${categoryId}-${lang}`;
}

/**
 * 分类编辑页：单行沉浸式顶栏 + 分组卡片表单（对齐文章/页面编辑页风格）
 */
const CategoryEditPage = () => {
  const { t, i18n } = useTranslation('category');
  const navigate = useNavigate();
  const { id } = useParams();
  const [searchParams, setSearchParams] = useSearchParams();
  const { message } = App.useApp();
  const [form] = Form.useForm();

  const initLang = searchParams.get('lang') || 'zh-CN';
  const isCreateMode = !id;
  const categoryId = isCreateMode ? null : id;

  const [lang, setLang] = useState(initLang);
  const [languageOptions, setLanguageOptions] = useState<LanguageOption[]>([]);
  const [needTranslate, setNeedTranslate] = useState(false);
  const [saving, setSaving] = useState(false);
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

  const goBack = () => navigate('/content/categories');

  const loadDraft = useCallback(
    (currentLang: string): CategoryEditProps | null => {
      const raw = localStorage.getItem(getDraftKey(categoryId, currentLang, isCreateMode));
      if (!raw) return null;
      try {
        return JSON.parse(raw) as CategoryEditProps;
      } catch {
        // 本地草稿格式损坏时忽略并回退服务端数据
        return null;
      }
    },
    [categoryId, isCreateMode],
  );

  const saveDraft = (formData: CategoryEditProps) => {
    localStorage.setItem(
      getDraftKey(categoryId, formData.lang, isCreateMode),
      JSON.stringify(formData),
    );
  };

  const clearDraft = (currentLang: string) => {
    localStorage.removeItem(getDraftKey(categoryId, currentLang, isCreateMode));
  };

  const applyFormValues = (values: Partial<CategoryEditProps>) => {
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

  const getFormValues = (): CategoryEditProps => {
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

  // 内容模型变化时拉取字段定义，驱动动态字段表单
  useEffect(() => {
    if (!contentModelId) {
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
  }, [contentModelId]);

  const fetchCategory = useCallback(
    async (currentLang: string) => {
      if (isCreateMode || !categoryId) return;
      try {
        const item = await apiClient.categoryService.Get({ id: categoryId });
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

        const base: Partial<CategoryEditProps> = {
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
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [isCreateMode, categoryId],
  );

  useEffect(() => {
    (async () => {
      try {
        const resp = await fetchListLanguages(new PaginationQuery({ orderBy: ['sortOrder'] }));
        setLanguageOptions(
          resp.items?.map((l: { nativeName?: string; languageCode?: string }) => ({
            label: l.nativeName || '',
            value: l.languageCode || '',
          })) || [],
        );
      } catch (error) {
        console.error('Failed to load language list:', error);
        message.error(t('loadLanguageFailed'));
      }
      try {
        const models = await fetchListContentModels(
          new PaginationQuery({ paging: { page: 1, pageSize: 100 } }),
        );
        setContentModelOptions(
          models.items?.map(
            (m: { id?: string; name?: string; translations?: Array<{ name?: string }> }) => ({
              label: m.translations?.[0]?.name || m.name || `Model #${m.id}`,
              value: m.id ?? '',
            }),
          ) || [],
        );
      } catch (error) {
        console.error('Failed to load content models:', error);
      }
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  useEffect(() => {
    const timer = setTimeout(() => {
      setLang(initLang);
      if (isCreateMode) {
        const draft = loadDraft(initLang);
        applyFormValues(draft ?? { ...EMPTY_FORM, lang: initLang });
      } else {
        fetchCategory(initLang);
      }
    }, 0);
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initLang, isCreateMode, categoryId]);

  const handleLanguageChange = async (newLang: string) => {
    setLang(newLang);
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev);
      next.set('lang', newLang);
      return next;
    });
    if (!isCreateMode) {
      await fetchCategory(newLang);
    } else {
      const draft = loadDraft(newLang);
      applyFormValues(draft ?? { ...EMPTY_FORM, lang: newLang });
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

  const handlePublish = async () => {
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
      goBack();
    } catch (error) {
      console.error('Failed to publish category:', error);
      message.error(t('publishFailed'));
    } finally {
      setSaving(false);
    }
  };

  const isZh = (i18n.language || '').startsWith('zh');

  return (
    <ContentContainer heightMode="fixed" padding="0" bottomMargin={0}>
      <Form
        form={form}
        layout="vertical"
        style={{ height: '100%', display: 'flex', flexDirection: 'column', overflow: 'hidden' }}
        initialValues={{ sortOrder: 0, isNav: false }}
      >
        {/* 单行沉浸式编辑顶栏 */}
        <div
          style={{
            alignItems: 'center',
            background: 'var(--ant-color-bg-container)',
            borderBottom: '1px solid var(--ant-color-split)',
            display: 'flex',
            flexShrink: 0,
            gap: 10,
            padding: '10px 16px',
            position: 'relative',
            zIndex: 2,
          }}
        >
          <Button
            type="text"
            icon={<ArrowLeftOutlined />}
            onClick={goBack}
            style={{ flexShrink: 0 }}
          />
          <Divider type="vertical" style={{ margin: 0, height: 18, flexShrink: 0 }} />
          <Form.Item name="name" noStyle>
            <Input
              placeholder={t('namePlaceholder')}
              variant="borderless"
              style={{
                flex: 1,
                fontSize: 16,
                fontWeight: 600,
                minWidth: 160,
                paddingInline: 6,
              }}
            />
          </Form.Item>
          <div style={{ alignItems: 'center', display: 'flex', flexShrink: 0, gap: 8 }}>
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
            <Button size="small" onClick={handleSaveDraft}>
              {t('saveDraft')}
            </Button>
            <Button size="small" type="primary" loading={saving} onClick={handlePublish}>
              {t('publish')}
            </Button>
          </div>
        </div>

        {/* 主体：居中分组卡片 */}
        <div
          style={{
            flex: 1,
            minHeight: 0,
            overflowX: 'hidden',
            overflowY: 'auto',
            padding: '20px 24px 32px',
          }}
        >
          <div
            style={{
              display: 'flex',
              flexDirection: 'column',
              gap: 16,
              margin: '0 auto',
              maxWidth: 880,
              width: '100%',
            }}
          >
            {/* 基础信息 */}
            <Card
              size="small"
              title={isZh ? '基础信息' : 'Basic Info'}
              styles={{ body: { padding: '18px 20px 8px' } }}
            >
              <Row gutter={16}>
                <Col xs={24} sm={12}>
                  <Form.Item
                    name="slug"
                    label={t('slug')}
                    rules={[{ required: true, message: t('requiredSlug') }]}
                  >
                    <Input placeholder={t('slugPlaceholder')} allowClear />
                  </Form.Item>
                </Col>
                <Col xs={24} sm={12}>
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
                <Input.TextArea rows={4} placeholder={t('descriptionPlaceholder')} />
              </Form.Item>
            </Card>

            {/* 显示设置与内容模型 */}
            <Card
              size="small"
              title={isZh ? '显示与模型' : 'Display & Model'}
              styles={{ body: { padding: '18px 20px 12px' } }}
            >
              <Row gutter={16}>
                <Col xs={24} sm={12}>
                  <Form.Item name="status" label={t('status')}>
                    <Select
                      options={categoryStatusOptions(t)}
                      placeholder={t('statusPlaceholder')}
                      allowClear
                    />
                  </Form.Item>
                </Col>
                <Col xs={24} sm={12}>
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
                <Col xs={24} sm={12}>
                  <Form.Item name="sortOrder" label={t('sortOrder')} style={{ marginBottom: 8 }}>
                    <InputNumber min={0} precision={0} style={{ width: '100%' }} />
                  </Form.Item>
                </Col>
                <Col xs={24} sm={12}>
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

              {/* 动态字段表单：由绑定的内容模型字段定义驱动 */}
              {fieldDefinitions.length > 0 && (
                <>
                  <Divider style={{ margin: '12px 0' }} />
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
            </Card>
          </div>
        </div>
      </Form>
    </ContentContainer>
  );
};

export default CategoryEditPage;
