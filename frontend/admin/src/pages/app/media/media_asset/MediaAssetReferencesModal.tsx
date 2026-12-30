import { Empty, Modal, Spin, Table, Tag, Typography } from 'antd';
import { LinkOutlined } from '@ant-design/icons';
import type { ColumnsType } from 'antd/es/table';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';

import { type mediaservicev1_MediaAssetReference } from '@/api/generated/admin/service/v1';
import { useListMediaAssetReferences } from '@/api/hooks/media-asset';

const { Text } = Typography;

/**
 * 媒体引用关系弹窗：哪些文章/页面在使用该资源（引用图谱查询面）。
 */
const MediaAssetReferencesModal: React.FC<{
  open: boolean;
  mediaAssetId?: string;
  mediaAssetName?: string;
  onClose: () => void;
}> = ({ open, mediaAssetId, mediaAssetName, onClose }) => {
  const { t } = useTranslation('media-asset');
  const navigate = useNavigate();
  const { data, isLoading } = useListMediaAssetReferences(
    open ? mediaAssetId : undefined,
  );
  const items = data?.items || [];

  const handleJump = (record: mediaservicev1_MediaAssetReference) => {
    if (!record.sourceId) return;
    const base =
      record.sourceType === 'post' ? '/content/posts/edit/' : '/content/pages/edit/';
    onClose();
    navigate(`${base}${record.sourceId}`);
  };

  const columns: ColumnsType<mediaservicev1_MediaAssetReference> = [
    {
      title: t('references.sourceType'),
      dataIndex: 'sourceType',
      width: 88,
      render: (value) => (
        <Tag
          color={value === 'post' ? 'blue' : 'purple'}
          style={{ marginInlineEnd: 0 }}
        >
          {value === 'post' ? t('references.post') : t('references.page')}
        </Tag>
      ),
    },
    {
      title: 'ID',
      dataIndex: 'sourceId',
      width: 72,
      render: (value) => (
        <Text
          type="secondary"
          style={{
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{value}
        </Text>
      ),
    },
    {
      title: t('references.sourceTitle'),
      dataIndex: 'sourceTitle',
      ellipsis: true,
      render: (value, record) =>
        value ? (
          <a
            onClick={() => handleJump(record)}
            style={{
              color: 'var(--gowind-primary-text, var(--ant-color-primary))',
              fontWeight: 500,
            }}
          >
            {value}
          </a>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>
            {t('references.sourceMissing')}
          </span>
        ),
    },
    {
      title: t('references.field'),
      dataIndex: 'field',
      width: 108,
      render: (value) => {
        const map: Record<string, [string, string]> = {
          body: [t('references.fieldBody'), 'blue'],
          thumbnail: [t('references.fieldThumbnail'), 'cyan'],
          cover: [t('references.fieldCover'), 'geekblue'],
        };
        const [label, color] =
          map[String(value)] || [String(value ?? ''), 'default'];
        return (
          <Tag color={color} style={{ marginInlineEnd: 0 }}>
            {label}
          </Tag>
        );
      },
    },
    {
      title: t('updatedAt'),
      dataIndex: 'updatedAt',
      width: 148,
      render: (value) =>
        value ? (
          <span
            style={{
              fontVariantNumeric: 'tabular-nums',
              color: 'var(--ant-color-text-secondary)',
            }}
          >
            {dayjs(String(value)).format('YYYY-MM-DD HH:mm')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
  ];

  return (
    <Modal
      title={
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0, paddingRight: 24 }}>
          <LinkOutlined style={{ color: 'var(--ant-color-primary)' }} />
          <span>{t('references.title')}</span>
          {mediaAssetName && (
            <Text
              type="secondary"
              ellipsis
              style={{
                fontWeight: 400,
                fontSize: 13,
                maxWidth: 320,
              }}
            >
              {mediaAssetName}
            </Text>
          )}
          {!isLoading && items.length > 0 && (
            <Tag style={{ marginInlineEnd: 0, fontVariantNumeric: 'tabular-nums' }}>
              {items.length}
            </Tag>
          )}
        </div>
      }
      open={open}
      onCancel={onClose}
      footer={null}
      width={720}
      destroyOnHidden
    >
      {isLoading ? (
        <div style={{ textAlign: 'center', padding: '48px 0' }}>
          <Spin />
        </div>
      ) : items.length === 0 ? (
        <div style={{ padding: '40px 0' }}>
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description={
              <span style={{ color: 'var(--ant-color-text-secondary)' }}>
                {t('references.empty')}
              </span>
            }
          />
        </div>
      ) : (
        <Table<mediaservicev1_MediaAssetReference>
          rowKey={(r) => `${r.sourceType}-${r.sourceId}-${r.field}`}
          size="small"
          pagination={false}
          columns={columns}
          dataSource={items}
        />
      )}
    </Modal>
  );
};

export default MediaAssetReferencesModal;
