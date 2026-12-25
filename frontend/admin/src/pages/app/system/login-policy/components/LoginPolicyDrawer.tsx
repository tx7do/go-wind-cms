import { useRef, useState } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormDigit,
  ProFormSelect,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { authenticationservicev1_LoginPolicy as LoginPolicy } from '@/api/generated/admin/service/v1';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { useCreateLoginPolicy, useUpdateLoginPolicy } from '@/api/hooks/login-policy';
import { getPolicyTypeOptions, getPolicyMethodOptions } from '../constants';

interface LoginPolicyDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: LoginPolicy;
  onClose: () => void;
  onSuccess: () => void;
}

/**
 * 登录策略编辑/创建抽屉组件
 */
const LoginPolicyDrawer: React.FC<LoginPolicyDrawerProps> = ({
  open,
  mode,
  data,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('login-policy');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);

  // 创建策略
  const createMutation = useCreateLoginPolicy({
    onSuccess: () => {
      message.success(t('createSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listLoginPolicies'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新策略
  const updateMutation = useUpdateLoginPolicy({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      onSuccess();
      onClose();
      queryClient.invalidateQueries({ queryKey: ['listLoginPolicies'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: Record<string, unknown>) => {
    setConfirmLoading(true);

    try {
      // target_id 是 proto uint32：留空不传，避免空串/undefined 触发 protojson 400
      const payload: Record<string, unknown> = { ...values };
      if (payload.targetId === undefined || payload.targetId === null) {
        delete payload.targetId;
      }
      if (mode === 'create') {
        await createMutation.mutateAsync(payload as Parameters<typeof createMutation.mutateAsync>[0]);
      } else if (data?.id) {
        await updateMutation.mutateAsync({ id: data.id, values: payload as Parameters<typeof updateMutation.mutateAsync>[0]['values'] });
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
      initialValues={mode === 'edit' ? { ...data } : undefined}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: {
          onClick: guardClose,
        },
      }}
      drawerProps={{
        destroyOnHidden: true,
        onClose: guardClose,
        size: 520,
      }}
      layout="horizontal"
      labelCol={{ flex: '0 0 120px' }}
      wrapperCol={{ flex: 'auto' }}
    >
      {/* proto 中 target_id 是 uint32（目标用户ID）；IP/MAC/地区类策略应留空，限制内容填"策略值" */}
      <ProFormDigit
        name="targetId"
        label={t('targetId')}
        placeholder={t('targetIdPlaceholder')}
        fieldProps={{
          precision: 0,
          min: 0,
        }}
      />

      <ProFormSelect
        name="type"
        label={t('type')}
        placeholder={t('typePlaceholder')}
        options={getPolicyTypeOptions(t)}
        rules={[{ required: true, message: t('requiredType') }]}
        fieldProps={{
          showSearch: true,
          filterOption: (input: string, option?: { label?: string }) =>
            String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
        }}
      />

      <ProFormSelect
        name="method"
        label={t('method')}
        placeholder={t('methodPlaceholder')}
        options={getPolicyMethodOptions(t)}
        rules={[{ required: true, message: t('requiredMethod') }]}
        fieldProps={{
          showSearch: true,
          filterOption: (input: string, option?: { label?: string }) =>
            String(option?.label ?? '').toLowerCase().includes(input.toLowerCase()),
        }}
      />

      <ProFormText
        name="value"
        label={t('value')}
        placeholder={t('valuePlaceholder')}
        rules={[{ required: true, message: t('requiredValue') }]}
        fieldProps={{
          allowClear: true,
        }}
      />

      <ProFormTextArea
        name="reason"
        label={t('reason')}
        placeholder={t('reasonPlaceholder')}
        fieldProps={{
          allowClear: true,
          rows: 3,
        }}
      />
    </DrawerForm>
  );
};

export default LoginPolicyDrawer;
