import { useEffect, useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import ListTable from '@/components/common/ListTable';
import TableExportButton from '@/components/common/TableExportButton';
import TableActions from '@/components/common/TableActions';
import {
  DrawerForm,
  ProFormText,
  ProFormTextArea,
  ProFormSwitch,
} from '@ant-design/pro-components';
import { Button, Tag, App, Form } from 'antd';
import { EditOutlined, DeleteOutlined, PlusOutlined, ApartmentOutlined, HistoryOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { aiservicev1_AiAgentApp as AiAgentApp } from '@/api/generated/admin/service/v1';
import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import {
  fetchListAiAgentApps,
  useDeleteAiAgentApp,
  useCreateAiAgentApp,
  useUpdateAiAgentApp,
} from '@/api/hooks/ai-agent';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import AgentRunsDrawer from './agent-runs-drawer';
import AgentCanvas from './agent-canvas';
import { ColumnSlidersIcon } from '@/components/common/columnSettingIcon';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';

// 从未知错误对象取本地化 message（request-client 拦截器已把 reason 译文写进 message）
const errMessage = (error: unknown, fallback: string): string => {
  if (error && typeof error === 'object' && 'message' in error) {
    const m = (error as { message?: unknown }).message;
    if (typeof m === 'string' && m) return m;
  }
  return fallback;
};

/**
 * AI Agent 编排应用列表（切片①）：
 * 基本信息与图 DSL（JSON 文本）在这里维护；可视化画布（@xyflow/react）与
 * 试运行在后续切片接入——图的结构校验届时由后端保存路径强校验。
 */
const AiAgentAppManagement = () => {
  const { t } = useTranslation('ai-agent');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [formOpen, setFormOpen] = useState(false);
  const [drawerForm] = Form.useForm();
  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(formOpen, () => setFormOpen(false));
  const [editing, setEditing] = useState<AiAgentApp | undefined>();
  const [runsApp, setRunsApp] = useState<AiAgentApp | undefined>();
  const [canvasApp, setCanvasApp] = useState<AiAgentApp | undefined>();

  useEffect(() => {
    if (!formOpen) return;
    drawerForm.resetFields();
    if (editing) {
      drawerForm.setFieldsValue({
        name: editing.name,
        description: editing.description,
        enabled: !!editing.enabled,
      });
    } else {
      drawerForm.setFieldsValue({ enabled: true });
    }
  }, [formOpen, editing, drawerForm]);

  const refresh = () => {
    actionRef.current?.reload();
    queryClient.invalidateQueries({ queryKey: ['listAiAgentApps'] });
  };

  const deleteMutation = useDeleteAiAgentApp();
  const createMutation = useCreateAiAgentApp();
  const updateMutation = useUpdateAiAgentApp();

  const handleDelete = async (record: AiAgentApp) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      refresh();
    } catch (error: unknown) {
      // 原始错误必须留在控制台：用户可见的那句翻译不包含服务端的原因
      console.error('delete ai agent app failed', error);
      message.error(errMessage(error, t('deleteFailed')));
    }
  };

  const handleSubmit = async (values: Record<string, unknown>) => {
    try {
      if (!editing?.id) {
        await createMutation.mutateAsync({ data: values as AiAgentApp });
        message.success(t('createSuccess'));
      } else {
        await updateMutation.mutateAsync({
          id: editing.id,
          data: { id: editing.id, ...values } as AiAgentApp,
          updateMask: 'name,description,enabled',
        });
        message.success(t('updateSuccess'));
      }
      setFormOpen(false);
      refresh();
      return true;
    } catch (error: unknown) {
      console.error('save ai agent app failed', error);
      message.error(errMessage(error, t('saveFailed')));
      return false;
    }
  };

  const columns: ProColumns<AiAgentApp>[] = [
    {
      title: t('name'),
      dataIndex: 'name',
      width: 220,
      ellipsis: true,
    },
    {
      title: t('description'),
      dataIndex: 'description',
      ellipsis: true,
      fieldProps: { allowClear: true },
      render: (_, record) => record.description || <span className="text-slate-400">-</span>,
    },
    {
      title: t('enabled'),
      dataIndex: 'enabled',
      width: 100,
      valueType: 'select',
      fieldProps: {
        allowClear: true,
        options: [
          { label: t('enabledOn'), value: true },
          { label: t('enabledOff'), value: false },
        ],
      },
      render: (_, record) =>
        record.enabled ? (
          <Tag color="success" className="m-0">
            {t('enabledOn')}
          </Tag>
        ) : (
          <Tag className="m-0">{t('enabledOff')}</Tag>
        ),
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 170,
      hideInSearch: true,
      render: (_, record) =>
        record.updatedAt ? (
          <span className="font-mono text-xs tabular-nums">
            {dayjs(record.updatedAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span className="text-slate-400">-</span>
        ),
    },
    {
      title: t('actions'),
      valueType: 'option',
      // 画布/编辑/运行台账/更多四个按钮实测约 341px（en 335），窄了必截断
      width: 310,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'canvas',
              label: t('openCanvas'),
              icon: <ApartmentOutlined />,
              onClick: () => setCanvasApp(record),
            },
            {
              key: 'edit',
              label: t('shortEdit'),
              icon: <EditOutlined />,
              onClick: () => {
                setEditing(record);
                setFormOpen(true);
              },
            },
            {
              key: 'runs',
              label: t('openRuns'),
              icon: <HistoryOutlined />,
              onClick: () => setRunsApp(record),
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

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <div className="page-container-content flex flex-col">
        <ListTable<AiAgentApp>
          actionRef={actionRef}
          columns={columns}
          request={async (params) => {
            const query = new PaginationQuery({
              paging: { page: params.current || 1, pageSize: params.pageSize || 20 },
              formValues: Object.fromEntries(
                Object.entries(params).filter(([key]) => !['current', 'pageSize'].includes(key)),
              ),
            });
            const response = await fetchListAiAgentApps(query);
            return { data: response.items || [], total: Number(response.total || 0), success: true };
          }}
          rowKey="id"
          search={{ labelWidth: 'auto', span: 6, defaultCollapsed: false }}
          pagination={{ defaultPageSize: TABLE.DEFAULT_PAGE_SIZE, showSizeChanger: true }}
          options={{ density: true, fullScreen: true, setting: { settingIcon: <ColumnSlidersIcon /> }, reload: true }}
          toolBarRender={() => [
            <TableExportButton key="export" fetcher={fetchListAiAgentApps} columns={columns} filename="ai-agent-apps" />,
            <Button
              key="create"
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditing(undefined);
                setFormOpen(true);
              }}
            >
              {t('common:button.add')}
            </Button>,
          ]}
          size="middle"
          bordered
        />
      </div>

      <DrawerForm
        form={drawerForm}
        title={editing ? t('common:modal.update', { moduleName: t('moduleName') }) : t('common:modal.create', { moduleName: t('moduleName') })}
        open={formOpen}
        onOpenChange={(v) => {
          // 关闭一律走 drawerProps.onClose 守卫；这里只放行打开
          if (v) setFormOpen(true);
        }}
        onValuesChange={handleValuesChange}
        drawerProps={{ destroyOnHidden: true, size: 640, onClose: guardClose }}
        onFinish={handleSubmit}
        layout="vertical"
      >
        <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionBasic')}
          </div>
          <ProFormText
            name="name"
            label={t('name')}
            rules={[{ required: true, message: t('requiredName') }]}
          />
          <ProFormTextArea
            name="description"
            label={t('description')}
            fieldProps={{ autoSize: { minRows: 2, maxRows: 5 }, style: { resize: 'none' } }}
          />
        </div>

        <div className="rounded-lg border border-slate-200 bg-slate-50/70 p-4 pb-1 dark:border-[#243247] dark:bg-[#0f172a]/55">
          <div className="mb-3 text-xs font-medium uppercase tracking-wider text-slate-500 dark:text-slate-400">
            {t('sectionStatus')}
          </div>
          <ProFormSwitch name="enabled" label={t('enabled')} />
        </div>
      </DrawerForm>

      <AgentCanvas open={!!canvasApp} app={canvasApp} onClose={() => { setCanvasApp(undefined); refresh(); }} />
      <AgentRunsDrawer open={!!runsApp} app={runsApp} onClose={() => setRunsApp(undefined)} />
    </ContentContainer>
  );
};

export default AiAgentAppManagement;
