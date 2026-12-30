import { useRef, useState } from 'react';
import type { ProColumns, ActionType } from '@ant-design/pro-components';
import TableExportButton from '@/components/common/TableExportButton';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { App, Button, Image, Tag, Tooltip, Typography, Upload, type UploadProps } from 'antd';
import type { mediaservicev1_MediaAsset } from '@/api/generated/admin/service/v1';
import {
  CopyOutlined,
  DeleteOutlined,
  EditOutlined,
  LinkOutlined,
  UploadOutlined,
} from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';

import { PaginationQuery } from '@/core';
import { TABLE } from '@/config/constants';
import { formatBytes } from '@/utils';
import {
  fetchListMediaAssets,
  uploadMediaAsset,
  useDeleteMediaAsset,
} from '@/api/hooks/media-asset';
import {
  assetTypeOptions,
  getAssetTypeColor,
  getAssetTypeLabel,
  getProcessingStatusColor,
  getProcessingStatusLabel,
  processingStatusOptions,
} from './constants';
import MediaAssetDrawer from './MediaAssetDrawer';
import MediaAssetDuplicatesModal from './MediaAssetDuplicatesModal';
import MediaAssetReferencesModal from './MediaAssetReferencesModal';
import { MediaAssetIcon } from './MediaAssetIcon';

const { Text } = Typography;

/**
 * 媒体资源列表页
 */
