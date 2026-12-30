import type { CSSProperties } from 'react';
import {
  FileExcelOutlined,
  FileImageOutlined,
  FileOutlined,
  FilePdfOutlined,
  FileTextOutlined,
  FileZipOutlined,
  PlaySquareOutlined,
  SoundOutlined,
} from '@ant-design/icons';
import type { mediaservicev1_MediaAsset } from '@/api/generated/admin/service/v1';

interface MediaAssetIconProps {
  record: Pick<mediaservicev1_MediaAsset, 'filename' | 'type'>;
  size?: number;
}

/**
 * 媒体类型 → 柔和底色图标（非图片或无缩略图时占位）
 */
export function MediaAssetIcon({ record, size = 36 }: MediaAssetIconProps) {
  const filename = (record.filename || '').toLowerCase();
  const type = record.type || '';
  const iconSize = Math.round(size * 0.48);
  const iconStyle: CSSProperties = { fontSize: iconSize };

  let icon = <FileOutlined style={{ ...iconStyle, color: '#a1a1aa' }} />;
  let bg = 'rgba(161, 161, 170, 0.12)';

  if (type === 'ASSET_TYPE_IMAGE') {
    icon = <FileImageOutlined style={{ ...iconStyle, color: '#a855f7' }} />;
    bg = 'rgba(168, 85, 247, 0.14)';
  } else if (type === 'ASSET_TYPE_VIDEO') {
    icon = <PlaySquareOutlined style={{ ...iconStyle, color: '#3b82f6' }} />;
    bg = 'rgba(59, 130, 246, 0.14)';
  } else if (type === 'ASSET_TYPE_AUDIO') {
    icon = <SoundOutlined style={{ ...iconStyle, color: '#06b6d4' }} />;
    bg = 'rgba(6, 182, 212, 0.14)';
  } else if (type === 'ASSET_TYPE_ARCHIVE') {
    icon = <FileZipOutlined style={{ ...iconStyle, color: '#f59e0b' }} />;
    bg = 'rgba(245, 158, 11, 0.14)';
  } else if (type === 'ASSET_TYPE_DOCUMENT') {
    if (filename.endsWith('.pdf')) {
      icon = <FilePdfOutlined style={{ ...iconStyle, color: '#ef4444' }} />;
      bg = 'rgba(239, 68, 68, 0.14)';
    } else {
      icon = <FileTextOutlined style={{ ...iconStyle, color: '#60a5fa' }} />;
      bg = 'rgba(96, 165, 250, 0.14)';
    }
  } else if (
    filename.endsWith('.xlsx') ||
    filename.endsWith('.xls') ||
    filename.endsWith('.csv')
  ) {
    icon = <FileExcelOutlined style={{ ...iconStyle, color: '#22c55e' }} />;
    bg = 'rgba(34, 197, 94, 0.14)';
  }

  return (
    <div
      style={{
        width: size,
        height: size,
        borderRadius: 8,
        background: bg,
        border: '1px solid var(--ant-color-border-secondary)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        flexShrink: 0,
      }}
    >
      {icon}
    </div>
  );
}
