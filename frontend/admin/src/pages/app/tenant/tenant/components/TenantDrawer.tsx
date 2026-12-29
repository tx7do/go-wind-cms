import { useEffect, useRef } from 'react';
import { App, Button } from 'antd';
import { DrawerForm, ProFormText, ProFormSelect, ProFormTextArea, ProFormDateTimePicker } from '@ant-design/pro-components';
import type { ProFormInstance } from '@ant-design/pro-components';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { toProtoTimestamp } from '@/utils/datetime';
import type {
  identityservicev1_Tenant,
  identityservicev1_Tenant_Type,
  identityservicev1_Tenant_Status,
  identityservicev1_Tenant_AuditStatus,
} from '@/api/generated/admin/service/v1';
import { useUpdateTenant, useCreateTenantWithAdminUser } from '@/api/hooks/tenant';
import {
  getTenantTypeOptions,
  getAuditStatusOptions,
  getTenantStatusOptions,
  SELECT_FILTER_PROPS,
} from '../constants';

interface TenantDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: identityservicev1_Tenant;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 租户编辑/创建 Drawer 组件（基于 DrawerForm）
 */
const TenantDrawer: React.FC<TenantDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('tenant');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);

  const updateMutation = useUpdateTenant();
  const createMutation = useCreateTenantWithAdminUser();


  // 套餐下拉数据

  // 当 Drawer 打开时，设置表单初始值
  useEffect(() => {
    if (open) {
      setTimeout(() => {
        if (mode === 'edit' && data && formRef.current) {
          formRef.current.setFieldsValue({
            name: data.name,
            code: data.code,
            tenantType: data.type,
            auditStatus: data.auditStatus,
            status: data.status,
            expiredAt: data.expiredAt,
            remark: data.remark,
          });
        } else if (formRef.current) {
          // 创建模式下的默认值
          formRef.current.setFieldsValue({
            tenantType: 'PAID',
            auditStatus: 'APPROVED',
            status: 'ON',
          });
        }
      }, 0);
    }
  }, [open, mode, data]);

  // 提交处理
  const handleSubmit = async (values: Record<string, string>) => {
    try {
      if (mode === 'create') {
        // 检查密码和确认密码是否一致
        if (values.password !== values.passwordConfirm) {
          message.error(t('passwordMismatch'));
          return false;
        }

        // 创建租户及管理员用户
        await createMutation.mutateAsync({
          tenant: {
            name: values.name,
            code: values.code,
            type: values.tenantType as identityservicev1_Tenant_Type,
            auditStatus: values.auditStatus as identityservicev1_Tenant_AuditStatus,
            status: values.status as identityservicev1_Tenant_Status,
            expiredAt: toProtoTimestamp(values.expiredAt),
            remark: values.remark,
          },
          user: {
            username: values.username,
            mobile: values.mobile,
            email: values.email,
            orgUnitIds: undefined,
            orgUnitNames: undefined,
            positionIds: undefined,
            positionNames: undefined,
            roleIds: undefined,
            roles: undefined,
            roleNames: undefined,
          },
          password: values.password,
        });
        message.success(t('createSuccess'));
      } else {
        // 更新租户
        if (!data?.id) {
          message.error(t('tenantIdMissing'));
          return false;
        }
        await updateMutation.mutateAsync({
          id: data.id,
          values: {
            name: values.name,
            code: values.code,
            type: values.tenantType as identityservicev1_Tenant_Type,
            auditStatus: values.auditStatus as identityservicev1_Tenant_AuditStatus,
            status: values.status as identityservicev1_Tenant_Status,
            expiredAt: toProtoTimestamp(values.expiredAt),
            remark: values.remark,
          },
        });
        message.success(t('updateSuccess'));
      }

      // 刷新列表
      queryClient.invalidateQueries({ queryKey: ['listTenants'] });

      // 重置表单并关闭
      formRef.current?.resetFields();
      onSuccess();
      onClose();

      return true;
    } catch (error: unknown) {
      console.error(mode === 'create' ? 'create tenant failed:' : 'update tenant failed:', error);
      message.error((error instanceof Error ? error.message : '') || (mode === 'create' ? t('createFailed') : t('updateFailed')));
      return false;
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        tenantType: 'PAID',
        auditStatus: 'APPROVED',
        status: 'ON',
      }}
      onFinish={handleSubmit}
      submitter={{
        render: (_, dom) => [
          <Button key="reset" onClick={() => formRef.current?.resetFields()}>
            {t('reset')}
          </Button>,
          ...dom,
        ],
      }}
      drawerProps={{
        destroyOnHidden: true,
        onClose: guardClose,
        size: 620,
      }}
      layout="vertical"
    >
      {/* 分组 1：基本信息 */}
      <div className="mb-5">
        <div
          className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
          style={{
            color: 'var(--gowind-secondary-text)',
            borderBottom: '1px solid var(--ant-color-border-secondary)',
          }}
        >
          {t('name')} &amp; {t('status')}
        </div>

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormText
            name="name"
            label={t('name')}
            placeholder={t('namePlaceholder')}
            rules={[
              { required: true, message: t('requiredName') },
              { max: 50, message: t('maxChars', { max: 50 }) },
            ]}
            fieldProps={{ allowClear: true }}
          />

          <ProFormText
            name="code"
            label={t('code')}
            placeholder={t('codePlaceholder')}
            rules={[
              { required: true, message: t('requiredCode') },
              { max: 50, message: t('maxChars', { max: 50 }) },
            ]}
            fieldProps={{ allowClear: true }}
          />
        </div>

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-3">
          <ProFormSelect
            name="tenantType"
            label={t('tenantType')}
            placeholder={t('tenantTypePlaceholder')}
            options={getTenantTypeOptions(t)}
            rules={[{ required: true, message: t('requiredType') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <ProFormSelect
            name="auditStatus"
            label={t('auditStatus')}
            placeholder={t('auditStatusPlaceholder')}
            options={getAuditStatusOptions(t)}
            rules={[{ required: true, message: t('requiredAuditStatus') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />

          <ProFormSelect
            name="status"
            label={t('status')}
            placeholder={t('statusPlaceholder')}
            options={getTenantStatusOptions(t)}
            rules={[{ required: true, message: t('requiredStatus') }]}
            fieldProps={SELECT_FILTER_PROPS}
          />
        </div>

        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormDateTimePicker
            name="expiredAt"
            label={t('expiredAt')}
            placeholder={t('expiredAtPlaceholder')}
            fieldProps={{ allowClear: true, showTime: true, style: { width: '100%' } }}
          />
        </div>

        <ProFormTextArea
          name="remark"
          label={t('remark')}
          placeholder={t('remarkPlaceholder')}
          fieldProps={{
            rows: 2,
            allowClear: true,
            maxLength: 500,
            showCount: true,
          }}
        />
      </div>

      {/* 分组 2：管理员账号配置（创建模式） */}
      {mode === 'create' && (
        <div>
          <div
            className="mb-3 pb-2 text-xs font-semibold tracking-wider uppercase"
            style={{
              color: 'var(--gowind-secondary-text)',
              borderBottom: '1px solid var(--ant-color-border-secondary)',
            }}
          >
            {t('adminSection')}
          </div>

          <ProFormText
            name="username"
            label={t('adminUsernameLabel')}
            placeholder={t('adminUsernamePlaceholder')}
            rules={[
              { required: true, message: t('requiredAdminUsername') },
              { max: 50, message: t('maxChars', { max: 50 }) },
            ]}
            fieldProps={{ allowClear: true }}
          />

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText.Password
              name="password"
              label={t('password')}
              placeholder={t('passwordPlaceholder')}
              rules={[
                { required: true, message: t('requiredPassword') },
                { min: 6, message: t('passwordMin', { min: 6 }) },
              ]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText.Password
              name="passwordConfirm"
              label={t('passwordConfirm')}
              placeholder={t('passwordConfirmPlaceholder')}
              rules={[
                { required: true, message: t('requiredPasswordConfirm') },
                { min: 6, message: t('passwordMin', { min: 6 }) },
                {
                  validator: async (_, value) => {
                    const password = formRef.current?.getFieldValue('password');
                    if (value && password !== value) {
                      return Promise.reject(new Error(t('passwordMismatch')));
                    }
                    return Promise.resolve();
                  },
                },
              ]}
              fieldProps={{ allowClear: true }}
            />
          </div>

          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <ProFormText
              name="mobile"
              label={t('mobile')}
              placeholder={t('mobilePlaceholder')}
              rules={[
                { required: true, message: t('requiredMobile') },
                { pattern: /^1[3-9]\d{9}$/, message: t('mobileInvalid') },
              ]}
              fieldProps={{ allowClear: true }}
            />

            <ProFormText
              name="email"
              label={t('email')}
              placeholder={t('emailPlaceholder')}
              rules={[
                { required: true, message: t('requiredEmail') },
                { type: 'email', message: t('emailInvalid') },
              ]}
              fieldProps={{ allowClear: true }}
            />
          </div>
        </div>
      )}
    </DrawerForm>
  );
};

export default TenantDrawer;
