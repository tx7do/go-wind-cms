import { Button, Modal, Skeleton, Table, Tag, Typography } from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { CheckCircleOutlined, ReloadOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import type {
  taskservicev1_InspectSystemTasksResponse,
  taskservicev1_SystemTaskFailure,
  taskservicev1_SystemTaskScheduleEntry,
  taskservicev1_SystemTaskStateSummary,
} from '@/api/generated/admin/service/v1';
import { useInspectSystemTasks } from '@/api/hooks/task';
import { formatDateTime } from '@/utils/date';
import { describeCronSpec } from '../constants';

const { Text } = Typography;

type ScheduleEntry = taskservicev1_SystemTaskScheduleEntry;
type StateSummary = taskservicev1_SystemTaskStateSummary;

/**
 * 系统级常驻任务弹窗（方案 C'：只读 asynq Inspector，零新表）。
 *
 * 数据来自 asynq 本身：
 *  - 调度计划表：cron + 下次/上次入队时间（上次为空 = 注册后从未运行）；
 *  - 运行状态表：active/pending/retry/archived 计数 + 最近失败明细
 *    （错误原文/失败时间/已重试次数，失败时间倒序、每类型最多 10 条）。
 * asynq 队列无命名空间：后端只汇总调度条目覆盖到的任务类型，
 * 共库错开 URI 后看到的即本实例自己的任务。
 */
const SystemTasksModal = ({
  open,
  onClose,
}: {
  open: boolean;
  onClose: () => void;
}) => {
  const { t } = useTranslation('task');
  const inspectQuery = useInspectSystemTasks({ enabled: open });

  const data: taskservicev1_InspectSystemTasksResponse | undefined =
    inspectQuery.data;

  const scheduleColumns: ColumnsType<ScheduleEntry> = [
    {
      title: t('sysTaskType'),
      dataIndex: 'taskType',
      render: (v: string) => (
        <Tag color="geekblue" className="!m-0 font-mono text-xs">
          {v}
        </Tag>
      ),
    },
    {
      title: t('sysTaskCron'),
      dataIndex: 'cronSpec',
      width: 190,
      render: (v: string) => {
        if (!v) return '-';
        const desc = describeCronSpec(v, t);
        return (
          <div className="flex flex-col items-start gap-0.5 leading-tight">
            <span className="rounded bg-slate-500/10 px-1.5 py-0.5 font-mono text-xs">
              {v}
            </span>
            {desc ? (
              <span className="text-[11px] text-slate-500 dark:text-slate-400">{desc}</span>
            ) : null}
          </div>
        );
      },
    },
    {
      title: t('sysTaskNext'),
      dataIndex: 'nextEnqueueAt',
      width: 165,
      render: (v?: string) =>
        v ? <span className="font-mono text-xs tabular-nums">{formatDateTime(v)}</span> : '-',
    },
    {
      title: t('sysTaskPrev'),
      dataIndex: 'prevEnqueueAt',
      width: 165,
      render: (v?: string) =>
        v ? (
          <span className="font-mono text-xs tabular-nums">{formatDateTime(v)}</span>
        ) : (
          <Text type="secondary" className="text-xs">
            {t('sysTaskNeverRun')}
          </Text>
        ),
    },
  ];

  const summaryColumns: ColumnsType<StateSummary> = [
    {
      title: t('sysTaskType'),
      dataIndex: 'taskType',
      render: (v: string) => (
        <Tag color="geekblue" className="!m-0 font-mono text-xs">
          {v}
        </Tag>
      ),
    },
    {
      title: t('sysTaskActive'),
      dataIndex: 'active',
      width: 80,
      align: 'center',
      render: (v: number) => <span className="font-mono tabular-nums">{v ?? 0}</span>,
    },
    {
      title: t('sysTaskPending'),
      dataIndex: 'pending',
      width: 80,
      align: 'center',
      render: (v: number) => <span className="font-mono tabular-nums">{v ?? 0}</span>,
    },
    {
      title: t('sysTaskRetry'),
      dataIndex: 'retry',
      width: 80,
      align: 'center',
      render: (v: number) =>
        v > 0 ? (
          <Tag color="warning" className="!m-0 min-w-[28px] text-center font-mono tabular-nums">
            {v}
          </Tag>
        ) : (
          <span className="font-mono tabular-nums text-slate-400">{v ?? 0}</span>
        ),
    },
    {
      title: t('sysTaskArchived'),
      dataIndex: 'archived',
      width: 80,
      align: 'center',
      render: (v: number) =>
        v > 0 ? (
          <Tag color="error" className="!m-0 min-w-[28px] text-center font-mono tabular-nums">
            {v}
          </Tag>
        ) : (
          <span className="font-mono tabular-nums text-slate-400">{v ?? 0}</span>
        ),
    },
  ];

  const failureColumns: ColumnsType<taskservicev1_SystemTaskFailure> = [
    {
      title: t('sysTaskType'),
      dataIndex: 'taskType',
      width: 170,
      render: (v: string) => <span className="font-mono text-xs">{v || '-'}</span>,
    },
    {
      title: t('sysTaskState'),
      dataIndex: 'state',
      width: 90,
      render: (v: string) => (
        <Tag color={v === 'archived' ? 'error' : 'warning'} className="!m-0 font-mono text-xs">
          {v}
        </Tag>
      ),
    },
    { title: t('sysTaskLastError'), dataIndex: 'lastError', ellipsis: true },
    {
      title: t('sysTaskFailedAt'),
      dataIndex: 'lastFailedAt',
      width: 165,
      render: (v?: string) =>
        v ? <span className="font-mono text-xs tabular-nums">{formatDateTime(v)}</span> : '-',
    },
    {
      title: t('sysTaskRetried'),
      key: 'retried',
      width: 85,
      align: 'center',
      render: (_: unknown, r) => (
        <span className="font-mono text-xs tabular-nums">
          {r.retried ?? 0}/{r.maxRetry ?? 0}
        </span>
      ),
    },
  ];

  const schedules: ScheduleEntry[] = data?.schedules ?? [];
  const summaries: StateSummary[] = data?.summaries ?? [];
  const failures: taskservicev1_SystemTaskFailure[] = summaries.flatMap(
    (s) => s.recentFailures ?? [],
  );

  return (
    <Modal
      title={
        <div className="flex items-center gap-3 pr-8">
          <span className="text-[15px] font-semibold">{t('sysTasksTitle')}</span>
          {data?.queue ? (
            <span className="rounded bg-blue-500/10 px-2 py-0.5 font-mono text-xs font-normal text-blue-500 dark:text-blue-400">
              {data.queue}
            </span>
          ) : null}
        </div>
      }
      open={open}
      onCancel={onClose}
      footer={
        <div className="flex items-center justify-between">
          <span className="text-xs text-slate-500 dark:text-slate-400">
            {data ? t('sysTaskQueueHint', { queue: data.queue ?? '' }) : ''}
          </span>
          <div className="flex items-center gap-2">
            <Button
              icon={<ReloadOutlined />}
              loading={inspectQuery.isFetching}
              onClick={() => inspectQuery.refetch()}
            >
              {t('sysTaskRefresh')}
            </Button>
            <Button type="primary" onClick={onClose}>
              {t('common:button.close')}
            </Button>
          </div>
        </div>
      }
      width={880}
      destroyOnHidden
    >
      {inspectQuery.isLoading && (
        <div className="py-4">
          <Skeleton active paragraph={{ rows: 6 }} />
        </div>
      )}
      {inspectQuery.isError && (
        <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-4 py-3 text-sm text-red-500">
          {inspectQuery.error?.message || t('sysTaskLoadFailed')}
        </div>
      )}
      {data && (
        <div className="space-y-4">
          {/* 调度计划 */}
          <section className="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50">
            <div className="mb-2.5 flex items-center gap-2">
              <span className="text-sm font-medium">{t('sysTaskSchedules')}</span>
              <span className="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300">
                {schedules.length}
              </span>
            </div>
            <Table
              columns={scheduleColumns}
              dataSource={schedules}
              pagination={false}
              rowKey="taskType"
              size="small"
              bordered
            />
          </section>

          {/* 运行状态 */}
          <section className="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50">
            <div className="mb-2.5 flex items-center gap-2">
              <span className="text-sm font-medium">{t('sysTaskStates')}</span>
              <span className="rounded-full bg-slate-500/15 px-2 py-0.5 font-mono text-[11px] text-slate-500 dark:text-slate-300">
                {summaries.length}
              </span>
            </div>
            <Table
              columns={summaryColumns}
              dataSource={summaries}
              pagination={false}
              rowKey="taskType"
              size="small"
              bordered
            />
          </section>

          {/* 最近失败 */}
          <section className="rounded-lg border border-slate-200 bg-slate-50/40 p-3.5 dark:border-[#263349] dark:bg-[#161f30]/50">
            <div className="mb-2.5 flex items-center gap-2">
              <span className="text-sm font-medium">{t('sysTaskFailures')}</span>
              <span
                className={`rounded-full px-2 py-0.5 font-mono text-[11px] ${
                  failures.length > 0
                    ? 'bg-red-500/15 text-red-500'
                    : 'bg-emerald-500/15 text-emerald-500'
                }`}
              >
                {failures.length}
              </span>
            </div>
            {failures.length === 0 ? (
              <div className="flex items-center gap-2 rounded-md border border-emerald-500/20 bg-emerald-500/5 px-3 py-2.5 text-xs text-emerald-600 dark:text-emerald-400">
                <CheckCircleOutlined />
                <span>{t('sysTaskNoFailures')}</span>
              </div>
            ) : (
              <Table
                columns={failureColumns}
                dataSource={failures}
                pagination={false}
                rowKey={(r) =>
                  `${r.taskType}-${r.state}-${r.lastFailedAt ?? ''}-${r.retried ?? 0}`
                }
                size="small"
                bordered
              />
            )}
          </section>
        </div>
      )}
    </Modal>
  );
};

export default SystemTasksModal;
