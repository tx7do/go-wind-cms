import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormTextArea,
  ProFormRadio,
  ProFormSelect,
  ProFormDependency,
  ProFormTreeSelect,
} from '@ant-design/pro-components';
import { App, Tree, Spin, Checkbox } from 'antd';
import AiGenerateButton from '@/components/common/AiGenerateButton';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { permissionservicev1_Role as Role } from '@/api/generated/admin/service/v1';
import { useCreateRole, useUpdateRole, fetchGetRole, fetchListRoles } from '@/api/hooks/role';
import { fetchListPermissionGroups } from '@/api/hooks/permission-group';
import { fetchListPermissions } from '@/api/hooks/permission';
import { fetchListOrgUnits } from '@/api/hooks/org-unit';
import { PaginationQuery } from '@/core';
import {
  getStatusOptions,
  getDataScopeOptions,
  buildPermissionTree,
  extractLeafIds,
  buildOrgUnitTree,
  getUserFieldPermissionOptions,
  filterPermissionsByCap,
  collectSelfAndDescendantIds,
  buildRoleTreeOptions,
} from '../constants';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';

interface RoleDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Role;
  onClose: () => void;
  onSuccess: () => void;
}

// 保留角色码：platform: / template: 命名空间与内置租户管理员码承载登录态
// 身份判定语义（后端按码值精确匹配填管理员标志），禁止用户自建角色占用。
// 前端拦截只是即时反馈，后端 Create/Update 仍有一道校验兜底。
const RESERVED_ROLE_CODE_PATTERN = /^(platform:|template:)/;
const isReservedRoleCode = (v: string) =>
  RESERVED_ROLE_CODE_PATTERN.test(v) || v === 'tenant:manager';

/**
 * 角色编辑/创建抽屉组件
 */
