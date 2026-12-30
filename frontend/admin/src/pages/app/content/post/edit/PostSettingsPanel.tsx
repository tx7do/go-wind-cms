import { useEffect, useState } from 'react';
import {
  Button,
  Col,
  Collapse,
  DatePicker,
  Form,
  Input,
  InputNumber,
  Row,
  Select,
  Skeleton,
  Switch,
} from 'antd';
import CustomFieldsEditor from '@/components/content/CustomFieldsEditor';
import { fetchListFieldDefinitions } from '@/api/hooks/content-model';
import { apiClient } from '@/api/client';
import dayjs, { type Dayjs } from 'dayjs';
import { useTranslation } from 'react-i18next';

import AiGenerateButton from '@/components/common/AiGenerateButton';
import PostImageField from './PostImageField';
import type { PostEditProps, SeoMetaForm } from './types';

const SENTENCE_END_REGEX = /[。！？；.!?;]/g;

/**
 * 与后端 summary.GenerateSummaryByRule 对齐的摘要生成：
 * 剥离HTML/Markdown语法 → 合并空白 → 按句子边界截断（100字）→ 补省略号
 */
export function generateSummary(content: string, maxLength = 100, fallback = ''): string {
  let text = content.replace(/<[^>]+>/g, ' ');
  text = text.replace(/```[\s\S]*?```/g, ' ');
  text = text.replace(/`[^`]*`/g, ' ');
  text = text.replace(/!\[[^\]]*\]\([^)]*\)/g, ' ');
  text = text.replace(/\[([^\]]*)\]\([^)]*\)/g, '$1');
  text = text.replace(/^[ \t]{0,3}#{1,6}[ \t]+/gm, '');
  text = text.replace(/^[ \t]*>[ \t]?/gm, '');
  text = text.replace(/^[ \t]*([-*_][ \t]*){3,}$/gm, ' ');
  text = text.replace(/^[ \t]*[-+*][ \t]+/gm, '');
  text = text.replace(/^[ \t]*\d+\.[ \t]+/gm, '');
  text = text.replace(/\|/g, ' ');
  text = text.replace(/[*_~]+/g, '');
  text = text.replace(/\s+/g, ' ').trim();

  if (!text) {
    return fallback;
  }

  const runes = Array.from(text);
  if (runes.length <= maxLength) {
    return text;
  }

  const truncated = runes.slice(0, maxLength).join('');
  const ends = [...truncated.matchAll(new RegExp(SENTENCE_END_REGEX.source, 'g'))];
  if (ends.length === 0) {
    return `${truncated}...`;
  }
  const lastEnd = ends[ends.length - 1]!;
  return `${truncated.slice(0, (lastEnd.index ?? -1) + 1)}...`;
}

interface PostSettingsPanelProps {
  formData: PostEditProps;
  patch: (p: Partial<PostEditProps>) => void;
  categoryOptions: { label: string; value: string }[];
  categoryOptionsLoading: boolean;
}

const compactItemStyle: React.CSSProperties = { marginBottom: 12 };

const toggleRowStyle: React.CSSProperties = {
  alignItems: 'center',
  background: 'var(--ant-color-fill-quaternary)',
  borderRadius: 8,
  display: 'flex',
  justifyContent: 'space-between',
  padding: '8px 10px',
};

/**
 * 右栏设置面板：紧凑分区布局，分类常驻顶部 + 基础/媒体与高级/SEO/自定义字段折叠
 */
const PostSettingsPanel = ({
  formData,
  patch,
  categoryOptions,
  categoryOptionsLoading,
}: PostSettingsPanelProps) => {
  const { t } = useTranslation('post');
  const seo: SeoMetaForm = formData.seo ?? {};

  // 自定义字段：按首个分类绑定的内容模型解析字段定义（无绑定模型则不渲染组）
  const [modelFields, setModelFields] = useState<
    Array<Partial<import('@/api/generated/admin/service/v1').contentservicev1_FieldDefinition>>
  >([]);
  const [fieldsLoading, setFieldsLoading] = useState(false);
  const firstCategoryId = formData.categoryIds?.[0];

  useEffect(() => {
    let cancelled = false;
    (async () => {
      if (!firstCategoryId) {
        if (!cancelled) setModelFields([]);
        return;
      }
      if (!cancelled) setFieldsLoading(true);
      try {
        const cat = await apiClient.categoryService.Get({ id: firstCategoryId });
        const modelId = cat.contentModelId;
        if (!modelId) {
          if (!cancelled) setModelFields([]);
          return;
        }
        const resp = await fetchListFieldDefinitions({ contentModelId: modelId });
        if (!cancelled) setModelFields(resp.items ?? []);
      } catch (error) {
        console.error('Load post model fields failed:', error);
        if (!cancelled) setModelFields([]);
      } finally {
        if (!cancelled) setFieldsLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [firstCategoryId]);

  const patchSeo = (p: Partial<SeoMetaForm>) => {
    patch({ seo: { ...seo, ...p } });
  };

  const publishTimeValue: Dayjs | null = formData.publishTime
    ? dayjs(formData.publishTime)
    : null;

  const collapseItems = [
    {
      key: 'base',
      label: t('settingsGroupBase'),
      children: (
        <Form layout="vertical" size="small">
          <Form.Item label={t('code')} style={compactItemStyle}>
            <Input
              value={formData.code}
              placeholder={t('codePlaceholder')}
              allowClear
              onChange={(e) => patch({ code: e.target.value })}
            />
          </Form.Item>

          <Form.Item label={t('slug')} style={compactItemStyle}>
            <Input
              value={formData.slug}
              placeholder={t('slugPlaceholder')}
              allowClear
              onChange={(e) => patch({ slug: e.target.value })}
            />
          </Form.Item>

          <Form.Item
            style={{ marginBottom: 4 }}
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
                <span style={{ whiteSpace: 'nowrap' }}>{t('summary')}</span>
                <span style={{ alignItems: 'center', display: 'inline-flex', gap: 6 }}>
                  <AiGenerateButton
                    scene="POST_SUMMARY"
                    defaultTopic={formData.title}
                    context={
                      formData.content ? generateSummary(formData.content || '', 1200) : undefined
                    }
                    onGenerate={(content) => patch({ summary: content })}
                  />
                  <Button
                    size="small"
                    type="link"
                    style={{ padding: '0 2px', fontSize: 12 }}
                    disabled={!formData.content}
                    onClick={() =>
                      patch({
                        summary: generateSummary(formData.content || '', 100, t('noSummaryFallback')),
                      })
                    }
                  >
                    {t('autoSummary')}
                  </Button>
                </span>
              </div>
            }
          >
            <Input.TextArea
              rows={3}
              value={formData.summary}
              placeholder={t('summaryPlaceholder')}
              onChange={(e) => patch({ summary: e.target.value })}
            />
          </Form.Item>
        </Form>
      ),
    },
    {
      key: 'media',
      label: t('settingsGroupMedia'),
      children: (
        <Form layout="vertical" size="small">
          <Form.Item
            style={compactItemStyle}
            label={
              <span>
                {t('thumbnail')}{' '}
                <span style={{ fontSize: 11, color: 'var(--ant-color-text-quaternary)' }}>
                  {t('thumbnailSharedHint')}
                </span>
              </span>
            }
          >
            <PostImageField value={formData.thumbnail} onChange={(v) => patch({ thumbnail: v })} />
          </Form.Item>

          <Row gutter={8}>
            <Col span={14}>
              <Form.Item label={t('publishTime')} style={compactItemStyle}>
                <DatePicker
                  showTime
                  style={{ width: '100%' }}
                  value={publishTimeValue}
                  onChange={(value) =>
                    patch({ publishTime: value ? value.toISOString() : undefined })
                  }
                />
              </Form.Item>
            </Col>
            <Col span={10}>
              <Form.Item
                label={<span style={{ whiteSpace: 'nowrap' }}>{t('sortOrder')}</span>}
                style={compactItemStyle}
              >
                <InputNumber
                  min={0}
                  precision={0}
                  style={{ width: '100%' }}
                  value={formData.sortOrder}
                  onChange={(v) => patch({ sortOrder: typeof v === 'number' ? v : 0 })}
                />
              </Form.Item>
            </Col>
          </Row>

          {/* 开关改为双列紧凑卡片，节省垂直空间让 SEO 组更早可见 */}
          <Row gutter={8} style={{ marginTop: 2 }}>
            <Col span={12}>
              <div style={toggleRowStyle}>
                <span style={{ fontSize: 12, color: 'var(--ant-color-text-secondary)' }}>
                  {t('isFeatured')}
                </span>
                <Switch
                  size="small"
                  checked={formData.isFeatured ?? false}
                  onChange={(checked) => patch({ isFeatured: checked })}
                />
              </div>
            </Col>
            <Col span={12}>
              <div style={toggleRowStyle}>
                <span style={{ fontSize: 12, color: 'var(--ant-color-text-secondary)' }}>
                  {t('disallowComment')}
                </span>
                <Switch
                  size="small"
                  checked={formData.disallowComment ?? false}
                  onChange={(checked) => patch({ disallowComment: checked })}
                />
              </div>
            </Col>
          </Row>
        </Form>
      ),
    },
    {
      key: 'seo',
      label: t('seoGroup'),
      children: (
        <Form layout="vertical" size="small">
          <Form.Item label={t('seoTitle')} style={compactItemStyle}>
            <Input
              value={seo.seoTitle}
              allowClear
              onChange={(e) => patchSeo({ seoTitle: e.target.value })}
            />
          </Form.Item>

          <Form.Item label={t('seoMetaKeywords')} style={compactItemStyle}>
            <Input
              value={seo.metaKeywords}
              allowClear
              onChange={(e) => patchSeo({ metaKeywords: e.target.value })}
            />
          </Form.Item>

          <Form.Item label={t('seoMetaDescription')} style={compactItemStyle}>
            <Input.TextArea
              rows={2}
              value={seo.metaDescription}
              onChange={(e) => patchSeo({ metaDescription: e.target.value })}
            />
          </Form.Item>

          <Form.Item label={t('seoOgTitle')} style={compactItemStyle}>
            <Input
              value={seo.ogTitle}
              allowClear
              onChange={(e) => patchSeo({ ogTitle: e.target.value })}
            />
          </Form.Item>

          <Form.Item label={t('seoOgDescription')} style={compactItemStyle}>
            <Input.TextArea
              rows={2}
              value={seo.ogDescription}
              onChange={(e) => patchSeo({ ogDescription: e.target.value })}
            />
          </Form.Item>

          <Form.Item label={t('seoOgImage')} style={compactItemStyle}>
            <PostImageField value={seo.ogImage} onChange={(v) => patchSeo({ ogImage: v })} />
          </Form.Item>

          <Form.Item label={t('seoCanonicalUrl')} style={{ marginBottom: 4 }}>
            <Input
              value={seo.canonicalUrl}
              allowClear
              onChange={(e) => patchSeo({ canonicalUrl: e.target.value })}
            />
          </Form.Item>
        </Form>
      ),
    },
  ];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {/* 分类（必选项，常驻侧栏顶部，不随手风琴收起） */}
      <Form layout="vertical" size="small" style={{ marginBottom: 0 }}>
        <Form.Item label={t('category')} required style={{ marginBottom: 4 }}>
          <Select
            mode="multiple"
            maxTagCount="responsive"
            value={formData.categoryIds}
            options={categoryOptions}
            loading={categoryOptionsLoading}
            placeholder={t('categoryPlaceholder')}
            allowClear
            onChange={(v) => patch({ categoryIds: v })}
          />
        </Form.Item>
      </Form>

      <Collapse
        ghost
        size="small"
        defaultActiveKey={['base', 'media']}
        items={[
          ...collapseItems,
          ...(modelFields.length > 0 || fieldsLoading
            ? [
                {
                  key: 'customFields',
                  label: t('customFieldsGroup'),
                  children: fieldsLoading ? (
                    <Skeleton active paragraph={{ rows: 3 }} />
                  ) : (
                    <CustomFieldsEditor
                      fields={modelFields}
                      value={formData.customFields as Record<string, string> | undefined}
                      onChange={(next) => patch({ customFields: next })}
                    />
                  ),
                },
              ]
            : []),
        ]}
      />
    </div>
  );
};

export default PostSettingsPanel;
