import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import { DrawerForm, ProFormText, ProFormTextArea } from '@ant-design/pro-components';
import { App, TreeSelect, Select, Form, Segmented } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@/core';
import { useCreateUser, useUpdateUser } from '@/api/hooks/user';
import { fetchListRoles } from '@/api/hooks/role';
import { fetchListOrgUnits } from '@/api/hooks/org-unit';
import { fetchListPositions } from '@/api/hooks/position';
import { useUserStore } from '@/stores/user';
import { parseResourceHiddenFields } from '@/core/access';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { getUserStatusOptions, getGenderOptions } from '../constants';
import { buildOrgTreeSelectData } from './tree-utils';

interface UserDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Record<string, unknown> | null;
  tenantId: string | undefined;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 用户创建/编辑抽屉组件
 */
const UserDrawer: React.FC<UserDrawerProps> = ({
  open,
  mode,
  data,
  tenantId,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('user');
  const formRef = useRef<ProFormInstance>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 关闭守卫：遮罩/ESC/X/取消四路径统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);

  // 字段权限：被隐藏的 User 字段不渲染、不提交（后端响应/写入两侧还会再兜底裁剪）
  const userHiddenFields = parseResourceHiddenFields(
    useUserStore((s) => s.hiddenFields),
    'User',
  );

  // 下拉数据
  const [roleTreeData, setRoleTreeData] = useState<RoleTreeNode[]>([]);
  const [orgUnitTreeData, setOrgUnitTreeData] = useState<ReturnType<typeof buildOrgTreeSelectData>>([]);
  const [positionOptions, setPositionOptions] = useState<{ label: string; value: string }[]>([]);

  // 加载下拉数据
  useEffect(() => {
    if (open) {
      // 角色
      // 角色 —— 与后端 CreateUser 的角色校验语义严格对齐：
      // 平台用户只接受 SYSTEM 角色，租户用户只接受该租户的 TENANT 角色；
      // 之前用 type__not: 'TEMPLATE' 会把 TENANT 类型角色也放进下拉，提交必 400。
      fetchListRoles(
        new PaginationQuery({
          formValues: tenantId
            ? { status: 'ON', type: 'TENANT', tenant_id: tenantId }
            : { status: 'ON', type: 'SYSTEM' },
        }),
      )
        .then((res) => {
          const tree = buildRoleTreeSelect(res?.items || []);
          setRoleTreeData(tree);
        })
        .catch((error: unknown) => {
          console.error('fetch roles failed:', error);
          setRoleTreeData([]);
        });

      // 组织
      fetchListOrgUnits(
        new PaginationQuery({ formValues: { status: 'ON', tenant_id: tenantId ?? '0' } }),
      )
        .then((res) => {
          const tree = buildOrgTreeSelectData(res?.items || []);
          setOrgUnitTreeData(tree);
        })
        .catch((error: unknown) => {
          console.error('fetch org units failed:', error);
          setOrgUnitTreeData([]);
        });

      // 职位
      fetchListPositions(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          const opts = (res.items || []).map((item: { name?: string; id?: string }) => ({
            label: item.name || '',
            value: item.id ?? '',
          }));
          setPositionOptions(opts);
        })
        .catch((error: unknown) => {
          console.error('fetch positions failed:', error);
          setPositionOptions([]);
        });
    }
  }, [open, tenantId]);

  // 编辑模式下设置表单值
  useEffect(() => {
    if (open && mode === 'edit' && data) {
      setTimeout(() => {
        formRef.current?.setFieldsValue({
          username: data.username || '',
          password: undefined,
          nickname: data.nickname || '',
          realname: data.realname || '',
          email: data.email || '',
          mobile: data.mobile || '',
          gender: data.gender || 'SECRET',
          status: data.status || 'NORMAL',
          roleIds: data.roleIds || [],
          orgUnitIds: data.orgUnitIds || [],
          positionIds: data.positionIds || [],
          remark: data.remark || '',
        });
      }, 0);
    }
  }, [open, mode, data]);

  // 创建 mutation
  const createMutation = useCreateUser({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listUsers'] });
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdateUser({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listUsers'] });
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

      // 被字段权限隐藏的字段整项剔除，避免把空值当成显式清空提交
      for (const key of [...userHiddenFields]) {
        delete values[key];
      }

      if (mode === 'edit' && data?.id) {
        // 更新：不发送 password（除非有值）
        const updateValues = { ...values };
        if (!updateValues.password) {
          delete updateValues.password;
        }
        await updateMutation.mutateAsync({ id: String(data.id), values: updateValues });
      } else {
        // 创建：需要 data + password 包装
        const { password, ...restValues } = values;
        await createMutation.mutateAsync({
          data: restValues as Parameters<typeof createMutation.mutateAsync>[0]['data'],
          password: (password as string | undefined) || undefined,
        });
      }
      return true;
    } catch (error) {
      console.error('save user failed:', error);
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
      onValuesChange={handleValuesChange}
      initialValues={{
        gender: 'SECRET',
        status: 'NORMAL',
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
        {/* 卡片 1：账号信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionAccount')}
          </div>
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="username"
              label={t('username')}
              placeholder={t('usernamePlaceholder')}
              rules={[{ required: true, message: t('requiredUsername') }]}
              fieldProps={{
                allowClear: true,
                disabled: mode === 'edit',
                className: 'font-mono',
              }}
            />

            <ProFormText.Password
              name="password"
              label={t('password')}
              placeholder={t('passwordPlaceholder')}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText
              name="nickname"
              label={t('nickname')}
              placeholder={t('nicknamePlaceholder')}
              rules={[{ required: true, message: t('requiredNickname') }]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText
              name="realname"
              label={t('realname')}
              placeholder={t('realnamePlaceholder')}
              fieldProps={{ allowClear: true }}
            />

            {!userHiddenFields.has('email') && (
              <ProFormText
                name="email"
                label={t('email')}
                placeholder={t('emailPlaceholder')}
                rules={[{ required: true, message: t('requiredEmail') }]}
                fieldProps={{ allowClear: true, className: 'font-mono' }}
                formItemProps={{ className: '!mb-0' }}
              />
            )}

            {!userHiddenFields.has('mobile') && (
              <ProFormText
                name="mobile"
                label={t('mobile')}
                placeholder={t('mobilePlaceholder')}
                fieldProps={{ allowClear: true, className: 'font-mono tabular-nums' }}
                formItemProps={{ className: '!mb-0' }}
              />
            )}
          </div>
        </div>

        {/* 卡片 2：归属与权限 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionOwnership')}
          </div>
          {/* 角色 - TreeSelect 多选（后端要求 role_ids 必填，必填校验前置避免裸 400） */}
          <Form.Item
            name="roleIds"
            label={t('roleIds')}
            rules={mode === 'create' ? [{ required: true, message: t('requiredRoleIds') }] : undefined}
          >
            <TreeSelect
              treeData={roleTreeData}
              placeholder={t('roleIdsPlaceholder')}
              allowClear
              showSearch
              multiple
              treeDefaultExpandAll={false}
              style={{ width: '100%' }}
            />
          </Form.Item>

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            {/* 组织 - TreeSelect 多选 */}
            <Form.Item name="orgUnitIds" label={t('orgUnitIds')} className="!mb-0">
              <TreeSelect
                treeData={orgUnitTreeData}
                placeholder={t('orgUnitIdsPlaceholder')}
                allowClear
                showSearch
                multiple
                treeDefaultExpandAll
                style={{ width: '100%' }}
              />
            </Form.Item>

            {/* 职位 - Select 多选 */}
            <Form.Item name="positionIds" label={t('positionIds')} className="!mb-0">
              <Select
                mode="multiple"
                options={positionOptions}
                placeholder={t('positionIdsPlaceholder')}
                allowClear
                showSearch
                style={{ width: '100%' }}
              />
            </Form.Item>
          </div>
        </div>

        {/* 卡片 3：其他信息 */}
        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
            {t('sectionOther')}
          </div>
          <div className="mb-4 flex flex-col gap-4">
            {/* 性别 */}
            <Form.Item name="gender" label={t('gender')} className="!mb-0">
              <Segmented options={getGenderOptions(t)} />
            </Form.Item>

            {/* 状态 */}
            <Form.Item
              name="status"
              label={t('status')}
              rules={[{ required: true, message: t('requiredStatus') }]}
              className="!mb-0"
            >
              <Segmented block options={getUserStatusOptions(t)} />
            </Form.Item>
          </div>

          <ProFormTextArea
            name="remark"
            label={t('remark')}
            placeholder={t('remarkPlaceholder')}
            fieldProps={{ allowClear: true, rows: 3 }}
            formItemProps={{ className: '!mb-0' }}
          />
        </div>
      </div>
    </DrawerForm>
  );
};

export default UserDrawer;

// ========== 工具函数 ==========

/**
 * 将角色扁平列表构建为 TreeSelect 数据
 */
interface RoleTreeNode {
  value: string | number;
  label: string;
  title: string;
  children?: RoleTreeNode[];
  parentId?: string | number;
}

function buildRoleTreeSelect(items: Array<{ id?: string | number; name?: string; parentId?: string | number }>): RoleTreeNode[] {
  if (!items || items.length === 0) return [];

  const map = new Map<string | number, RoleTreeNode>();
  const roots: RoleTreeNode[] = [];

  items.forEach((item) => {
    if (item.id == null) return;
    map.set(item.id, {
      value: item.id,
      label: item.name || '',
      title: item.name || '',
      children: [],
      parentId: item.parentId,
    });
  });

  map.forEach((node) => {
    if (node.parentId && map.has(node.parentId)) {
      map.get(node.parentId)!.children!.push(node);
    } else {
      roots.push(node);
    }
  });

  // 清理空 children
  const cleanEmpty = (nodes: RoleTreeNode[]) => {
    nodes.forEach((n) => {
      if (n.children && n.children.length === 0) {
        delete n.children;
      } else if (n.children) {
        cleanEmpty(n.children);
      }
    });
  };
  cleanEmpty(roots);

  return roots;
}
