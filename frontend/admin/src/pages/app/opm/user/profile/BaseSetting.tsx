import { useState } from 'react';
import { Form, Input, Select, Button, Tag, Typography, App, Segmented } from 'antd';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import type { identityservicev1_User as User } from '@/api/generated/admin/service/v1';
import {
  useGetUserProfile,
  useUpdateUserProfile,
} from '@/api/hooks/user-profile';
import { useAuthStore, useUserStore } from '@/stores';
import { formatDateTime } from '@/utils/date';
import { supportedLocales, localeNativeNames } from '@/locales';
import { getGenderOptions } from '../constants';
import UserAvatar from '@/components/common/UserAvatar';

interface InfoRowProps {
  label: string;
  children: React.ReactNode;
}

const InfoRow: React.FC<InfoRowProps> = ({ label, children }) => (
  <div className="flex items-start justify-between gap-3 py-2 text-xs">
    <span className="shrink-0 text-slate-500 dark:text-slate-400">{label}</span>
    <div className="min-w-0 text-right font-medium text-slate-800 dark:text-slate-200">
      {children}
    </div>
  </div>
);

const BaseSetting = () => {
  const { t } = useTranslation('profile');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [form] = Form.useForm();
  const [saving, setSaving] = useState(false);

  const { data: userData, isLoading } = useGetUserProfile();
  const user = userData as User | undefined | null;

  const updateMutation = useUpdateUserProfile({
    onSuccess: () => {
      message.success(t('saveSuccess'));
      queryClient.invalidateQueries({ queryKey: ['getMe'] });
      // 同步用户 store：顶栏/问候语读 useUserStore 快照（auth store 的 userInfo 仅登录期存在），不刷会残留旧昵称
      queryClient.fetchQuery({ queryKey: ['getMe'] }).then((info) => {
        if (!info) return;
        useUserStore.getState().setUserInfo(info as unknown as BasicUserInfo);
        useAuthStore.getState().setUserInfo(info as unknown as UserInfo);
      }).catch((err) => {
        console.error('Failed to refresh user info after profile save:', err);
      });
    },
    onError: (err: Error) => {
      console.error('Failed to update profile:', err);
      message.error(err.message || t('saveFailed'));
    },
  });

  const handleSave = async () => {
    try {
      const profileValues = (await form.validateFields()) as Record<string, unknown>;
      // email/mobile 由绑定流程管理，资料保存不携带
      delete profileValues.email;
      delete profileValues.mobile;
      if (!user?.id) return;
      setSaving(true);
      await updateMutation.mutateAsync({ id: user.id, values: profileValues });
    } catch (error) {
      // 表单校验失败时 Antd 已就地标红字段；其余错误落日志
      console.error('Failed to save profile:', error);
    } finally {
      setSaving(false);
    }
  };

  if (isLoading) return null;

  return (
    <div className="flex flex-col gap-4 lg:flex-row lg:items-start">
      {/* 左侧表单区 */}
      <div className="min-w-0 flex-1 rounded-lg border border-slate-200 bg-slate-50/70 p-5 dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="mb-4 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400">
          {t('sectionProfile')}
        </div>

        <Form
          form={form}
          layout="vertical"
          initialValues={{
            nickname: user?.nickname || '',
            realname: user?.realname || '',
            email: user?.email || '',
            mobile: user?.mobile || '',
            telephone: user?.telephone || '',
            gender: user?.gender || 'SECRET',
            region: user?.region || '',
            address: user?.address || '',
            description: user?.description || '',
            locale: user?.locale || undefined,
          }}
        >
          <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
            <Form.Item name="nickname" label={t('field.nickname')} rules={[{ required: true }]}>
              <Input allowClear placeholder={t('field.nickname')} />
            </Form.Item>
            <Form.Item name="realname" label={t('field.realname')}>
              <Input allowClear placeholder={t('field.realname')} />
            </Form.Item>
            <Form.Item name="email" label={t('field.email')}>
              <Input disabled className="font-mono" placeholder={t('field.email')} />
            </Form.Item>
            <Form.Item name="mobile" label={t('field.mobile')}>
              <Input disabled className="font-mono tabular-nums" placeholder={t('field.mobile')} />
            </Form.Item>
            <Form.Item name="telephone" label={t('field.telephone')}>
              <Input allowClear className="font-mono tabular-nums" placeholder={t('field.telephone')} />
            </Form.Item>
            <Form.Item name="gender" label={t('field.gender')}>
              <Segmented options={getGenderOptions(t)} />
            </Form.Item>
            <Form.Item name="region" label={t('field.region')}>
              <Input allowClear placeholder={t('field.region')} />
            </Form.Item>
            <Form.Item name="locale" label={t('field.locale')} tooltip={t('localeHint')}>
              <Select
                placeholder={t('field.locale')}
                allowClear
                // 用户偏好语言：影响后端通知/邮件文案语言，选项与界面语言包保持同一份清单
                options={supportedLocales.map((value) => ({ value, label: localeNativeNames[value] }))}
              />
            </Form.Item>
          </div>

          <Form.Item name="address" label={t('field.address')}>
            <Input allowClear placeholder={t('field.address')} />
          </Form.Item>

          <Form.Item name="description" label={t('field.description')} className="!mb-5">
            <Input.TextArea rows={3} allowClear placeholder={t('field.description')} />
          </Form.Item>

          <div className="flex justify-end border-t border-slate-200 pt-4 dark:border-[#243247]">
            <Button type="primary" loading={saving} onClick={handleSave}>
              {t('save')}
            </Button>
          </div>
        </Form>
      </div>

      {/* 右侧头像与账号概览卡片 */}
      <div className="w-full shrink-0 rounded-lg border border-slate-200 bg-slate-50/70 p-5 lg:w-[320px] dark:border-[#243247] dark:bg-[#0f172a]/55">
        <div className="flex flex-col items-center border-b border-slate-200 pb-5 dark:border-[#243247]">
          {/* CMS 生成层无 UploadAvatar/DeleteAvatar RPC，头像仅展示（上传走用户管理/媒体库） */}
          <UserAvatar user={user} size={88} fontSize={36} />
          <div className="mt-3 text-base font-semibold text-slate-900 dark:text-slate-100">
            {user?.realname || user?.nickname || user?.username || '-'}
          </div>
          {user?.username && (
            <Typography.Text
              copyable={{ text: user.username }}
              className="!mb-0 mt-1 inline-flex items-center rounded border border-slate-200 bg-white px-2 py-0.5 font-mono text-xs text-slate-600 dark:border-[#2a394f] dark:bg-[#131c2e] dark:text-slate-300"
            >
              @{user.username}
            </Typography.Text>
          )}
        </div>

        <div className="mt-3 divide-y divide-slate-200/70 dark:divide-[#1e293b]">
          <InfoRow label={t('info.roleNames')}>
            {user?.roleNames?.length ? (
              <div className="flex flex-wrap justify-end gap-1">
                {user.roleNames.map((role) => (
                  <Tag key={role} color="purple" className="!m-0">
                    {role}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.orgUnitNames')}>
            {user?.orgUnitNames?.length ? (
              <div className="flex flex-wrap justify-end gap-1">
                {user.orgUnitNames.map((org) => (
                  <Tag key={org} className="!m-0">
                    {org}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.positionNames')}>
            {user?.positionNames?.length ? (
              <div className="flex flex-wrap justify-end gap-1">
                {user.positionNames.map((pos) => (
                  <Tag key={pos} color="blue" className="!m-0">
                    {pos}
                  </Tag>
                ))}
              </div>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.tenantName')}>
            {user?.tenantName || <span className="text-slate-400">-</span>}
          </InfoRow>
          <InfoRow label={t('info.lastLoginAt')}>
            <span className="font-mono tabular-nums">
              {formatDateTime(user?.lastLoginAt) || '-'}
            </span>
          </InfoRow>
          <InfoRow label={t('info.lastLoginIp')}>
            {user?.lastLoginIp ? (
              <Typography.Text
                copyable={{ text: user.lastLoginIp }}
                className="!mb-0 font-mono text-xs tabular-nums text-slate-800 dark:text-slate-200"
              >
                {user.lastLoginIp}
              </Typography.Text>
            ) : (
              <span className="text-slate-400">-</span>
            )}
          </InfoRow>
          <InfoRow label={t('info.createdAt')}>
            <span className="font-mono tabular-nums">
              {formatDateTime(user?.createdAt) || '-'}
            </span>
          </InfoRow>
        </div>
      </div>
    </div>
  );
};

export default BaseSetting;
