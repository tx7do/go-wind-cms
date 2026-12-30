import { useEffect, useMemo, useRef, useState } from 'react';
import {
  Button,
  Col,
  Collapse,
  Divider,
  Drawer,
  Empty,
  Input,
  InputNumber,
  Row,
  Select,
  Space,
  Switch,
  Tag,
} from 'antd';
import {
  ArrowDownOutlined,
  ArrowUpOutlined,
  DeleteOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

import {
  useCreateContentModel,
  useUpdateContentModel,
  fieldTypeOptions,
  RELATION_ENTITY_TYPES,
} from '@/api/hooks/content-model';
import { useListComponentDefinitions } from '@/api/hooks/component-definition';

interface FieldPanel {
  clientKey: string;
  name: string;
  type: string;
  label: string;
  description: string;
  placeholder: string;
  isRequired: boolean;
  validationRegex: string;
  sortOrder: number;
  hasRelationConfig: boolean;
  relationTargetEntityType: string;
  relationAllowCrossTenant: boolean;
  relationFilterCategoryId: string;
  optionsJson: string;
  hasComponentConfig: boolean;
  componentCode: string;
  componentRepeatable: boolean;
  allowedComponentCodes: string[];
}

interface ModelFormData {
  id: string;
  name: string;
  code: string;
  description: string;
  sortOrder: number;
  fields: FieldPanel[];
}

interface ContentModelDrawerProps {
  open: boolean;
  data?: {
    id?: string;
    name?: string;
    code?: string;
    description?: string;
    sortOrder?: number;
    fields?: Array<Record<string, unknown>>;
  } | null;
  onClose: () => void;
  onSuccess: () => void;
}

const FIELD_TYPE_COLOR: Record<string, string> = {
  FIELD_TYPE_TEXT: 'blue',
  FIELD_TYPE_NUMBER: 'green',
  FIELD_TYPE_RICHTEXT: 'purple',
  FIELD_TYPE_IMAGE: 'orange',
  FIELD_TYPE_FILE: 'cyan',
  FIELD_TYPE_SELECT: 'geekblue',
  FIELD_TYPE_RELATION: 'magenta',
  FIELD_TYPE_COMPONENT: 'gold',
  FIELD_TYPE_DYNAMIC_ZONE: 'volcano',
};

function parseOptionsJson(json: string | undefined): Record<string, string> {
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

let fieldCounter = 0;

function makeEmptyField(nextSort = 0): FieldPanel {
  fieldCounter += 1;
  return {
    clientKey: `field-${fieldCounter}`,
    name: '',
    type: 'FIELD_TYPE_TEXT',
    label: '',
    description: '',
    placeholder: '',
    isRequired: false,
    validationRegex: '',
    sortOrder: nextSort,
    hasRelationConfig: false,
    relationTargetEntityType: '',
    relationAllowCrossTenant: false,
    relationFilterCategoryId: '',
    optionsJson: '{}',
    hasComponentConfig: false,
    componentCode: '',
    componentRepeatable: false,
    allowedComponentCodes: [],
  };
}

const monoStyle: React.CSSProperties = {
  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
};

const fieldLabelStyle: React.CSSProperties = {
  color: 'var(--ant-color-text-secondary)',
  fontSize: 12,
  marginBottom: 4,
};

/**
 * 内容模型编辑抽屉：通透分组布局 + 字段构建器（快捷排序、类型徽章、必填标记）。
 */
const ContentModelDrawer: React.FC<ContentModelDrawerProps> = ({
  open,
  data,
  onClose,
  onSuccess,
}) => {
  const { t, i18n } = useTranslation('content-model');
  const isZh = (i18n.language || '').startsWith('zh');

  const [saving, setSaving] = useState(false);
  const [formData, setFormData] = useState<ModelFormData>({
    id: '0',
    name: '',
    code: '',
    description: '',
    sortOrder: 0,
    fields: [],
  });
  const [activeKeys, setActiveKeys] = useState<string[]>([]);

  const isEdit = Boolean(formData.id && formData.id !== '0');

  const typeOptions = useMemo(() => fieldTypeOptions(t), [t]);
  const typeLabelMap = useMemo(
    () => Object.fromEntries(typeOptions.map((o) => [String(o.value), String(o.label)])),
    [typeOptions],
  );

  const setField = (clientKey: string, patch: Partial<FieldPanel>) => {
    setFormData((prev) => ({
      ...prev,
      fields: prev.fields.map((f) =>
        f.clientKey === clientKey ? { ...f, ...patch } : f,
      ),
    }));
  };

  const addField = () => {
    const f = makeEmptyField(formData.fields.length + 1);
    setFormData((prev) => ({ ...prev, fields: [...prev.fields, f] }));
    setActiveKeys((prev) => [...prev, f.clientKey]);
  };

  const removeField = (clientKey: string) => {
    setFormData((prev) => ({
      ...prev,
      fields: prev.fields.filter((f) => f.clientKey !== clientKey),
    }));
    setActiveKeys((prev) => prev.filter((k) => k !== clientKey));
  };

  const moveField = (index: number, delta: -1 | 1) => {
    const target = index + delta;
    setFormData((prev) => {
      if (target < 0 || target >= prev.fields.length) return prev;
      const next = [...prev.fields];
      const [moved] = next.splice(index, 1);
      next.splice(target, 0, moved);
      return {
        ...prev,
        fields: next.map((item, idx) => ({ ...item, sortOrder: idx + 1 })),
      };
    });
  };

  const allExpanded =
    formData.fields.length > 0 && activeKeys.length === formData.fields.length;

  useEffect(() => {
    if (!open) return;
    const timer = setTimeout(() => {
      setActiveKeys([]);
      if (data?.id) {
        setFormData({
          id: data.id ?? '0',
          name: data.name ?? '',
          code: data.code ?? '',
          description: data.description ?? '',
          sortOrder: data.sortOrder ?? 0,
          fields: (data.fields ?? []).map((f, idx) => {
            fieldCounter += 1;
            const rel = f.relationConfig as
              | { targetEntityType?: string; allowCrossTenant?: boolean; filterCategoryId?: string }
              | undefined;
            const comp = f.componentConfig as
              | { componentCode?: string; repeatable?: boolean; allowedComponentCodes?: string[] }
              | undefined;
            return {
              clientKey: `field-${fieldCounter}`,
              name: String(f.name ?? ''),
              type: String(f.type ?? 'FIELD_TYPE_TEXT'),
              label: String(f.label ?? ''),
              description: String(f.description ?? ''),
              placeholder: String(f.placeholder ?? ''),
              isRequired: Boolean(f.isRequired),
              validationRegex: String(f.validationRegex ?? ''),
              sortOrder: Number(f.sortOrder ?? idx + 1),
              hasRelationConfig: Boolean(rel),
              relationTargetEntityType: rel?.targetEntityType ?? '',
              relationAllowCrossTenant: Boolean(rel?.allowCrossTenant),
              relationFilterCategoryId: rel?.filterCategoryId ?? '',
              optionsJson: f.options ? JSON.stringify(f.options) : '{}',
              hasComponentConfig: Boolean(comp),
              componentCode: comp?.componentCode ?? '',
              componentRepeatable: Boolean(comp?.repeatable),
              allowedComponentCodes: comp?.allowedComponentCodes ?? [],
            };
          }),
        });
      } else {
        setFormData({ id: '0', name: '', code: '', description: '', sortOrder: 0, fields: [] });
      }
    }, 0);
    return () => clearTimeout(timer);
  }, [open, data]);

  const componentListQuery = useListComponentDefinitions();
  const componentOptions = componentListQuery.data?.items;

  const createMutation = useCreateContentModel();
  const updateMutation = useUpdateContentModel();
  const createMutationRef = useRef(createMutation);
  const updateMutationRef = useRef(updateMutation);
  useEffect(() => {
    createMutationRef.current = createMutation;
    updateMutationRef.current = updateMutation;
  }, [createMutation, updateMutation]);

  const handleSubmit = async () => {
    setSaving(true);
    try {
      const fieldsPayload = formData.fields.map((f, idx) => {
        const field: Record<string, unknown> = {
          name: f.name,
          type: f.type,
          label: f.label,
          description: f.description,
          placeholder: f.placeholder,
          isRequired: f.isRequired,
          validationRegex: f.validationRegex,
          sortOrder: f.sortOrder || idx + 1,
        };
        if (f.type === 'FIELD_TYPE_SELECT') {
          field.options = parseOptionsJson(f.optionsJson);
        }
        if (f.type === 'FIELD_TYPE_RELATION' && f.hasRelationConfig) {
          field.relationConfig = {
            targetEntityType: f.relationTargetEntityType,
            allowCrossTenant: f.relationAllowCrossTenant,
            filterCategoryId: f.relationFilterCategoryId,
          };
        }
        if (
          (f.type === 'FIELD_TYPE_COMPONENT' || f.type === 'FIELD_TYPE_DYNAMIC_ZONE') &&
          f.hasComponentConfig
        ) {
          field.componentConfig = {
            componentCode: f.componentCode,
            repeatable: f.componentRepeatable,
            allowedComponentCodes: f.allowedComponentCodes,
          };
        }
        return field;
      });

      const payload: Record<string, unknown> = {
        name: formData.name,
        code: formData.code,
        description: formData.description,
        sortOrder: formData.sortOrder,
        fields: fieldsPayload,
      };

      if (isEdit) {
        await updateMutationRef.current.mutateAsync({ id: formData.id, values: payload });
      } else {
        await createMutationRef.current.mutateAsync(payload);
      }
      onSuccess();
      onClose();
    } catch (error) {
      console.error('save content model failed:', error);
    } finally {
      setSaving(false);
    }
  };

  const updateBase = (patch: Partial<ModelFormData>) => {
    setFormData((prev) => ({ ...prev, ...patch }));
  };

  return (
    <Drawer
      title={
        <Space size={10}>
          <span>{isEdit ? t('editTitle') : t('createTitle')}</span>
          {isEdit && formData.code && (
            <Tag
              style={{
                ...monoStyle,
                borderRadius: 6,
                fontSize: 11,
                fontWeight: 400,
                marginInlineEnd: 0,
              }}
            >
              {formData.code}
            </Tag>
          )}
        </Space>
      }
      width={720}
      open={open}
      onClose={onClose}
      destroyOnHidden
      styles={{
        body: { padding: '20px 24px' },
        footer: { padding: '12px 24px' },
      }}
      footer={
        <div
          style={{
            alignItems: 'center',
            display: 'flex',
            justifyContent: 'space-between',
            width: '100%',
          }}
        >
          <span style={{ color: 'var(--ant-color-text-secondary)', fontSize: 12 }}>
            {isZh ? `共 ${formData.fields.length} 个字段` : `${formData.fields.length} fields`}
          </span>
          <Space size={8}>
            <Button onClick={onClose}>{t('common:button.cancel')}</Button>
            <Button type="primary" loading={saving} onClick={handleSubmit}>
              {t('common:button.submit')}
            </Button>
          </Space>
        </div>
      }
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        {/* 基础信息卡片（轻描边通透层） */}
        <div
          style={{
            border: '1px solid var(--ant-color-border-secondary)',
            borderRadius: 10,
            display: 'flex',
            flexDirection: 'column',
            gap: 12,
            padding: '14px 16px',
          }}
        >
          <Row gutter={12}>
            <Col span={12}>
              <div style={fieldLabelStyle}>{t('name')}</div>
              <Input
                value={formData.name}
                placeholder={t('name')}
                allowClear
                onChange={(e) => updateBase({ name: e.target.value })}
              />
            </Col>
            <Col span={12}>
              <div style={fieldLabelStyle}>{t('code')}</div>
              <Input
                value={formData.code}
                placeholder={t('code')}
                allowClear
                style={monoStyle}
                onChange={(e) => updateBase({ code: e.target.value })}
              />
            </Col>
          </Row>

          <div>
            <div style={fieldLabelStyle}>{t('description')}</div>
            <Input.TextArea
              rows={2}
              value={formData.description}
              placeholder={t('description')}
              onChange={(e) => updateBase({ description: e.target.value })}
            />
          </div>
        </div>

        <Divider style={{ margin: 0 }} />

        {/* 字段定义标题行 */}
        <div
          style={{
            alignItems: 'center',
            display: 'flex',
            justifyContent: 'space-between',
          }}
        >
          <Space size={8}>
            <span style={{ fontSize: 14, fontWeight: 600 }}>{t('fieldsTitle')}</span>
            <Tag
              style={{
                borderRadius: 999,
                fontSize: 11,
                fontVariantNumeric: 'tabular-nums',
                fontWeight: 400,
                marginInlineEnd: 0,
              }}
            >
              {formData.fields.length}
            </Tag>
          </Space>
          <Space size={8}>
            {formData.fields.length > 0 && (
              <Button
                size="small"
                type="text"
                onClick={() =>
                  setActiveKeys(allExpanded ? [] : formData.fields.map((f) => f.clientKey))
                }
              >
                {allExpanded
                  ? isZh
                    ? '全部收起'
                    : 'Collapse All'
                  : isZh
                    ? '全部展开'
                    : 'Expand All'}
              </Button>
            )}
            <Button size="small" icon={<PlusOutlined />} onClick={addField}>
              {t('addField')}
            </Button>
          </Space>
        </div>

        {/* 字段面板列表 */}
        {formData.fields.length > 0 ? (
          <Collapse
            size="small"
            activeKey={activeKeys}
            onChange={(keys) => setActiveKeys(Array.isArray(keys) ? keys : [keys])}
            items={formData.fields.map((field, index) => ({
              key: field.clientKey,
              label: (
                <div
                  style={{
                    alignItems: 'center',
                    display: 'flex',
                    gap: 8,
                    justifyContent: 'space-between',
                    width: '100%',
                  }}
                >
                  <div
                    style={{
                      alignItems: 'center',
                      display: 'flex',
                      gap: 8,
                      minWidth: 0,
                    }}
                  >
                    <span
                      style={{
                        color: 'var(--ant-color-text-secondary)',
                        fontSize: 11,
                        fontVariantNumeric: 'tabular-nums',
                        width: 22,
                      }}
                    >
                      #{index + 1}
                    </span>
                    <span
                      style={{
                        fontWeight: 500,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                      }}
                    >
                      {field.label || field.name || t('unnamedField')}
                    </span>
                    {field.label && field.name && (
                      <span
                        style={{
                          ...monoStyle,
                          color: 'var(--ant-color-text-secondary)',
                          fontSize: 11,
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {field.name}
                      </span>
                    )}
                    {field.isRequired && (
                      <Tag
                        color="error"
                        style={{
                          borderRadius: 999,
                          fontSize: 10,
                          lineHeight: '15px',
                          marginInlineEnd: 0,
                          paddingInline: 5,
                        }}
                      >
                        {isZh ? '必填' : 'Req'}
                      </Tag>
                    )}
                  </div>

                  <div
                    style={{ alignItems: 'center', display: 'flex', flexShrink: 0, gap: 4 }}
                    onClick={(e) => e.stopPropagation()}
                  >
                    <Tag
                      color={FIELD_TYPE_COLOR[field.type] ?? 'default'}
                      style={{
                        fontSize: 11,
                        lineHeight: '16px',
                        marginInlineEnd: 4,
                        paddingInline: 6,
                      }}
                    >
                      {typeLabelMap[field.type] ?? field.type}
                    </Tag>
                    <Button
                      size="small"
                      type="text"
                      disabled={index === 0}
                      icon={<ArrowUpOutlined style={{ fontSize: 11 }} />}
                      onClick={() => moveField(index, -1)}
                    />
                    <Button
                      size="small"
                      type="text"
                      disabled={index === formData.fields.length - 1}
                      icon={<ArrowDownOutlined style={{ fontSize: 11 }} />}
                      onClick={() => moveField(index, 1)}
                    />
                    <Button
                      danger
                      size="small"
                      type="text"
                      icon={<DeleteOutlined style={{ fontSize: 12 }} />}
                      onClick={() => removeField(field.clientKey)}
                    />
                  </div>
                </div>
              ),
              children: (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10, padding: '2px 0' }}>
                  <Row gutter={12}>
                    <Col span={12}>
                      <div style={fieldLabelStyle}>{t('fieldName')}</div>
                      <Input
                        size="small"
                        value={field.name}
                        placeholder="field_name"
                        style={monoStyle}
                        onChange={(e) => setField(field.clientKey, { name: e.target.value })}
                      />
                    </Col>
                    <Col span={12}>
                      <div style={fieldLabelStyle}>{t('fieldType')}</div>
                      <Select
                        size="small"
                        style={{ width: '100%' }}
                        value={field.type}
                        options={typeOptions}
                        onChange={(v) => setField(field.clientKey, { type: v })}
                      />
                    </Col>
                  </Row>

                  <Row gutter={12} align="bottom">
                    <Col span={12}>
                      <div style={fieldLabelStyle}>{t('fieldLabel')}</div>
                      <Input
                        size="small"
                        value={field.label}
                        placeholder={t('fieldLabel')}
                        onChange={(e) => setField(field.clientKey, { label: e.target.value })}
                      />
                    </Col>
                    <Col span={6}>
                      <div style={fieldLabelStyle}>{t('sortOrder')}</div>
                      <InputNumber
                        size="small"
                        min={0}
                        precision={0}
                        style={{ width: '100%' }}
                        value={field.sortOrder}
                        onChange={(v) => setField(field.clientKey, { sortOrder: v ?? 0 })}
                      />
                    </Col>
                    <Col span={6}>
                      <div
                        style={{
                          alignItems: 'center',
                          border: '1px solid var(--ant-color-border-secondary)',
                          borderRadius: 6,
                          display: 'flex',
                          justifyContent: 'space-between',
                          padding: '3px 8px',
                        }}
                      >
                        <span style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11 }}>
                          {t('fieldIsRequired')}
                        </span>
                        <Switch
                          size="small"
                          checked={field.isRequired}
                          onChange={(v) => setField(field.clientKey, { isRequired: v })}
                        />
                      </div>
                    </Col>
                  </Row>

                  <Row gutter={12}>
                    <Col span={12}>
                      <div style={fieldLabelStyle}>{t('fieldPlaceholder')}</div>
                      <Input
                        size="small"
                        value={field.placeholder}
                        placeholder={t('fieldPlaceholder')}
                        onChange={(e) => setField(field.clientKey, { placeholder: e.target.value })}
                      />
                    </Col>
                    <Col span={12}>
                      <div style={fieldLabelStyle}>{t('fieldValidationRegex')}</div>
                      <Input
                        size="small"
                        value={field.validationRegex}
                        placeholder="^[a-z0-9-]+$"
                        style={monoStyle}
                        onChange={(e) =>
                          setField(field.clientKey, { validationRegex: e.target.value })
                        }
                      />
                    </Col>
                  </Row>

                  <div>
                    <div style={fieldLabelStyle}>{t('fieldDescription')}</div>
                    <Input.TextArea
                      rows={2}
                      size="small"
                      value={field.description}
                      onChange={(e) => setField(field.clientKey, { description: e.target.value })}
                    />
                  </div>

                  {field.type === 'FIELD_TYPE_SELECT' && (
                    <div
                      style={{
                        borderTop: '1px solid var(--ant-color-split)',
                        paddingTop: 10,
                      }}
                    >
                      <div style={fieldLabelStyle}>{t('fieldOptions')} (JSON)</div>
                      <Input.TextArea
                        rows={3}
                        size="small"
                        style={monoStyle}
                        value={field.optionsJson}
                        onChange={(e) => setField(field.clientKey, { optionsJson: e.target.value })}
                      />
                    </div>
                  )}

                  {field.type === 'FIELD_TYPE_RELATION' && (
                    <div
                      style={{
                        borderTop: '1px solid var(--ant-color-split)',
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 10,
                        paddingTop: 10,
                      }}
                    >
                      <Row gutter={12} align="bottom">
                        <Col span={10}>
                          <div style={fieldLabelStyle}>{t('relationTargetEntityType')}</div>
                          <Select
                            size="small"
                            style={{ width: '100%' }}
                            value={field.relationTargetEntityType || undefined}
                            options={RELATION_ENTITY_TYPES}
                            onChange={(v) =>
                              setField(field.clientKey, {
                                hasRelationConfig: true,
                                relationTargetEntityType: v ?? '',
                              })
                            }
                          />
                        </Col>
                        <Col span={7}>
                          <div style={fieldLabelStyle}>{t('relationFilterCategoryId')}</div>
                          <Input
                            size="small"
                            value={field.relationFilterCategoryId}
                            onChange={(e) =>
                              setField(field.clientKey, {
                                hasRelationConfig: true,
                                relationFilterCategoryId: e.target.value,
                              })
                            }
                          />
                        </Col>
                        <Col span={7}>
                          <div
                            style={{
                              alignItems: 'center',
                              border: '1px solid var(--ant-color-border-secondary)',
                              borderRadius: 6,
                              display: 'flex',
                              justifyContent: 'space-between',
                              padding: '3px 8px',
                            }}
                          >
                            <span style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11 }}>
                              {t('relationAllowCrossTenant')}
                            </span>
                            <Switch
                              size="small"
                              checked={field.relationAllowCrossTenant}
                              onChange={(v) =>
                                setField(field.clientKey, {
                                  hasRelationConfig: true,
                                  relationAllowCrossTenant: v,
                                })
                              }
                            />
                          </div>
                        </Col>
                      </Row>
                    </div>
                  )}

                  {(field.type === 'FIELD_TYPE_COMPONENT' ||
                    field.type === 'FIELD_TYPE_DYNAMIC_ZONE') && (
                    <div
                      style={{
                        borderTop: '1px solid var(--ant-color-split)',
                        paddingTop: 10,
                      }}
                    >
                      {field.type === 'FIELD_TYPE_COMPONENT' ? (
                        <Row gutter={12} align="bottom">
                          <Col span={16}>
                            <div style={fieldLabelStyle}>{t('componentSelect')}</div>
                            <Select
                              size="small"
                              showSearch
                              style={{ width: '100%' }}
                              value={field.componentCode || undefined}
                              options={(componentOptions ?? []).map((c) => ({
                                value: c.code ?? '',
                                label: `${c.name ?? ''} (${c.code ?? ''})`,
                              }))}
                              onChange={(v) =>
                                setField(field.clientKey, {
                                  hasComponentConfig: true,
                                  componentCode: v ?? '',
                                })
                              }
                            />
                          </Col>
                          <Col span={8}>
                            <div
                              style={{
                                alignItems: 'center',
                                border: '1px solid var(--ant-color-border-secondary)',
                                borderRadius: 6,
                                display: 'flex',
                                justifyContent: 'space-between',
                                padding: '3px 8px',
                              }}
                            >
                              <span style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11 }}>
                                {t('componentRepeatable')}
                              </span>
                              <Switch
                                size="small"
                                checked={field.componentRepeatable}
                                onChange={(v) =>
                                  setField(field.clientKey, {
                                    hasComponentConfig: true,
                                    componentRepeatable: v,
                                  })
                                }
                              />
                            </div>
                          </Col>
                        </Row>
                      ) : (
                        <div>
                          <div style={fieldLabelStyle}>{t('allowedComponents')}</div>
                          <Select
                            size="small"
                            mode="multiple"
                            showSearch
                            style={{ width: '100%' }}
                            value={field.allowedComponentCodes}
                            options={(componentOptions ?? []).map((c) => ({
                              value: c.code ?? '',
                              label: `${c.name ?? ''} (${c.code ?? ''})`,
                            }))}
                            onChange={(v) =>
                              setField(field.clientKey, {
                                hasComponentConfig: true,
                                allowedComponentCodes: v ?? [],
                              })
                            }
                          />
                        </div>
                      )}
                    </div>
                  )}
                </div>
              ),
            }))}
          />
        ) : (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={t('emptyFields')}
            style={{ padding: '28px 0' }}
          />
        )}
      </div>
    </Drawer>
  );
};

export default ContentModelDrawer;