const MediaAssetList = () => {
  const { t } = useTranslation('media-asset');
  const actionRef = useRef<ActionType>(null);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [drawerMode, setDrawerMode] = useState<'create' | 'edit'>('create');
  const [editingRow, setEditingRow] = useState<mediaservicev1_MediaAsset | null>(null);
  const [duplicatesOpen, setDuplicatesOpen] = useState(false);
  const [referencesRow, setReferencesRow] = useState<{
    id?: string;
    filename?: string;
  } | null>(null);

  const openEdit = (record: mediaservicev1_MediaAsset) => {
    setEditingRow(record);
    setDrawerMode('edit');
    setDrawerOpen(true);
  };

  const deleteMutation = useDeleteMediaAsset({
    onSuccess: () => {
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listMediaAssets'] });
    },
    onError: (error: Error) => {
      message.error(error.message || t('deleteFailed'));
    },
  });

  /* 上传媒体资源（antd Upload customRequest 适配） */
  const handleUploadMediaAsset: UploadProps['customRequest'] = async (options) => {
    const { file, onSuccess, onError } = options;
    const uploadFileObj = file as File;
    try {
      await uploadMediaAsset(
        {
          fileDirectory: 'media',
          title: uploadFileObj.name,
        },
        uploadFileObj,
      );
      onSuccess?.({}, uploadFileObj);
      actionRef.current?.reload();
      queryClient.invalidateQueries({ queryKey: ['listMediaAssets'] });
      message.success(t('uploadSuccess'));
    } catch (error) {
      console.error('上传媒体资源失败', error);
      try {
        onError?.(error instanceof Error ? error : new Error(String(error ?? '')));
      } catch (callbackErr) {
        console.warn('上传错误回调执行失败', callbackErr);
      }
      const dupHint =
        error instanceof Error ? error.message : String(error ?? '');
      if (dupHint.includes('duplicate of media asset')) {
        message.warning(`${t('uploadDuplicate')}: ${dupHint}`);
      } else {
        message.error(t('uploadFailed'));
      }
    }
  };

  const rangePresets = [
    { label: t('dateRange.today'), value: [dayjs().startOf('day'), dayjs().endOf('day')] },
    {
      label: t('dateRange.yesterday'),
      value: [dayjs().subtract(1, 'day').startOf('day'), dayjs().subtract(1, 'day').endOf('day')],
    },
    { label: t('dateRange.thisWeek'), value: [dayjs().startOf('week'), dayjs().endOf('week')] },
    {
      label: t('dateRange.lastWeek'),
      value: [dayjs().subtract(1, 'week').startOf('week'), dayjs().subtract(1, 'week').endOf('week')],
    },
    { label: t('dateRange.thisMonth'), value: [dayjs().startOf('month'), dayjs().endOf('month')] },
    {
      label: t('dateRange.lastMonth'),
      value: [dayjs().subtract(1, 'month').startOf('month'), dayjs().subtract(1, 'month').endOf('month')],
    },
  ];

  const columns: ProColumns<mediaservicev1_MediaAsset>[] = [
    {
      title: t('filename'),
      dataIndex: 'filename',
      width: 260,
      fieldProps: {
        allowClear: true,
        placeholder: t('filenamePlaceholder'),
      },
      render: (_, record) => {
        const previewSrc =
          record.type === 'ASSET_TYPE_IMAGE' ? record.url : undefined;
        return (
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, minWidth: 0 }}>
            {previewSrc ? (
              <Image
                src={previewSrc}
                width={36}
                height={36}
                style={{
                  objectFit: 'cover',
                  borderRadius: 8,
                  border: '1px solid var(--ant-color-border-secondary)',
                  flexShrink: 0,
                }}
                fallback="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='36' height='36'/%3E"
              />
            ) : (
              <MediaAssetIcon record={record} size={36} />
            )}
            <div style={{ minWidth: 0, flex: 1 }}>
              <a
                onClick={() => openEdit(record)}
                style={{
                  display: 'block',
                  color: 'var(--gowind-primary-text, var(--ant-color-primary))',
                  fontWeight: 500,
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {record.filename || '—'}
              </a>
              {record.title && record.title !== record.filename && (
                <div
                  style={{
                    fontSize: 12,
                    color: 'var(--ant-color-text-tertiary)',
                    overflow: 'hidden',
                    textOverflow: 'ellipsis',
                    whiteSpace: 'nowrap',
                  }}
                >
                  {record.title}
                </div>
              )}
            </div>
          </div>
        );
      },
    },
    {
      title: t('type'),
      dataIndex: 'type',
      width: 96,
      valueType: 'select',
      fieldProps: {
        options: assetTypeOptions(t),
        allowClear: true,
        showSearch: true,
        placeholder: t('typePlaceholder'),
      },
      render: (_, record) => (
        <Tag color={getAssetTypeColor(record.type ?? '')} style={{ marginInlineEnd: 0 }}>
          {getAssetTypeLabel(t, record.type ?? '')}
        </Tag>
      ),
    },
    {
      title: t('processingStatus'),
      dataIndex: 'processingStatus',
      width: 108,
      valueType: 'select',
      fieldProps: {
        options: processingStatusOptions(t),
        allowClear: true,
        showSearch: true,
        placeholder: t('processingStatusPlaceholder'),
      },
      render: (_, record) => (
        <Tag
          color={getProcessingStatusColor(record.processingStatus ?? '')}
          style={{ marginInlineEnd: 0 }}
        >
          {getProcessingStatusLabel(t, record.processingStatus ?? '')}
        </Tag>
      ),
    },
    {
      // 搜索专用：时间范围 → created_at__gte/lte
      title: t('createdAtRange'),
      dataIndex: 'created_at_range',
      valueType: 'dateTimeRange',
      hideInTable: true,
      fieldProps: { showTime: true, presets: rangePresets },
      search: {
        transform: (value: Parameters<typeof dayjs>[0][]) => ({
          created_at__gte: value?.[0]
            ? dayjs(value[0]).format('YYYY-MM-DD HH:mm:ss')
            : undefined,
          created_at__lte: value?.[1]
            ? dayjs(value[1]).format('YYYY-MM-DD HH:mm:ss')
            : undefined,
        }),
      },
    },
    {
      title: t('size'),
      dataIndex: 'size',
      search: false,
      width: 96,
      align: 'right',
      render: (_, record) => (
        <span style={{ fontVariantNumeric: 'tabular-nums' }}>
          {formatBytes(Number(record.size || 0))}
        </span>
      ),
    },
    {
      title: t('storagePath'),
      dataIndex: 'storagePath',
      search: false,
      width: 220,
      ellipsis: true,
      render: (_, record) =>
        record.storagePath ? (
          <Text
            copyable={{ text: record.storagePath }}
            ellipsis={{ tooltip: record.storagePath }}
            style={{
              fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
              fontSize: 12,
              color: 'var(--ant-color-text-secondary)',
              maxWidth: '100%',
            }}
          >
            {record.storagePath}
          </Text>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('caption'),
      dataIndex: 'caption',
      search: false,
      width: 200,
      ellipsis: true,
      render: (_, record) =>
        record.caption ? (
          <Tooltip title={record.caption}>
            <span style={{ color: 'var(--ant-color-text-secondary)' }}>
              {record.caption}
            </span>
          </Tooltip>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('referenceCount'),
      dataIndex: 'referenceCount',
      search: false,
      width: 96,
      align: 'center',
      render: (_, record) => {
        const count = Number(record.referenceCount || 0);
        return (
          <a
            onClick={() => setReferencesRow(record)}
            style={{
              fontVariantNumeric: 'tabular-nums',
              fontWeight: count > 0 ? 600 : 400,
              color:
                count > 0
                  ? 'var(--gowind-primary-text, var(--ant-color-primary))'
                  : 'var(--ant-color-text-quaternary)',
            }}
          >
            {count}
          </a>
        );
      },
    },
    {
      title: t('createdAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 148,
      render: (_, record) =>
        record.createdAt ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 224,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'edit',
              label: t('common:button.edit'),
              icon: <EditOutlined />,
              onClick: () => openEdit(record),
            },
            {
              key: 'references',
              label: t('references.title'),
              icon: <LinkOutlined />,
              onClick: () => setReferencesRow(record),
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc', { moduleName: t('moduleName') }),
              },
              onClick: () => record.id && deleteMutation.mutate({ id: record.id }),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer>
      <ListTable<mediaservicev1_MediaAsset>
        actionRef={actionRef}
        columns={columns}
        headerTitle={t('assetList')}
        request={async (params) => {
          const query = new PaginationQuery({
            paging: {
              page: params.current || 1,
              pageSize: params.pageSize || TABLE.DEFAULT_PAGE_SIZE,
            },
            formValues: Object.fromEntries(
              Object.entries(params).filter(
                ([key]) => !['current', 'pageSize'].includes(key),
              ),
            ),
            orderBy: ['-created_at'],
          });

          const response = await fetchListMediaAssets(query);

          return {
            data: response.items || [],
            total: Number(response.total ?? 0),
            success: true,
          };
        }}
        rowKey="id"
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        pagination={{
          defaultPageSize: TABLE.DEFAULT_PAGE_SIZE,
          showSizeChanger: true,
          showQuickJumper: true,
        }}
        toolBarRender={() => [
          <Button
            key="duplicates"
            icon={<CopyOutlined />}
            onClick={() => setDuplicatesOpen(true)}
          >
            {t('duplicates.toolbar')}
          </Button>,
          <Upload
            key="upload"
            multiple={false}
            customRequest={handleUploadMediaAsset}
            showUploadList={false}
          >
            <Button type="primary" icon={<UploadOutlined />}>
              {t('upload')}
            </Button>
          </Upload>,
          <TableExportButton
            key="export"
            fetcher={fetchListMediaAssets}
            columns={columns}
            filename="media-assets"
          />,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: true,
        }}
        size="small"
        cardBordered={false}
        scroll={{ x: 1320 }}
      />

      <MediaAssetDrawer
        open={drawerOpen}
        mode={drawerMode}
        data={editingRow}
        onClose={() => {
          setDrawerOpen(false);
          setEditingRow(null);
        }}
        onSuccess={() => {
          actionRef.current?.reload();
        }}
      />

      <MediaAssetDuplicatesModal
        open={duplicatesOpen}
        onClose={() => setDuplicatesOpen(false)}
        onDeleteAsset={(id) => {
          deleteMutation.mutate({ id });
          setDuplicatesOpen(false);
        }}
        onCleanupGroup={(deleteIds) => {
          deleteIds.forEach((id) => deleteMutation.mutate({ id }));
          setDuplicatesOpen(false);
          message.success(t('duplicates.cleanupStarted', { count: deleteIds.length }));
        }}
      />

      <MediaAssetReferencesModal
        open={!!referencesRow}
        mediaAssetId={referencesRow?.id}
        mediaAssetName={referencesRow?.filename}
        onClose={() => setReferencesRow(null)}
      />
    </ContentContainer>
  );
};

export default MediaAssetList;
