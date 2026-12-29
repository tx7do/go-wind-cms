import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
  ProFormSelect,
} from '@ant-design/pro-components';
import { App, TreeSelect, Form, Segmented, Switch } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { identityservicev1_OrgUnit as OrgUnit } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@/core';
import { useCreateOrgUnit, useUpdateOrgUnit, fetchListOrgUnits } from '@/api/hooks/org-unit';
import { fetchListUsers } from '@/api/hooks/user';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { getStatusOptions, getOrgTypeOptions } from '../constants';

interface OrgDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: OrgUnit;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 组织架构编辑/创建抽屉组件
 */
const OrgDrawer: React.FC<OrgDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('org-unit');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [parentTreeData, setParentTreeData] = useState<OrgTreeSelectNode[]>([]);
  const [leaderOptions, setLeaderOptions] = useState<{ label: string; value: string }[]>([]);

  // 加载上级组织树和用户列表
  useEffect(() => {
    if (open) {
      // 加载上级组织树
      fetchListOrgUnits(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          const items = res?.items || [];
          // 构建树形选择数据
          const treeData = buildOrgTreeSelect(items as OrgTreeInput[], data?.id);
          setParentTreeData(treeData);
        })
        .catch((error: unknown) => {
          console.error('fetch org unit tree failed:', error);
          setParentTreeData([]);
        });

      // 加载用户列表（负责人）
      fetchListUsers(new PaginationQuery({}))
        .then((res) => {
          const items = res?.items || [];
          setLeaderOptions(
            items.map((u: { id?: string; nickname?: string; username?: string }) => ({
              label: u.nickname || u.username || String(u.id),
              value: u.id ?? '',
            })),
          );
        })
        .catch((error: unknown) => {
          console.error('fetch leader user list failed:', error);
          setLeaderOptions([]);
        });
    }
  }, [open, data?.id]);

  // 编辑模式填充表单
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      const row = data as unknown as Record<string, unknown>;
      // 使用 setTimeout 确保 DrawerForm 内部初始化完成后再设值
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          code: data.code || '',
          parentId: row.parentId || undefined,
          leaderId: row.leaderId || undefined,
          type: data.type || undefined,
          sortOrder: row.sortOrder ?? 1,
          status: data.status || 'ON',
          isLegalEntity: row.isLegalEntity ?? false,
          registrationNumber: row.registrationNumber || '',
          taxId: row.taxId || '',
          address: row.address || '',
          description: row.description || '',
          remark: row.remark || '',
        });
      }, 0);
    }
  }, [open, mode, data]);

  const createMutation = useCreateOrgUnit({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listOrgUnits'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateOrgUnit({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listOrgUnits'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: Record<string, unknown>) => {
    setConfirmLoading(true);
    try {
      if (mode === 'create') {
        await createMutation.mutateAsync({ data: values as Parameters<typeof createMutation.mutateAsync>[0]['data'] });
      } else if (data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: values as Parameters<typeof updateMutation.mutateAsync>[0]['values'] });
      }
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        sortOrder: 1,
        status: 'ON',
        isLegalEntity: false,
      }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: guardClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 640 }}
      layout="vertical"
    >
      <div className="space-y-4">
        {/* 卡片 1：基础信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionBasic')}
          </div>
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="name"
              label={t('name')}
              placeholder={t('namePlaceholder')}
              rules={[{ required: true, message: t('requiredName') }]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText
              name="code"
              label={t('code')}
              placeholder={t('codePlaceholder')}
              rules={[{ required: true, message: t('requiredCode') }]}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />

            <Form.Item name="parentId" label={t('parentId')}>
              <TreeSelect
                showSearch
                allowClear
                treeDefaultExpandAll
                placeholder={t('parentIdPlaceholder')}
                treeData={parentTreeData}
              />
            </Form.Item>

            <ProFormSelect
              name="leaderId"
              label={t('leaderId')}
              placeholder={t('leaderIdPlaceholder')}
              options={leaderOptions}
              fieldProps={{
                showSearch: true,
                allowClear: true,
                filterOption: (input: string, option?: { label?: string }) =>
                  String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />

            <ProFormSelect
              name="type"
              label={t('type')}
              placeholder={t('typePlaceholder')}
              options={getOrgTypeOptions(t)}
              rules={[{ required: true, message: t('requiredType') }]}
              fieldProps={{
                showSearch: true,
                allowClear: true,
                filterOption: (input: string, option?: { label?: string }) =>
                  String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
              }}
            />

            <ProFormDigit
              name="sortOrder"
              label={t('sortOrder')}
              placeholder={t('sortOrderPlaceholder')}
              rules={[{ required: true }]}
              fieldProps={{ precision: 0, min: 0, style: { width: '100%' }, className: 'font-mono tabular-nums' }}
            />
          </div>

          <Form.Item
            name="status"
            label={t('status')}
            rules={[{ required: true }]}
            className="!mb-0"
          >
            <Segmented options={getStatusOptions(t)} />
          </Form.Item>
        </div>

        {/* 卡片 2：工商信息（标题栏右侧放法人实体开关） */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]">
            <span className="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
              {t('sectionBusiness')}
            </span>
            <div className="flex items-center gap-2">
              <span className="text-xs text-slate-500 dark:text-slate-400">
                {t('isLegalEntity')}
              </span>
              <Form.Item name="isLegalEntity" valuePropName="checked" className="!mb-0">
                <Switch size="small" />
              </Form.Item>
            </div>
          </div>

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="registrationNumber"
              label={t('registrationNumber')}
              placeholder={t('registrationNumberPlaceholder')}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />

            <ProFormText
              name="taxId"
              label={t('taxId')}
              placeholder={t('taxIdPlaceholder')}
              fieldProps={{ allowClear: true, className: 'font-mono' }}
            />
          </div>

          <ProFormText
            name="address"
            label={t('address')}
            placeholder={t('addressPlaceholder')}
            fieldProps={{ allowClear: true }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>

        {/* 卡片 3：描述与备注 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionDescRemark')}
          </div>

          <ProFormTextArea
            name="description"
            label={t('description')}
            placeholder={t('descriptionPlaceholder')}
            fieldProps={{ allowClear: true, rows: 2 }}
          />

          <ProFormTextArea
            name="remark"
            label={t('remark')}
            placeholder={t('remarkPlaceholder')}
            fieldProps={{ allowClear: true, rows: 2 }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>
      </div>
    </DrawerForm>
  );
};

/**
 * 将 API 返回的树形组织数据转为 TreeSelect 格式，
 * 并排除当前编辑节点及其子节点，防止循环引用
 */
type OrgTreeInput = { id?: string | number; name?: string; children?: OrgTreeInput[] };
type OrgTreeSelectNode = {
  id?: string | number;
  key?: string | number;
  value?: string | number;
  title: string;
  label: string;
  children?: OrgTreeSelectNode[];
};

function buildOrgTreeSelect(items: OrgTreeInput[], excludeId?: number | string): OrgTreeSelectNode[] {
  const result: OrgTreeSelectNode[] = [];

  for (const item of items) {
    // 排除当前编辑节点（int64 序列化为字符串，须统一按字符串比对）
    if (excludeId !== undefined && excludeId !== '' && String(item.id) === String(excludeId)) continue;

    const node: OrgTreeSelectNode = {
      id: item.id,
      key: item.id,
      value: item.id,
      title: item.name || String(item.id),
      label: item.name || String(item.id),
    };

    if (item.children && item.children.length > 0) {
      const children = buildOrgTreeSelect(item.children, excludeId);
      if (children.length > 0) {
        node.children = children;
      }
    }

    result.push(node);
  }

  return result;
}

export default OrgDrawer;
