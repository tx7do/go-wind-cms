import { useState } from 'react';
import { App, Button, Input, Popover, Tag } from 'antd';
import { ThunderboltOutlined } from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useGenerateContent } from '@/api/hooks/ai-content';
import { usePreferencesStore } from '@/core/preferences/store';

interface AiGenerateButtonProps {
  /** 场景：DESCRIPTION / ANNOUNCEMENT / REPLY / GENERAL / POST_TITLE / POST_SUMMARY / POST_BODY */
  scene: string;
  /** 生成结果回调（前端将文本填入目标字段） */
  onGenerate: (content: string) => void;
  /** 补充上下文（可选） */
  context?: string;
  /** 主题预填值（如用文章标题当摘要生成的主题；用户仍可改） */
  defaultTopic?: string;
  /** 按钮文字，默认"AI 生成" */
  label?: string;
  /** 按钮大小 */
  size?: 'small' | 'middle' | 'large';
  /** 是否禁用 */
  disabled?: boolean;
}

const SCENE_TAG_MAP: Record<string, { zh: string; en: string }> = {
  POST_TITLE: { zh: '标题', en: 'Title' },
  POST_SUMMARY: { zh: '摘要', en: 'Summary' },
  POST_BODY: { zh: '正文', en: 'Content' },
  DESCRIPTION: { zh: '描述', en: 'Description' },
  ANNOUNCEMENT: { zh: '公告', en: 'Announcement' },
  REPLY: { zh: '回复', en: 'Reply' },
};

/**
 * AI 内容生成按钮：点击弹出简洁的主题输入浮层，按场景生成文本后通过 onGenerate 回调。
 */
export default function AiGenerateButton({
  scene,
  onGenerate,
  context,
  defaultTopic,
  label,
  size = 'small',
  disabled = false,
}: AiGenerateButtonProps) {
  const { t, i18n } = useTranslation('aiGenerate');
  const { message } = App.useApp();
  const themeMode = usePreferencesStore((s) => s.preferences.theme.mode);
  const isDark =
    themeMode === 'dark' ||
    (themeMode === 'auto' &&
      typeof window !== 'undefined' &&
      window.matchMedia('(prefers-color-scheme: dark)').matches);
  const [topic, setTopic] = useState(defaultTopic ?? '');
  const [open, setOpen] = useState(false);

  const handleOpenChange = (nextOpen: boolean) => {
    setOpen(nextOpen);
    // 打开面板时若用户未输入过，预填最新 defaultTopic
    if (nextOpen && !topic && defaultTopic) {
      setTopic(defaultTopic);
    }
  };

  const generateMutation = useGenerateContent();

  const handleGenerate = async () => {
    const trimmed = topic.trim();
    if (!trimmed) return;
    try {
      const resp = await generateMutation.mutateAsync({
        scene,
        topic: trimmed,
        context,
        lang: i18n.language,
      });
      onGenerate(resp.content ?? '');
      setOpen(false);
      setTopic('');
    } catch (error) {
      console.error('ai content generate failed:', error);
      message.error(error instanceof Error ? error.message : t('failed'));
    }
  };

  const sceneInfo = SCENE_TAG_MAP[scene];
  const isZh = (i18n.language || '').startsWith('zh');
  const sceneLabel = sceneInfo ? (isZh ? sceneInfo.zh : sceneInfo.en) : undefined;

  return (
    <Popover
      open={open}
      onOpenChange={handleOpenChange}
      trigger="click"
      placement="bottomRight"
      styles={{
        container: isDark
          ? {
              background: '#111827',
              border: '1px solid rgba(255, 255, 255, 0.1)',
              boxShadow: '0 12px 32px rgba(0, 0, 0, 0.55)',
              padding: '12px 14px',
            }
          : { padding: '12px 14px' },
      }}
      content={
        <div
          style={{
            display: 'flex',
            flexDirection: 'column',
            gap: 10,
            width: 300,
          }}
        >
          {/* 标题栏：AI 徽标 + 场景标签 */}
          <div
            style={{
              alignItems: 'center',
              display: 'flex',
              justifyContent: 'space-between',
            }}
          >
            <span
              style={{
                alignItems: 'center',
                color: 'var(--ant-color-text)',
                display: 'inline-flex',
                fontSize: 13,
                fontWeight: 600,
                gap: 6,
              }}
            >
              <ThunderboltOutlined style={{ color: '#8b5cf6' }} />
              <span>{t('button')}</span>
            </span>
            {sceneLabel && (
              <Tag
                color="purple"
                style={{
                  borderRadius: 999,
                  fontSize: 11,
                  lineHeight: '16px',
                  marginInlineEnd: 0,
                  paddingInline: 7,
                }}
              >
                {sceneLabel}
              </Tag>
            )}
          </div>

          {/* 主题输入 */}
          <Input
            value={topic}
            onChange={(e) => setTopic(e.target.value)}
            onPressEnter={() => handleGenerate()}
            placeholder={t('topicPlaceholder')}
            allowClear
            autoFocus
            disabled={generateMutation.isPending}
          />

          {/* 底部栏：回车提示 + 紧凑主按钮 */}
          <div
            style={{
              alignItems: 'center',
              display: 'flex',
              justifyContent: 'space-between',
            }}
          >
            <span
              style={{
                color: 'var(--ant-color-text-tertiary)',
                fontSize: 11,
              }}
            >
              {isZh ? '↵ Enter 快速生成' : '↵ Enter to generate'}
            </span>
            <Button
              type="primary"
              size="small"
              icon={<ThunderboltOutlined />}
              loading={generateMutation.isPending}
              disabled={!topic.trim()}
              onClick={() => handleGenerate()}
            >
              {t('generateNow')}
            </Button>
          </div>
        </div>
      }
    >
      <Button
        size={size}
        disabled={disabled}
        icon={<ThunderboltOutlined style={{ color: disabled ? undefined : '#8b5cf6' }} />}
      >
        {label ?? t('button')}
      </Button>
    </Popover>
  );
}
