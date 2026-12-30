import { useEffect, useState } from 'react';
import {
  App,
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
  Spin,
  Switch,
  Tag,
  Tooltip,
} from 'antd';
import {
  ArrowDownOutlined,
  ArrowUpOutlined,
  DeleteOutlined,
  LockOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  contentservicev1_ComponentDefinition as ComponentDefinition,
  contentservicev1_FieldDefinition,
} from '@/api/generated/admin/service/v1';
import {
  fetchComponentFieldDefinitions,
  useCreateComponentDefinition,
  useSaveComponentFieldDefinitions,
  useUpdateComponentDefinition,
} from '@/api/hooks/component-definition';

interface FieldPanel {
  clientKey: string;
  name: string;
  type: string;
  label: string;
  isRequired: boolean;
  sortOrder: number;
}

let fieldCounter = 0;

function makeEmptyField(nextSort = 0): FieldPanel {
  fieldCounter += 1;
  return {
    clientKey: `cfield-${fieldCounter}`,
    name: '',
    type: 'FIELD_TYPE_TEXT',
    label: '',
    isRequired: false,
    sortOrder: nextSort,
  };
}

const FIELD_TYPE_COLOR: Record<string, string> = {
  FIELD_TYPE_TEXT: 'blue',
  FIELD_TYPE_NUMBER: 'green',
  FIELD_TYPE_RICHTEXT: 'purple',
  FIELD_TYPE_IMAGE: 'orange',
  FIELD_TYPE_FILE: 'cyan',
};

export interface ComponentDrawerProps {
  open: boolean;
  /** 为空时为创建模式，否则为编辑模式 */
  record?: ComponentDefinition | null;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 组件定义创建/编辑抽屉：
 * 左侧列表原地操作 + 字段构建器（快捷排序、类型徽章、必填标记、加载态防闪烁）。
 */
export default function ComponentDrawer({
  open,
  record,
  onClose,
  onSuccess,
}: ComponentDrawerProps) {
  const { t, i18n } = useTranslation('component-definition');
  const { message } = App.useApp();
  const isZh = (i18n.language || '').startsWith('zh');

  const isEdit = Boolean(record?.id && record.id !== '0');
  const [loadingFields, setLoadingFields] = useState(false);
  const [saving, setSaving] = useState(false);
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [fields, setFields] = useState<FieldPanel[]>([]);
  const [activeKeys, setActiveKeys] = useState<string[]>([]);

  const createMutation = useCreateComponentDefinition();
  const updateMutation = useUpdateComponentDefinition();
  const saveFieldsMutation = useSaveComponentFieldDefinitions();

  // 打开抽屉时初始化表单，并异步拉取组件字段
  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    const timer = setTimeout(() => {
      if (isEdit && record) {
        const componentId = record.id ?? '0';
        setCode(record.code ?? '');
        setName(record.name ?? '');
        setDescription(record.description ?? '');
        setFields([]);
        setActiveKeys([]);
        setLoadingFields(true);
        fetchComponentFieldDefinitions(componentId)
          .then((resp) => {
            if (cancelled) return;
            const loaded: FieldPanel[] = (resp.items ?? []).map((f, idx) => {
              fieldCounter += 1;
              return {
                clientKey: `cfield-${fieldCounter}`,
                name: f.name ?? '',
                type: f.type ?? 'FIELD_TYPE_TEXT',
                label: f.label ?? '',
                isRequired: f.isRequired ?? false,
                sortOrder: f.sortOrder ?? idx,
              };
            });
            loaded.sort((a, b) => a.sortOrder - b.sortOrder);
            setFields(loaded);
          })
          .catch((error: unknown) => {
            console.error('Load component fields failed:', error);
          })
          .finally(() => {
            if (!cancelled) setLoadingFields(false);
          });
      } else {
        setCode('');
        setName('');
        setDescription('');
        setFields([]);
        setActiveKeys([]);
        setLoadingFields(false);
      }
    }, 0);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [open, isEdit, record]);

  const setField = (clientKey: string, patch: Partial<FieldPanel>) => {
    setFields((prev) =>
      prev.map((f) => (f.clientKey === clientKey ? { ...f, ...patch } : f)),
    );
  };

  const addField = () => {
    const f = makeEmptyField(fields.length + 1);
    setFields((prev) => [...prev, f]);
    setActiveKeys((prev) => [...prev, f.clientKey]);
  };