const RoleDrawer: React.FC<RoleDrawerProps> = ({ open, mode, data, onClose, onSuccess }) => {
  const { t } = useTranslation('role');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message, modal } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [treeData, setTreeData] = useState<ReturnType<typeof buildPermissionTree>>([]);
  const [checkedKeys, setCheckedKeys] = useState<string[]>([]);
  const [treeVersion, setTreeVersion] = useState(0);
  const [treeLoading, setTreeLoading] = useState(false);
  const [unitTreeData, setUnitTreeData] = useState<ReturnType<typeof buildOrgUnitTree>>([]);
  const [unitCheckedKeys, setUnitCheckedKeys] = useState<string[]>([]);
  const [unitTreeVersion, setUnitTreeVersion] = useState(0);
  // 字段权限：User 资源上勾选隐藏的字段（json_name）
  const [userHiddenFields, setUserHiddenFields] = useState<string[]>([]);
  // 权限继承：父角色候选树（排除自身及后代防环）、当前选中父角色（'0'=根角色）、
  // 父角色权限上限集（null=无父角色，不收窄）
  const [roleTreeData, setRoleTreeData] = useState<ReturnType<typeof buildRoleTreeOptions>>([]);
  const [selectedParentId, setSelectedParentId] = useState('0');
  const [permCapIds, setPermCapIds] = useState<string[] | null>(null);
  // 权限树全量数据源（groups + permissions），父角色切换时按 cap 过滤重建
  const treeSourceRef = useRef<{
    groups: Parameters<typeof filterPermissionsByCap>[0];
    permissions: Parameters<typeof filterPermissionsByCap>[1];
  } | null>(null);

  // 按父角色上限集重建权限树；返回本次生效的 cap（供调用方做勾选收敛）。
  // 拉取父角色失败时按全量展示，保存仍由后端子集校验兜底。
  const rebuildTree = async (parentId: string | null): Promise<string[] | null> => {
    const src = treeSourceRef.current;
    if (!src) return null;
    let cap: string[] | null = null;
    if (parentId) {
      try {
        const parent = await fetchGetRole({ id: parentId });
        cap = (((parent as unknown as { permissions?: unknown[] })?.permissions) || [])
          .map((v) => String(v))
          .filter(Boolean);
      } catch (error) {
        console.error('加载父角色权限上限失败:', error);
      }
    }
    setPermCapIds(cap);
    const filtered = filterPermissionsByCap(src.groups, src.permissions, cap);
    if (filtered.groups.length === 0 && filtered.permissions.length > 0) {
      // 无权限组时，直接罗列权限（平铺，不嵌套）
      setTreeData(filtered.permissions.map((p) => ({
        key: String(p.id),
        title: p.name || p.code || String(p.id),
      })));
    } else {
      setTreeData(buildPermissionTree(filtered.groups, filtered.permissions));
    }
    setTreeVersion((v) => v + 1);
    return cap;
  };

  // 切换父角色：重建权限树，并把已勾权限收敛到新 cap 内（后端保存时还有子集校验兜底）
  const handleParentChange = async (pid: string) => {
    setSelectedParentId(pid);
    formRef.current?.setFieldValue('parentId', pid);
    const cap = await rebuildTree(pid && pid !== '0' ? pid : null);
    if (pid && pid !== '0' && cap) {
      setCheckedKeys((prev) => prev.filter((k) => typeof k === 'string' && cap!.includes(k)));
    }
  };

  // 加载权限树数据
  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    const timer = setTimeout(() => {
      setTreeLoading(true);
      Promise.all([
        fetchListPermissionGroups(new PaginationQuery({ formValues: { status: 'ON' } })),
        fetchListPermissions(new PaginationQuery({ formValues: { status: 'ON' } })),
        fetchListRoles(new PaginationQuery({ paging: { page: 1, pageSize: 1000 }, formValues: { status: 'ON' } })),
      ])
        .then(async ([groupRes, permRes, roleRes]) => {
          if (cancelled) return;
          treeSourceRef.current = {
            groups: groupRes?.items || [],
            permissions: permRes?.items || [],
          };
          setRoleTreeData(
            buildRoleTreeOptions(
              roleRes?.items || [],
              collectSelfAndDescendantIds(roleRes?.items || [], data?.id),
            ),
          );
          await rebuildTree(mode === 'edit' ? String((data as unknown as { parentId?: string | number })?.parentId || '0') : null);
        })
        .catch((error) => {
          console.error('加载权限树数据失败:', error);
          if (!cancelled) setTreeData([]);
        })
        .finally(() => {
          if (!cancelled) setTreeLoading(false);
        });
    }, 0);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, mode, data?.id]);

  // 加载组织单元树（SELECTED_UNITS 自定义授权集配置用）
  useEffect(() => {
    if (open) {
      fetchListOrgUnits(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          setUnitTreeData(buildOrgUnitTree(res?.items || []));
          setUnitTreeVersion((v) => v + 1);
        })
        .catch((error: unknown) => {
          console.error('加载组织单元树失败:', error);
          setUnitTreeData([]);
        });
    }
  }, [open]);

  // 编辑模式填充表单
  useEffect(() => {
    if (!open || mode !== 'edit' || !data) return;
    const row = data as unknown as Record<string, unknown>;
    const timer = setTimeout(() => {
      formRef.current?.setFieldsValue({
        name: data.name || '',
        code: data.code || '',
        sortOrder: row.sortOrder ?? 1,
        status: data.status || 'ON',
        dataScope: row.dataScope || 'ALL',
        // 父角色回填为字符串（'0'=根角色），保证清空选择时提交的是显式 '0' 而非 undefined
        parentId: String(row.parentId || '0'),
        description: row.description || '',
      });
      // 设置已勾选的权限
      setSelectedParentId(String(row.parentId || '0'));
      const perms = row.permissions;
      if (Array.isArray(perms)) {
        setCheckedKeys(perms.filter((v): v is string => typeof v === 'string'));
      }
      // SELECTED_UNITS 时回填已配置的授权单元集
      if (row.dataScope === 'SELECTED_UNITS') {
        const units = row.orgUnits;
        if (Array.isArray(units)) {
          setUnitCheckedKeys(units.filter((v): v is string => typeof v === 'string'));
        }
      }
      // 回填字段权限（User 资源的隐藏字段集）
      const fieldPerms = row.fieldPermissions as Array<{ resource?: string; hiddenFields?: unknown[] }> | undefined;
      const fpEntry = Array.isArray(fieldPerms)
        ? fieldPerms.find((e) => e?.resource === 'User')
        : undefined;
      setUserHiddenFields(
        Array.isArray(fpEntry?.hiddenFields)
          ? fpEntry.hiddenFields.filter((v): v is string => typeof v === 'string')
          : [],
      );
    }, 0);
    return () => clearTimeout(timer);
  }, [open, mode, data]);

  const createMutation = useCreateRole({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listRoles'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  const updateMutation = useUpdateRole({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listRoles'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  const handleSubmit = async (values: Record<string, unknown>) => {
    const submittedPerms = extractLeafIds(checkedKeys, treeData);

    // 保存收敛确认：存量越权（超出父角色上限）的已勾权限点在收窄后的树上不可见，
    // 提交时会被剥离，先向操作者确认（编辑时校验语义的前端引导；后端亦有校验兜底）。
    const dataPerms = (data as unknown as { permissions?: unknown[] } | undefined)?.permissions;
    const storedPerms: string[] = Array.isArray(dataPerms)
      ? dataPerms.filter((v): v is string => typeof v === 'string')
      : [];
    const outOfCap = permCapIds
      ? storedPerms.filter((id) => !permCapIds!.includes(String(id)))
      : [];

    const doSubmit = async () => {
      setConfirmLoading(true);
      try {
      const payload: Record<string, unknown> = {
        ...values,
        // 用叶子交集剥离权限组父节点 ID（父子联动会自动勾选父节点，
        // 组 ID 混入提交会被后端当作权限 ID，可能越权绑定）。
        permissions: submittedPerms,
        // 父角色始终随表单提交：'0'=根角色（清空父角色须显式 '0' 进 updateMask，
        // 否则后端三态语义会把它当"未声明"静默跳过）。
        parentId: selectedParentId || '0',
      };

      // 仅 SELECTED_UNITS 档提交授权单元集（含清空场景）；
      // 其余档位不携带该字段，后端维持既有集不替换。
      if (values.dataScope === 'SELECTED_UNITS') {
        payload.orgUnits = unitCheckedKeys.filter((v) => typeof v === 'string');
      }

      // 字段权限始终随表单提交（含清空场景）：抽屉所见即保存后的最终态。
      payload.fieldPermissions = userHiddenFields.length > 0
        ? [{ resource: 'User', hiddenFields: userHiddenFields }]
        : [];

      if (mode === 'create') {
        await createMutation.mutateAsync({ data: payload as Parameters<typeof createMutation.mutateAsync>[0]['data'] });
      } else if (data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: payload });
      }
    } finally {
          setConfirmLoading(false);
        }
      };

    if (outOfCap.length > 0) {
      modal.confirm({
        title: t('permTrimConfirmTitle'),
        content: t('permTrimConfirmContent', { count: outOfCap.length }),
        okText: t('common:button.submit'),
        cancelText: t('common:button.cancel'),
        onOk: doSubmit,
      });
      return;
    }
    await doSubmit();
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onOpenChange={(visible) => {
        if (!visible) {
          formRef.current?.resetFields();
          setCheckedKeys([]);
          setUnitCheckedKeys([]);
          setUserHiddenFields([]);
          // 权限继承中间态一并清空，防上个角色残留进下一次创建
          treeSourceRef.current = null;
          setPermCapIds(null);
          setSelectedParentId('0');
          setRoleTreeData([]);
          onClose();
        }
      }}
      onValuesChange={handleValuesChange}
      initialValues={{
        sortOrder: 1,
        status: 'ON',
        dataScope: 'ALL',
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
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 600 }}
      layout="horizontal"
      labelCol={{ flex: '0 0 120px' }}
      wrapperCol={{ flex: 'auto' }}
    >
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
        rules={[
          { required: true, message: t('requiredCode') },
          {
            validator: (_, value: string) =>
              !value || !isReservedRoleCode(value)
                ? Promise.resolve()
                : Promise.reject(new Error(t('reservedCode'))),
          },
        ]}
        fieldProps={{ allowClear: true }}
      />

      <ProFormDigit
        name="sortOrder"
        label={t('sortOrder')}
        placeholder={t('sortOrderPlaceholder')}
        rules={[{ required: true }]}
        fieldProps={{ precision: 0, min: 0 }}
      />

      <ProFormRadio.Group
        name="status"
        label={t('status')}
        rules={[{ required: true, message: t('requiredStatus') }]}
        options={getStatusOptions(t)}
        fieldProps={{ optionType: 'button', buttonStyle: 'solid' }}
      />

      <ProFormSelect
        name="dataScope"
        label={t('dataScope')}
        placeholder={t('dataScopePlaceholder')}
        options={getDataScopeOptions(t)}
        rules={[{ required: true, message: t('requiredDataScope') }]}
        fieldProps={{ allowClear: false }}
      />

      {/* 权限继承：父角色（可选）。子角色的可选权限与保存校验均受父角色约束 */}
      <ProFormTreeSelect
        name="parentId"
        label={t('parentId')}
        placeholder={t('parentIdPlaceholder')}
        fieldProps={{
          showSearch: true,
          treeDefaultExpandAll: true,
          treeNodeFilterProp: 'title',
          allowClear: true,
          treeData: roleTreeData,
          onChange: (value: unknown) => {
            handleParentChange(value == null || value === '' ? '0' : String(value));
          },
        }}
      />

      <ProFormDependency name={['dataScope']}>
        {({ dataScope }) =>
          dataScope === 'SELECTED_UNITS' ? (
            <div className="mb-6">
              <label className="block mb-2 text-sm font-medium text-[color:var(--ant-color-text)]">
                {t('orgUnits')}
              </label>
              {unitTreeData.length > 0 ? (
                <div className="rounded-lg border border-[color:var(--ant-color-border-secondary)] bg-[color:var(--ant-color-fill-quaternary)] p-2.5">
                  <Tree
                    checkable
                    checkedKeys={unitCheckedKeys}
                    onCheck={(checked) => {
                      setUnitCheckedKeys(checked as string[]);
                    }}
                    treeData={unitTreeData}
                    defaultExpandAll
                    key={unitTreeVersion}
                    className="max-h-80 overflow-auto"
                  />
                </div>
              ) : (
                <div className="rounded-lg border border-dashed border-[color:var(--ant-color-border)] py-4 text-center text-sm text-[color:var(--ant-color-text-quaternary)]">
                  {t('noOrgUnitData')}
                </div>
              )}
            </div>
          ) : null
        }
      </ProFormDependency>

      <ProFormTextArea
        name="description"
        label={
          <span className="inline-flex items-center gap-2">
            {t('description')}
            <AiGenerateButton
              scene="DESCRIPTION"
              size="small"
              onGenerate={(content) => {
                formRef.current?.setFieldValue('description', content);
              }}
            />
          </span>
        }
        placeholder={t('descriptionPlaceholder')}
        fieldProps={{ allowClear: true, rows: 2 }}
      />

      {/* 权限树 */}
      <div className="mb-6">
        <label className="block mb-2 text-sm font-medium text-[color:var(--ant-color-text)]">
          {t('permissions')}
        </label>
        {permCapIds != null && (
          <p className="mb-1.5 text-xs text-[color:var(--ant-color-text-quaternary)]">
            {t('permCapHint')}
          </p>
        )}
        <Spin spinning={treeLoading}>
          {treeData.length > 0 ? (
            <div className="rounded-lg border border-[color:var(--ant-color-border-secondary)] bg-[color:var(--ant-color-fill-quaternary)] p-2.5">
              <Tree
                checkable
                checkedKeys={checkedKeys}
                onCheck={(checked) => {
                  setCheckedKeys(checked as string[]);
                }}
                treeData={treeData}
                defaultExpandAll
                key={treeVersion}
                className="max-h-80 overflow-auto"
              />
            </div>
          ) : (
            <div className="rounded-lg border border-dashed border-[color:var(--ant-color-border)] py-4 text-center text-sm text-[color:var(--ant-color-text-quaternary)]">
              {treeLoading ? '' : 'No permission data'}
            </div>
          )}
        </Spin>
      </div>

      {/* 字段权限：勾选 = 对该角色用户隐藏（黑名单语义，User 资源试点） */}
      <div className="mb-6">
        <label className="block mb-2 text-sm font-medium text-[color:var(--ant-color-text)]">
          {t('fieldPerm.title')}
        </label>
        <div className="rounded-lg border border-[color:var(--ant-color-border-secondary)] bg-[color:var(--ant-color-fill-quaternary)] p-2.5">
          <p className="mb-2 text-xs text-[color:var(--ant-color-text-quaternary)]">
            {t('fieldPerm.hint')}
          </p>
          <Checkbox.Group
            value={userHiddenFields}
            onChange={(vals) => setUserHiddenFields(vals as string[])}
            options={getUserFieldPermissionOptions(t)}
            className="flex flex-col gap-2"
          />
        </div>
      </div>
    </DrawerForm>
  );
};

export default RoleDrawer;
