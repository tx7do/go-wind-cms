import { useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import {
  ModalForm,
  DrawerForm,
  ProFormText,
  ProFormTextArea,
  ProFormSelect,
  ProFormSwitch,
  ProFormDependency,
} from '@ant-design/pro-components';
import { App, Button, Tag, Typography } from 'antd';
import { CopyOutlined, DeleteOutlined, EditOutlined, PlusOutlined, ThunderboltOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  notifyservicev1_Channel,
  notifyservicev1_NotificationChannel,
  notifyservicev1_NotificationRule as NotificationRule,
} from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import {
  fetchListNotificationRules,
  useCreateNotificationRule,
  useDeleteNotificationRule,
  useTestDispatchNotification,
  useUpdateNotificationRule,
} from '@/api/hooks/notification-rule';
import { fetchListNotificationChannels } from '@/api/hooks/notification-channel';
import { fetchListUsers } from '@/api/hooks/user';
import { useUserStore } from '@/stores/user';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { searchOptionRender } from '@/components/common/searchSubmitter';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';

// 从未知错误对象取本地化 message（request-client 拦截器已把 reason 译文写进 message）
const errMessage = (error: unknown, fallback: string): string => {
  if (error && typeof error === 'object' && 'message' in error) {
    const m = (error as { message?: unknown }).message;
    if (typeof m === 'string' && m) return m;
  }
  return fallback;
};

/**
 * 通知路由规则管理（事件 → 渠道 + 渠道参数 + 订阅者）
 *
 * 订阅并入路由规则后的形态：同一事件允许多条规则（多渠道扇出），
 * 路由解析取首条（平台规则靠前），扇出逐条消费。
 * 平台管理员管平台路由规则（tenant_id=0）+ 全部租户规则；
 * 租户管理员只见本租户订阅规则、只能订阅白名单事件，归属由服务端按身份定。
 *
 * 删掉一行 = 「这个事件不再（经该渠道）通知」：服务端不会在下次启动补回来。
 */

const CHANNEL_COLORS: Record<notifyservicev1_Channel, string> = {
  EMAIL: 'blue',
  WEBHOOK: 'purple',
  INTERNAL: 'cyan',
  SMS: 'cyan',
  EXT: 'geekblue',
  CHANNEL_UNSPECIFIED: 'default',
};

// 租户可订阅的事件白名单（镜像服务端 isSubscribableEventForRule）
const TENANT_SUBSCRIBABLE_EVENTS = [
  'INTERNAL_MESSAGE',
  'MONITOR_ALERT',
  'QUOTA_EXCEEDED',
  'POST_PUBLISHED',
  'POST_UPDATED',
  'PAGE_PUBLISHED',
  'PAGE_UPDATED',
] as const;

// 平台路由规则的事件全集（平台级系统事件 + 订阅事件；渠道测试类事件走渠道页测试按钮，不在此配）
const PLATFORM_RULE_EVENTS = [
  ...TENANT_SUBSCRIBABLE_EVENTS,
  'SYSTEM_NOTIFY',
  'PASSWORD_RESET_CODE',
  'CHANNEL_TEST_EMAIL',
  'CHANNEL_TEST_SMS',
  'CHANNEL_TEST_EXT',
] as const;

const WEBHOOK_SIGN_STYLES = ['CUSTOM', 'NONE', 'DINGTALK', 'FEISHU', 'WECOM'] as const;

// 编辑时 update mask：event_type（路由锚不漂移）与 webhookSecret（空=保留存量）刻意排除
const RULE_UPDATE_MASK =
  'channel,channelId,isAsync,isEnabled,remark,webhookUrl,webhookSignStyle,webhookPayloadTemplate,smsTemplateCode,userIds,emails,phones';

const NotificationRulePage = () => {
  const { t } = useTranslation('notification-rule');
  const actionRef = useRef<ActionType>(null);
  const { message } = App.useApp();

  // 身份分支：平台管理员见全量事件与租户规则；租户管理员限白名单事件、只见本租户规则
  const isPlatformAdmin = useUserStore((s) => s.accessCodes.includes('sys:platform_admin'));

  const [formOpen, setFormOpen] = useState(false);
  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(formOpen, () => setFormOpen(false));
  const [formMode, setFormMode] = useState<'create' | 'edit'>('create');
  const [selected, setSelected] = useState<NotificationRule | undefined>();
  const [testTarget, setTestTarget] = useState<NotificationRule | undefined>();

  const refresh = () => actionRef.current?.reload();

  const eventTypeOptions = useMemo(
    () =>
      (isPlatformAdmin ? PLATFORM_RULE_EVENTS : TENANT_SUBSCRIBABLE_EVENTS).map((value) => ({
        value,
        label: t(`eventTypeMap.${value}`),
      })),
    [isPlatformAdmin, t],
  );

  const channelOptions = useMemo(
    () =>
      (['EMAIL', 'WEBHOOK', 'INTERNAL', 'SMS', 'EXT'] as const).map((value) => ({
        value,
        label: t(`channelMap.${value}`),
      })),
    [t],
  );

  const createMutation = useCreateNotificationRule();
  const updateMutation = useUpdateNotificationRule();
  const deleteMutation = useDeleteNotificationRule();
  const testMutation = useTestDispatchNotification();

  const handleDelete = async (record: NotificationRule) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      refresh();
    } catch (error) {
      // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
      console.error('delete notification rule failed', error);
      message.error(errMessage(error, t('deleteFailed')));
    }
  };

  const handleSubmit = async (values: Record<string, unknown>) => {
    const data = {
      eventType: values.eventType,
      channel: values.channel,
      channelId: values.channelId || undefined,
      isAsync: !!values.isAsync,
      isEnabled: !!values.isEnabled,
      remark: values.remark,
      webhookUrl: values.webhookUrl,
      webhookSecret: values.webhookSecret || undefined,
      webhookSignStyle: values.webhookSignStyle,
      webhookPayloadTemplate: values.webhookPayloadTemplate,
      smsTemplateCode: values.smsTemplateCode,
      userIds: values.userIds,
      emails: values.emails,
      phones: values.phones,
    };
    try {
      if (formMode === 'create') {
        await createMutation.mutateAsync({ data: data as unknown as NotificationRule });
        message.success(t('createSuccess'));
      } else if (selected?.id) {
        await updateMutation.mutateAsync({
          id: selected.id,
          data: data as unknown as NotificationRule,
          // event_type/webhookSecret 刻意不进掩码：路由锚不漂移；密钥空 = 保留存量
          updateMask: RULE_UPDATE_MASK,
        });
        message.success(t('updateSuccess'));
      }
      setFormOpen(false);
      refresh();
      return true;
    } catch (error) {
      console.error('save notification rule failed', error);
      message.error(errMessage(error, t('saveFailed')));
      return false;
    }
  };

  const handleTestDispatch = async (values: { target?: string }) => {
    if (!testTarget?.id) return false;
    try {
      const resp = await testMutation.mutateAsync({
        id: testTarget.id,
        target: values.target || undefined,
      });
      // 异步规则回 SENDING：这次只是「已交给队列」，说「已投递」而不说「已送达」
      message.success(
        resp.status === 'SENDING'
          ? t('testDispatchQueued', { id: resp.deliveryId })
          : t('testDispatchSent', { id: resp.deliveryId }),
      );
      setTestTarget(undefined);
      return true;
    } catch (error) {
      console.error('test dispatch failed', error);
      message.error(errMessage(error, t('testDispatchFailed')));
      return false;
    }
  };

  // subscribers 列：按渠道渲染受众（INTERNAL 用户 ID 芯片 / EMAIL 地址 / SMS 号码 / WEBHOOK 可复制地址）
  const renderSubscribers = (record: NotificationRule) => {
    switch (record.channel) {
      case 'INTERNAL':
        return record.userIds?.length ? (
          <span>
            {record.userIds.map((uid) => (
              <Tag key={uid} className="m-0 mr-1 mb-1" color="cyan">{`#${uid}`}</Tag>
            ))}
          </span>
        ) : (
          '-'
        );
      case 'EMAIL':
        return record.emails?.length ? record.emails.join('、') : '-';
      case 'SMS':
        return record.phones?.length ? record.phones.join('、') : '-';
      case 'WEBHOOK':
        return record.webhookUrl ? (
          <Typography.Text copyable={{ icon: <CopyOutlined />, text: record.webhookUrl }} className="text-xs">
            {record.webhookUrl}
          </Typography.Text>
        ) : (
          '-'
        );
      default:
        return '-';
    }
  };

  const columns: ProColumns<NotificationRule>[] = [
    {
      title: t('eventType'),
      dataIndex: 'eventType',
      width: 150,
      valueType: 'select',
      fieldProps: { options: eventTypeOptions },
      render: (_, record) => (record.eventType ? t(`eventTypeMap.${record.eventType}`) : '-'),
    },
    {
      title: t('channel'),
      dataIndex: 'channel',
      width: 110,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        showSearch: true,
        options: channelOptions,
      },
      render: (_, record) =>
        record.channel ? (
          <Tag color={CHANNEL_COLORS[record.channel]} className="m-0">
            {t(`channelMap.${record.channel}`)}
          </Tag>
        ) : (
          '-'
        ),
    },
    {
      title: t('subscribers'),
      dataIndex: 'subscribers',
      width: 260,
      hideInSearch: true,
      render: (_, record) => renderSubscribers(record),
    },
    {
      title: t('isAsync'),
      dataIndex: 'isAsync',
      width: 100,
      tooltip: t('isAsyncHint'),
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('isAsyncOn'), value: true },
          { label: t('isAsyncOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.isAsync ? (
          <Tag color="geekblue" className="m-0">{t('isAsyncOn')}</Tag>
        ) : (
          <Tag className="m-0">{t('isAsyncOff')}</Tag>
        ),
    },
    {
      title: t('isEnabled'),
      dataIndex: 'isEnabled',
      width: 100,
      tooltip: t('isEnabledHint'),
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('enabledOn'), value: true },
          { label: t('enabledOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.isEnabled ? (
          <Tag color="success" className="m-0">{t('enabledOn')}</Tag>
        ) : (
          <Tag className="m-0">{t('enabledOff')}</Tag>
        ),
    },
    {
      title: t('remark'),
      dataIndex: 'remark',
      width: 220,
      ellipsis: true,
      hideInSearch: true,
      render: (_, record) => record.remark || '-',
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 170,
      valueType: 'dateTime',
      hideInSearch: true,
    },
    {
      title: t('actions'),
      valueType: 'option',
      // 编辑规则+测试投递+删除 三个图标+文字按钮实测需 284px，240 会被截断
      width: 290,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('edit'),
              icon: <EditOutlined />,
              onClick: () => {
                setFormMode('edit');
                setSelected(record);
                setFormOpen(true);
              },
            },
            {
              // 站内信规则不给测试按钮：它需要一条真实的消息本体，填个收件人 ID 测不出东西
              key: 'test',
              label: t('testDispatch'),
              icon: <ThunderboltOutlined />,
              hidden: record.channel === 'INTERNAL',
              tooltip: t('testDispatchHint'),
              onClick: () => setTestTarget(record),
            },
            {
              key: 'delete',
              label: t('delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: { title: t('deleteConfirm') },
              onClick: () => handleDelete(record),
            },
          ]}
        />
      ),
    },
  ];

  // SMS 规则可选钉渠道行（留空 = 投递时自选第一个启用的 SMS 渠道）
  const smsChannelRequest = async (): Promise<{ label: string; value: string }[]> => {
    const resp = await fetchListNotificationChannels(
      new PaginationQuery({ paging: { page: 1, pageSize: 100 } }),
    );
    return (resp.items || [])
      .filter((ch: notifyservicev1_NotificationChannel) => ch.type === 'SMS')
      .map((ch) => ({ label: ch.name || `#${ch.id}`, value: String(ch.id) }));
  };

  // INTERNAL 受众的用户多选数据源
  const usersRequest = async (): Promise<{ label: string; value: string }[]> => {
    const resp = await fetchListUsers(new PaginationQuery({ paging: { page: 1, pageSize: 500 } }));
    return (resp.items || []).map((u) => ({
      label: u.nickname ? `${u.nickname} (#${u.id})` : `#${u.id}`,
      value: String(u.id),
    }));
  };

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<NotificationRule>
          headerTitle={t('moduleName', { defaultValue: '通知规则' })}
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListNotificationRules(query);
            return { data: response.items || [], total: Number(response.total) || 0, success: true };
          }}
          rowKey="id"
          search={{ optionRender: searchOptionRender, labelWidth: 'auto', defaultCollapsed: false, collapseRender: false }}
          pagination={{
            defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
            showSizeChanger: true,
          }}
          options={{ density: true, fullScreen: true, setting: { settingIcon: <ColumnSlidersIcon /> }, reload: true }}
          toolBarRender={() => [
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setFormMode('create');
                setSelected(undefined);
                setFormOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          size="middle"
          bordered
          scroll={{ x: 1280 }}
        />
      </div>

      <DrawerForm
        title={formMode === 'create' ? t('common:modal.create', { moduleName: t('title') }) : t('common:modal.update', { moduleName: t('title') })}
        open={formOpen}
        onOpenChange={(v) => {
          // 关闭一律走 drawerProps.onClose 守卫；这里只放行打开
          if (v) setFormOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 680, onClose: guardClose }}
        submitTimeout={3000}
        onFinish={handleSubmit}
        initialValues={
          formMode === 'create'
            ? { channel: isPlatformAdmin ? 'EMAIL' : 'WEBHOOK', webhookSignStyle: 'CUSTOM', isAsync: true, isEnabled: true }
            : { ...selected }
        }
        layout="horizontal"
        labelCol={{ flex: '0 0 120px' }}
        wrapperCol={{ flex: 'auto' }}
      >
        <ProFormSelect
          name="eventType"
          label={t('eventType')}
          options={eventTypeOptions}
          disabled={formMode === 'edit'}
          rules={[{ required: true, message: t('requiredEventType') }]}
          fieldProps={{ showSearch: true }}
        />
        <ProFormSelect
          name="channel"
          label={t('channel')}
          options={channelOptions}
          rules={[{ required: true, message: t('requiredChannel') }]}
        />
        <ProFormSwitch
          name="isAsync"
          label={t('isAsync')}
          tooltip={t('isAsyncHint')}
          fieldProps={{ checkedChildren: t('isAsyncOn'), unCheckedChildren: t('isAsyncOff') }}
        />

        {/* 按渠道切换的受众/参数编辑器 */}
        <ProFormDependency name={['channel']}>
          {({ channel }) => {
            switch (channel) {
              case 'WEBHOOK':
                return (
                  <>
                    <ProFormText
                      name="webhookUrl"
                      label={t('webhookUrl')}
                      placeholder="https://"
                      tooltip={t('webhookUrlHint')}
                      rules={[{ required: true, message: t('requiredWebhookUrl') }]}
                      fieldProps={{ className: 'font-mono' }}
                    />
                    <ProFormText.Password
                      name="webhookSecret"
                      label={t('webhookSecret')}
                      placeholder={
                        formMode === 'edit' && selected?.hasWebhookSecret ? t('webhookSecretKeep') : undefined
                      }
                      tooltip={t('webhookSecretHint')}
                    />
                    <ProFormSelect
                      name="webhookSignStyle"
                      label={t('webhookSignStyle')}
                      options={WEBHOOK_SIGN_STYLES.map((v) => ({ value: v, label: t(`signStyleMap.${v}`) }))}
                    />
                    <ProFormTextArea
                      name="webhookPayloadTemplate"
                      label={t('webhookPayloadTemplate')}
                      tooltip={t('webhookPayloadTemplateHint')}
                      placeholder='{"msgtype":"text","text":{"content":"{{title}}"}}'
                      fieldProps={{ rows: 3, className: 'font-mono' }}
                    />
                  </>
                );
              case 'SMS':
                return (
                  <>
                    <ProFormSelect
                      name="channelId"
                      label={t('smsChannel')}
                      tooltip={t('smsChannelHint')}
                      request={smsChannelRequest}
                      fieldProps={{ allowClear: true }}
                    />
                    <ProFormText
                      name="smsTemplateCode"
                      label={t('smsTemplateCode')}
                      tooltip={t('smsTemplateCodeHint')}
                      rules={[{ required: true, message: t('requiredSmsTemplateCode') }]}
                      fieldProps={{ className: 'font-mono' }}
                    />
                    <ProFormSelect
                      name="phones"
                      label={t('subscriberPhones')}
                      mode="tags"
                      fieldProps={{ open: false, tokenSeparators: [',', ' '] }}
                      rules={[{ required: true, message: t('requiredSubscribers') }]}
                    />
                  </>
                );
              case 'INTERNAL':
                return (
                  <ProFormSelect
                    name="userIds"
                    label={t('subscriberUsers')}
                    mode="multiple"
                    request={usersRequest}
                    rules={[{ required: true, message: t('requiredSubscribers') }]}
                    fieldProps={{ showSearch: true, filterOption: true, optionFilterProp: 'label' }}
                  />
                );
              case 'EMAIL':
                return (
                  <ProFormSelect
                    name="emails"
                    label={t('subscriberEmails')}
                    mode="tags"
                    fieldProps={{ open: false, tokenSeparators: [',', ' '] }}
                    rules={[{ required: true, message: t('requiredSubscribers') }]}
                  />
                );
              default:
                return null;
            }
          }}
        </ProFormDependency>

        <ProFormSwitch name="isEnabled" label={t('isEnabled')} />
        <ProFormTextArea
          name="remark"
          label={t('remark')}
          fieldProps={{ rows: 2 }}
        />
      </DrawerForm>

      <ModalForm<{ target?: string }>
        title={t('testDispatchTitle', {
          event: testTarget?.eventType ? t(`eventTypeMap.${testTarget.eventType}`) : '',
        })}
        width={480}
        open={!!testTarget}
        onOpenChange={(open) => {
          if (!open) setTestTarget(undefined);
        }}
        modalProps={{ destroyOnHidden: true }}
        submitTimeout={10000}
        onFinish={handleTestDispatch}
      >
        <ProFormText
          name="target"
          label={t('testTarget')}
          placeholder={t('testTargetPlaceholder')}
          tooltip={t('testTargetHint')}
        />
      </ModalForm>
    </ContentContainer>
  );
};

export default NotificationRulePage;