  const removeField = (clientKey: string) => {
    setFields((prev) => prev.filter((f) => f.clientKey !== clientKey));
    setActiveKeys((prev) => prev.filter((k) => k !== clientKey));
  };

  const moveField = (index: number, delta: -1 | 1) => {
    const target = index + delta;
    setFields((prev) => {
      if (target < 0 || target >= prev.length) return prev;
      const next = [...prev];
      const [moved] = next.splice(index, 1);
      next.splice(target, 0, moved);
      return next.map((item, idx) => ({ ...item, sortOrder: idx + 1 }));
    });
  };

  const allExpanded = fields.length > 0 && activeKeys.length === fields.length;

  const handleSubmit = async () => {
    if (!code.trim() || !name.trim()) {
      message.warning(t('nameRequired'));
      return;
    }
    setSaving(true);
    try {
      const fieldsPayload = fields.map((f, idx) => ({
        name: f.name.trim(),
        type: f.type,
        label: f.label.trim(),
        isRequired: f.isRequired,
        sortOrder: f.sortOrder || idx + 1,
      })) as Array<Partial<contentservicev1_FieldDefinition>>;

      if (isEdit && record?.id) {
        await updateMutation.mutateAsync({
          id: record.id,
          values: { name: name.trim(), description },
        });
        await saveFieldsMutation.mutateAsync({
          componentId: record.id,
          fields: fieldsPayload,
        });
      } else {
        const created = await createMutation.mutateAsync({
          code: code.trim(),
          name: name.trim(),
          description,
        });
        if (created.id && fieldsPayload.length > 0) {
          await saveFieldsMutation.mutateAsync({
            componentId: created.id,
            fields: fieldsPayload,
          });
        }
      }
      message.success(t('saveSuccess'));
      onSuccess();
    } catch (error) {
      console.error('Save component definition failed:', error);
    } finally {
      setSaving(false);
    }
  };

