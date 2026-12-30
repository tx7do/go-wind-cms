import { useCallback, useEffect, useState } from 'react';
import {
  App,
  Button,
  Col,
  ColorPicker,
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
import { TranslationOutlined } from '@ant-design/icons';
import { Icon } from '@iconify/react';
import { useTranslation } from 'react-i18next';

import { apiClient } from '@/api/client';
import { PaginationQuery } from '@/core';
import AiGenerateButton from '@/components/common/AiGenerateButton';
import { useCreateTag, useTranslate, useUpdateTag } from '@/api/hooks/tag';
import { fetchListLanguages } from '@/api/hooks/language';
import { getIconName, tagStatusOptions } from '../constants';

interface TagFormData {
  id?: string;
  name: string;
  slug: string;
  description: string;
  lang: string;
  color?: string;
  icon?: string;
  group?: string;
  sortOrder: number;
  isFeatured: boolean;
  status?: string;
}

interface LanguageOption {
  label: string;
  value: string;
  hasTranslation?: boolean;
}

export interface TagDrawerProps {
  open: boolean;
  /** 为空时为创建模式，否则为编辑模式 */
  tagId?: string | null;
  initialLang?: string;
  onClose: () => void;
  onSuccess: () => void;
}

function getDraftKey(tagId: string | null | undefined, lang: string) {
  return tagId ? `tag-draft-edit-${tagId}-${lang}` : `tag-draft-create-${lang}`;
}

/**
 * 标签创建/编辑抽屉：原地操作不离开列表，含实时颜色/图标预览与多语言切换。
 */
export default function TagDrawer({
  open,
  tagId,
  initialLang = 'zh-CN',
  onClose,
  onSuccess,
}: TagDrawerProps) {
  const { t } = useTranslation('tag');
  const { message } = App.useApp();
  const [form] = Form.useForm();

  const isCreateMode = !tagId;
  const [lang, setLang] = useState(initialLang);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [needTranslate, setNeedTranslate] = useState(false);
  const [languageOptions, setLanguageOptions] = useState<LanguageOption[]>([]);

  const translateMutation = useTranslate();
  const createMutation = useCreateTag();
  const updateMutation = useUpdateTag();

  const iconValue = Form.useWatch('icon', form) as string | undefined;
  const colorValue = Form.useWatch('color', form) as string | undefined;
  const nameValue = Form.useWatch('name', form) as string | undefined;

  const loadDraft = useCallback(
    (currentLang: string): Partial<TagFormData> | null => {
      const raw = localStorage.getItem(getDraftKey(tagId, currentLang));
      if (!raw) return null;
      try {
        return JSON.parse(raw) as Partial<TagFormData>;
      } catch {
        // 本地草稿 JSON 损坏时忽略并回退服务端/空表单
        return null;
      }
    },
    [tagId],
  );

  const saveDraft = (data: TagFormData) => {
    localStorage.setItem(getDraftKey(tagId, data.lang), JSON.stringify(data));
  };

  const clearDraft = (currentLang: string) => {
    localStorage.removeItem(getDraftKey(tagId, currentLang));
  };

  const applyFormValues = (values: Partial<TagFormData>) => {
    form.setFieldsValue({
      name: values.name ?? '',
      slug: values.slug ?? '',
      color: values.color,
      icon: values.icon,
      group: values.group,
      status: values.status,
      sortOrder: values.sortOrder ?? 0,
      isFeatured: values.isFeatured ?? false,
      description: values.description ?? '',
    });
  };

  const getFormValues = (): TagFormData => {
    const v = form.getFieldsValue();
    return {
      id: tagId ?? undefined,
      name: v.name ?? '',
      slug: v.slug ?? '',
      description: v.description ?? '',
      lang,
      color: v.color,
      icon: v.icon,
      group: v.group,
      sortOrder: v.sortOrder ?? 0,
      isFeatured: v.isFeatured ?? false,
      status: v.status,
    };
  };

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
    })();
    return () => {
      cancelled = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  const fetchTag = useCallback(
    async (targetId: string, currentLang: string) => {
      setLoading(true);
      try {
        const item = await apiClient.tagService.Get({ id: targetId });
        if (!item?.translations?.length) {
          throw new Error('No translations found for tag');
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

        const base: Partial<TagFormData> = {
          id: item.id,
          color: item.color ?? undefined,
          icon: item.icon ?? undefined,
          group: item.group ?? undefined,
          sortOrder: item.sortOrder ?? 0,
          isFeatured: item.isFeatured ?? false,
          status: item.status,
          name: langItem.name || '',
          slug: langItem.slug || '',
          description: langItem.description || '',
        };

        const draft = loadDraft(currentLang);
        applyFormValues(draft ?? base);
        if (missing) message.info(t('translationNotExists'));
      } catch (error) {
        console.error('Failed to load tag:', error);
        message.error(t('loadFailed'));
      } finally {
        setLoading(false);
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [loadDraft],
  );

  useEffect(() => {
    if (!open) return;
    const timer = setTimeout(() => {
      setLang(initialLang);
      setNeedTranslate(false);
      if (isCreateMode) {
        const draft = loadDraft(initialLang);
        applyFormValues(draft ?? { sortOrder: 0, isFeatured: false });
      } else if (tagId) {
        fetchTag(tagId, initialLang);
      }
    }, 0);
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, tagId, initialLang]);

  const handleLanguageChange = async (newLang: string) => {
    setLang(newLang);
    if (!isCreateMode && tagId) {
      await fetchTag(tagId, newLang);
    } else {
      const draft = loadDraft(newLang);
      applyFormValues(draft ?? { sortOrder: 0, isFeatured: false });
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
      const data = {
        color: values.color,
        icon: values.icon,
        group: values.group,
        sortOrder: values.sortOrder,
        isFeatured: values.isFeatured,
        status: values.status || 'TAG_STATUS_ACTIVE',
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
        await createMutation.mutateAsync({
          data: data as Parameters<typeof createMutation.mutateAsync>[0]['data'],
        });
      } else {
        await updateMutation.mutateAsync({
          id: values.id || '0',
          data: data as Parameters<typeof updateMutation.mutateAsync>[0]['data'],
          excludeMaskKeys: ['translations'],
        });
      }

      clearDraft(lang);
      message.success(t('publishSuccess'));
      onSuccess();
    } catch (error) {
      console.error('Failed to save tag:', error);
      message.error(t('publishFailed'));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Drawer
      open={open}
      onClose={onClose}
      width={560}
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
          initialValues={{ sortOrder: 0, isFeatured: false }}
        >
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="name"
                label={t('name')}
                rules={[{ required: true, message: t('requiredName') }]}
              >
                <Input placeholder={t('namePlaceholder')} allowClear />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="slug"
                label={t('slug')}
                rules={[{ required: true, message: t('requiredSlug') }]}
              >
                <Input placeholder={t('slugPlaceholder')} allowClear />
              </Form.Item>
            </Col>
          </Row>

          <Row gutter={16}>
            <Col span={12}>
              <Form.Item name="color" label={t('color')}>
                <Space.Compact style={{ width: '100%' }}>
                  <Input
                    placeholder={t('colorPlaceholder')}
                    allowClear
                    value={colorValue}
                    onChange={(e) => form.setFieldValue('color', e.target.value)}
                    style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace' }}
                  />
                  <ColorPicker
                    value={colorValue || '#3b82f6'}
                    onChange={(_, hex) => form.setFieldValue('color', hex)}
                  />
                </Space.Compact>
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
                        icon={getIconName(iconValue)}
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
              <Form.Item name="group" label={t('group')}>
                <Input placeholder={t('groupPlaceholder')} allowClear />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="status" label={t('status')}>
                <Select
                  options={tagStatusOptions(t)}
                  placeholder={t('statusPlaceholder')}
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
                  {t('isFeatured')}
                </span>
                <Form.Item name="isFeatured" valuePropName="checked" noStyle>
                  <Switch size="small" />
                </Form.Item>
              </div>
            </Col>
          </Row>
        </Form>
      </Spin>
    </Drawer>
  );
}