  return (
    <Drawer
      open={open}
      onClose={onClose}
      width={680}
      destroyOnHidden
      title={
        <Space size={10}>
          <span>{isEdit ? t('editTitle') : t('createTitle')}</span>
          {isEdit && code && (
            <Tag
              style={{
                borderRadius: 6,
                fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                fontSize: 11,
                fontWeight: 400,
                marginInlineEnd: 0,
              }}
            >
              {code}
            </Tag>
          )}
        </Space>
      }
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
            {isZh ? `共 ${fields.length} 个字段` : `${fields.length} fields`}
          </span>
          <Space size={8}>
            <Button onClick={onClose}>{t('common:button.cancel')}</Button>
            <Button type="primary" loading={saving} onClick={handleSubmit}>
              {t('save')}
            </Button>
          </Space>
        </div>
      }
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        {/* 基础信息卡片（轻描边通透层，避免多层灰底发闷） */}
        <div
          style={{
            background: 'transparent',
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
              <div
                style={{
                  color: 'var(--ant-color-text-secondary)',
                  fontSize: 12,
                  marginBottom: 4,
                }}
              >
                {t('name')} <span style={{ color: 'var(--ant-color-error)' }}>*</span>
              </div>
              <Input
                value={name}
                placeholder={t('name')}
                allowClear
                onChange={(e) => setName(e.target.value)}
              />
            </Col>
            <Col span={12}>
              <div
                style={{
                  alignItems: 'center',
                  color: 'var(--ant-color-text-secondary)',
                  display: 'flex',
                  fontSize: 12,
                  gap: 4,
                  marginBottom: 4,
                }}
              >
                <span>
                  {t('code')} {!isEdit && <span style={{ color: 'var(--ant-color-error)' }}>*</span>}
                </span>
                {isEdit && (
                  <Tooltip title={isZh ? '编码创建后不可修改' : 'Code is immutable after creation'}>
                    <LockOutlined style={{ fontSize: 11, opacity: 0.65 }} />
                  </Tooltip>
                )}
              </div>
              <Input
                value={code}
                disabled={isEdit}
                placeholder={t('codePlaceholder')}
                allowClear={!isEdit}
                style={{
                  fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                }}
                onChange={(e) => setCode(e.target.value)}
              />
            </Col>
          </Row>

          <div>
            <div
              style={{
                color: 'var(--ant-color-text-secondary)',
                fontSize: 12,
                marginBottom: 4,
              }}
            >
              {t('description')}
            </div>
            <Input.TextArea
              rows={2}
              value={description}
              placeholder={t('description')}
              onChange={(e) => setDescription(e.target.value)}
            />
          </div>
        </div>

        <Divider style={{ margin: '0' }} />

        {/* 字段构建器 */}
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
              {fields.length}
            </Tag>
          </Space>
          <Space size={8}>
            {fields.length > 0 && (
              <Button
                size="small"
                type="text"
                onClick={() =>
                  setActiveKeys(allExpanded ? [] : fields.map((f) => f.clientKey))
                }
              >
                {allExpanded ? (isZh ? '全部收起' : 'Collapse All') : (isZh ? '全部展开' : 'Expand All')}
              </Button>
            )}
            <Button size="small" type="default" icon={<PlusOutlined />} onClick={addField}>
              {t('addField')}
            </Button>
          </Space>
        </div>

        <Spin spinning={loadingFields}>
          {fields.length > 0 ? (
            <Collapse
              size="small"
              activeKey={activeKeys}
              onChange={(keys) => setActiveKeys(Array.isArray(keys) ? keys : [keys])}
              items={fields.map((field, index) => {
                const fieldTypeLabels: Record<string, string> = {
                  FIELD_TYPE_TEXT: t('fieldTypeText'),
                  FIELD_TYPE_NUMBER: t('fieldTypeNumber'),
                  FIELD_TYPE_RICHTEXT: isZh ? '富文本' : 'Rich Text',
                  FIELD_TYPE_IMAGE: t('fieldTypeImage'),
                  FIELD_TYPE_FILE: t('fieldTypeFile'),
                };
                const typeColor = FIELD_TYPE_COLOR[field.type] ?? 'default';
                const typeLabel = fieldTypeLabels[field.type] ?? field.type;
                return {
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
                              color: 'var(--ant-color-text-secondary)',
                              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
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
                          color={typeColor}
                          style={{
                            fontSize: 11,
                            lineHeight: '16px',
                            marginInlineEnd: 4,
                            paddingInline: 6,
                          }}
                        >
                          {typeLabel}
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
                          disabled={index === fields.length - 1}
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
                      <Row gutter={10}>
                        <Col span={12}>
                          <div
                            style={{
                              color: 'var(--ant-color-text-tertiary)',
                              fontSize: 11,
                              marginBottom: 4,
                            }}
                          >
                            {t('fieldName')}
                          </div>
                          <Input
                            size="small"
                            value={field.name}
                            placeholder="field_name"
                            style={{
                              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                            }}
                            onChange={(e) => setField(field.clientKey, { name: e.target.value })}
                          />
                        </Col>
                        <Col span={12}>
                          <div
                            style={{
                              color: 'var(--ant-color-text-tertiary)',
                              fontSize: 11,
                              marginBottom: 4,
                            }}
                          >
                            {t('fieldType')}
                          </div>
                          <Select
                            size="small"
                            style={{ width: '100%' }}
                            value={field.type}
                            options={[
                              { value: 'FIELD_TYPE_TEXT', label: t('fieldTypeText') },
                              { value: 'FIELD_TYPE_NUMBER', label: t('fieldTypeNumber') },
                              { value: 'FIELD_TYPE_RICHTEXT', label: isZh ? '富文本' : 'Rich Text' },
                              { value: 'FIELD_TYPE_IMAGE', label: t('fieldTypeImage') },
                              { value: 'FIELD_TYPE_FILE', label: t('fieldTypeFile') },
                            ]}
                            onChange={(v) => setField(field.clientKey, { type: v })}
                          />
                        </Col>
                      </Row>

                      <Row gutter={10} align="bottom">
                        <Col span={12}>
                          <div
                            style={{
                              color: 'var(--ant-color-text-tertiary)',
                              fontSize: 11,
                              marginBottom: 4,
                            }}
                          >
                            {t('fieldLabel')}
                          </div>
                          <Input
                            size="small"
                            value={field.label}
                            placeholder={t('fieldLabel')}
                            onChange={(e) => setField(field.clientKey, { label: e.target.value })}
                          />
                        </Col>
                        <Col span={6}>
                          <div
                            style={{
                              color: 'var(--ant-color-text-tertiary)',
                              fontSize: 11,
                              marginBottom: 4,
                            }}
                          >
                            {t('sortOrder')}
                          </div>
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
                    </div>
                  ),
                };
              })}
            />
          ) : (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={t('emptyFields')}
              style={{ padding: loadingFields ? '40px 0' : '28px 0' }}
            />
          )}
        </Spin>
      </div>
    </Drawer>
  );
}
