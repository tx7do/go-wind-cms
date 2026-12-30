import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Alert, App, Button, Divider, Dropdown, Input, Segmented, Select, Space, Tag, Tooltip } from 'antd';
import {
  ArrowLeftOutlined,
  CloseOutlined,
  EyeOutlined,
  FileMarkdownOutlined,
  FileTextOutlined,
  FileWordOutlined,
  HistoryOutlined,
  ImportOutlined,
  SettingOutlined,
  ShareAltOutlined,
  TranslationOutlined,
} from '@ant-design/icons';
import { useNavigate, useParams, useSearchParams, useBlocker } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import dayjs from 'dayjs';
import { marked } from 'marked';

import { apiClient } from '@/api/client';
import { PaginationQuery } from '@/core';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { useEditLock } from '@/api/hooks/edit-lock';
import { useCollaboration } from '@/hooks/useCollaboration';
import { Editor, EditorType } from '@/components/common/Editor';
import { fetchListLanguages } from '@/api/hooks/language';
import { fetchFlattenedCategoryOptions } from '@/api/hooks/category';
import { uploadMediaAsset } from '@/api/hooks/media-asset';
import { useTranslate } from '@/api/hooks/tag';
import { POST_SAVE_MASK_KEYS, useCreatePost, useUpdatePost } from '@/api/hooks/post';
import { compressImageFile } from '@/utils/image';
import { openDraftPreviewWindow } from '@/utils/draft-preview';
import {
  parseWordDocument,
  uploadWordImages,
  WordImportError,
  type WordImportWarning,
} from '@/utils/word-import';
import {
  getPostStatusColor,
  getPostStatusLabel,
} from '../constants';
import AiGenerateButton from '@/components/common/AiGenerateButton';
import VersionHistoryDrawer from '@/components/version/VersionHistoryDrawer';
import { cendBaseUrl, cendLocalePrefix, useCreatePostPreviewToken } from '@/api/hooks/preview';
import SocialDistributionDrawer from '@/pages/app/social/distribution/SocialDistributionDrawer';
import PostSettingsPanel from './PostSettingsPanel';
import type { PostEditProps } from './types';
import type { dictservicev1_Language as Language } from '@/api/generated/admin/service/v1';

// 文章只提供富文本与 Markdown 两种编辑器；代码/JSON/纯文本编辑器不适合文章场景
const POST_EDITOR_TYPE_OPTIONS = [
  { value: EditorType.RICH_TEXT, key: 'EDITOR_TYPE_RICH_TEXT' },
  { value: EditorType.MARKDOWN, key: 'EDITOR_TYPE_MARKDOWN' },
];

const emptyForm = (lang: string): PostEditProps => ({
  title: '',
  content: '',
  lang,
  editorType: EditorType.RICH_TEXT,
  seo: {},
});

function getDraftKey(postId: null | string, lang: string, isCreateMode: boolean) {
  return isCreateMode ? `post-draft-create-${lang}` : `post-draft-edit-${postId}-${lang}`;
}

/** 表单中需要参与未保存检测的字段快照（对齐 vben snapshotPayload） */
function snapshotPayload(f: PostEditProps) {
  return {
    title: f.title,
    content: f.content,
    editorType: f.editorType,
    code: f.code ?? '',
    categoryIds: [...(f.categoryIds ?? [])].sort(),
    customFields: f.customFields ?? {},
    isFeatured: f.isFeatured ?? false,
    sortOrder: f.sortOrder ?? 0,
    disallowComment: f.disallowComment ?? false,
    publishTime: f.publishTime,
    summary: f.summary ?? '',
    slug: f.slug ?? '',
    thumbnail: f.thumbnail ?? '',
    seo: f.seo ?? {},
  };
}

/**
 * 文章编辑页（独立编辑页范式）：
 * 多语言翻译、本地草稿（自动暂存 + 恢复/丢弃询问 + 本地预览）、右栏设置、定时发布、未保存拦截
 */
const PostEditPage = () => {
  const { t, i18n } = useTranslation('post');
  const navigate = useNavigate();
  const { id } = useParams();
  const [searchParams, setSearchParams] = useSearchParams();
  const { message, notification, modal } = App.useApp();

  const initLang = searchParams.get('lang') || 'zh-CN';
  const isCreateMode = !id;
  // 路由参数本就是字符串，uint64 id 直接透传
  const postId = isCreateMode ? null : id;
  // 编辑锁（协同 v1）：他人持锁时展示提示横幅
  const editLock = useEditLock('post', postId);
  // 实时协同（仅富文本；房间按语言隔离，创建模式无 id 不启用）

  const [lang, setLang] = useState(initLang);
  const collaboration = useCollaboration('post', postId, lang);
  const [collaborators, setCollaborators] = useState<{ name: string; color: string }[]>([]);
  const [formData, setFormData] = useState<PostEditProps>(() => emptyForm(initLang));
  const [status, setStatus] = useState<string | undefined>(undefined);
  const [languageOptions, setLanguageOptions] = useState<
    { label: string; value: string; hasTranslation?: boolean }[]
  >([]);
  const [saving, setSaving] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(true);
  const [socialDistOpen, setSocialDistOpen] = useState(false);
  const [versionsOpen, setVersionsOpen] = useState(false);
  const createPreviewToken = useCreatePostPreviewToken();
  const [categoryOptions, setCategoryOptions] = useState<{ label: string; value: string }[]>([]);
  const [categoryOptionsLoading, setCategoryOptionsLoading] = useState(false);

  const translateMutation = useTranslate();
  const createMutation = useCreatePost();
  const updateMutation = useUpdatePost();

  // 未保存检测基线；变更后防抖自动暂存本地草稿
  const savedSnapshotRef = useRef('');
  const draftSaveTimerRef = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const draftPromptShownRef = useRef(false);
  /** 最新表单引用：防抖定时器触发时以此复检，避免闭包里的旧值绕过校验 */
  const formDataRef = useRef(formData);
  useEffect(() => {
    formDataRef.current = formData;
  }, [formData]);
  /** 发布成功后的返回跳过拦截 */
  const leavingBySaveRef = useRef(false);
  /** 新建保存成功后拿到的新文章 id（state 异步，路由切换需同步值） */
  const createdIdRef = useRef<string | null>(null);

  const goBack = useCallback(() => navigate('/content/posts'), [navigate]);

  const patch = useCallback((p: Partial<PostEditProps>) => {
    setFormData((prev) => ({ ...prev, ...p }));
  }, []);

  const hasUnsavedChanges = useCallback(
    (f: PostEditProps) =>
      !!savedSnapshotRef.current &&
      JSON.stringify(snapshotPayload(f)) !== savedSnapshotRef.current,
    [],
  );

  /** 本地草稿：表单内容 + 暂存时间（旧格式草稿无 _savedAt，缺省不显示时间） */
  const readDraft = useCallback(
    (currentLang: string): { form: PostEditProps; savedAt?: number } | null => {
      const raw = localStorage.getItem(getDraftKey(postId, currentLang, isCreateMode));
      if (!raw) return null;
      try {
        const parsed = JSON.parse(raw) as PostEditProps & { _savedAt?: number };
        const { _savedAt, ...draft } = parsed;
        // 早期草稿可能没有 seo 字段，补齐为对象避免绑定空引用
        if (!draft.seo) draft.seo = {};
        return { form: draft as PostEditProps, savedAt: _savedAt };
      } catch {
        return null;
      }
    },
    [postId, isCreateMode],
  );

  const saveDraft = useCallback(
    (f: PostEditProps) => {
      localStorage.setItem(
        getDraftKey(postId, f.lang, isCreateMode),
        JSON.stringify({ ...f, _savedAt: Date.now() }),
      );
    },
    [postId, isCreateMode],
  );

  const clearDraft = useCallback(
    (currentLang: string) => {
      localStorage.removeItem(getDraftKey(postId, currentLang, isCreateMode));
    },
    [postId, isCreateMode],
  );

  const refreshSavedSnapshot = useCallback((f: PostEditProps) => {
    savedSnapshotRef.current = JSON.stringify(snapshotPayload(f));
  }, []);

  // 表单变化：有未保存修改时防抖自动暂存到本地草稿
  useEffect(() => {
    if (!hasUnsavedChanges(formData)) return;
    if (draftSaveTimerRef.current) {
      clearTimeout(draftSaveTimerRef.current);
    }
    draftSaveTimerRef.current = setTimeout(() => {
      // 定时器触发时按最新表单与快照复检：保存成功只刷新快照、不重跑本 effect，
      // 不拦截会把已入库的内容写回草稿，下次进页误弹「本地草稿恢复」
      if (!hasUnsavedChanges(formDataRef.current)) return;
      saveDraft(formDataRef.current);
    }, 1500);
    return () => {
      if (draftSaveTimerRef.current) clearTimeout(draftSaveTimerRef.current);
    };
  }, [formData, hasUnsavedChanges, saveDraft]);

  // 关闭/刷新浏览器标签前拦截未保存修改
  useEffect(() => {
    const handler = (event: BeforeUnloadEvent) => {
      if (hasUnsavedChanges(formData)) {
        event.preventDefault();
        event.returnValue = '';
      }
    };
    window.addEventListener('beforeunload', handler);
    return () => window.removeEventListener('beforeunload', handler);
  }, [formData, hasUnsavedChanges]);

  // 站内路由离开拦截（发布成功后的返回跳过）
  const blocker = useBlocker(({ currentLocation, nextLocation }: { currentLocation: { pathname: string }; nextLocation: { pathname: string } }) => {
    if (leavingBySaveRef.current) return false;
    if (currentLocation.pathname === nextLocation.pathname) return false;
    return hasUnsavedChangesRef.current;
  });
  const hasUnsavedChangesRef = useRef(false);
  useEffect(() => {
    // ref 而非闭包：router 持有的是旧注册的 blocker 函数时闭包会读到过期脏标记
    // eslint-disable-next-line react-hooks/immutability
    hasUnsavedChangesRef.current = hasUnsavedChanges(formData);
  }, [formData, hasUnsavedChanges]);

  useEffect(() => {
    if (blocker.state === 'blocked') {
      const modalRef = modal.confirm({
        title: t('unsavedTitle'),
        content: t('unsavedMessage'),
        okText: t('common:button.ok'),
        cancelText: t('common:button.cancel'),
        onOk: () => {
          blocker.proceed?.();
        },
        onCancel: () => {
          blocker.reset?.();
        },
      });
      return () => modalRef.destroy();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [blocker.state]);

  /** 加载文章（编辑模式）：翻译缺失时回退首条并提示需要翻译 */
  const fetchPost = useCallback(
    async (currentLang: string) => {
      if (isCreateMode || !postId) return;
      try {
        const item = await apiClient.postService.Get({ id: postId });
        if (!item.translations || item.translations.length === 0) {
          throw new Error('No translations found for post');
        }

        let langItem = item.translations.find((tr) => tr.languageCode === currentLang);
        let missing = false;
        if (!langItem) {
          langItem = item.translations[0];
          missing = true;
        }
        if (!langItem) {
          throw new Error('No translations found for post');
        }

        const availableLanguages = item.availableLanguages || [];
        setLanguageOptions((prev) =>
          prev.map((option) => ({
            ...option,
            hasTranslation: availableLanguages.includes(option.value),
          })),
        );

        const base: PostEditProps = {
          id: item.id,
          title: langItem.title || '',
          content: langItem.content || '',
          lang: currentLang,
          editorType: item.editorType || EditorType.RICH_TEXT,
          status: item.status ?? undefined,
          code: item.code || '',
          categoryIds: item.categoryIds ? [...item.categoryIds] : [],
          customFields: (item.customFields as Record<string, string>) ?? {},
          isFeatured: item.isFeatured ?? false,
          sortOrder: item.sortOrder ?? 0,
          disallowComment: item.disallowComment ?? false,
          publishTime: item.publishTime ?? undefined,
          // 缩略图帖子级，全语言共用
          thumbnail: item.thumbnail || '',
          summary: langItem.summary || '',
          slug: langItem.slug || '',
          seo: { ...(langItem.seo ?? {}) },
        };

        setFormData(base);
        setStatus(item.status ?? undefined);
        refreshSavedSnapshot(base);

        if (missing) {
          notification.info({ message: t('translationNotExists'), placement: 'topRight' });
        }
      } catch (error) {
        console.error('Failed to load post:', error);
        notification.error({ message: t('loadFailed'), placement: 'topRight' });
        throw error;
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [isCreateMode, postId],
  );

  /** 存在未发布的本地草稿时询问用户恢复/丢弃/稍后处理（不再静默覆盖服务端数据） */
  const maybePromptPendingDraft = useCallback(() => {
    if (draftPromptShownRef.current) return;
    const pending = readDraft(initLang);
    if (!pending) return;
    draftPromptShownRef.current = true;
    const dialog = modal.confirm({
      title: t('draftFound'),
      content: (
        <>
          <p style={{ marginBottom: pending.savedAt ? 4 : 0 }}>{t('draftFoundMessage')}</p>
          {pending.savedAt && (
            <p style={{ color: 'var(--ant-color-text-tertiary)', marginBottom: 0 }}>
              {t('draftSavedAt', { time: dayjs(pending.savedAt).format('YYYY-MM-DD HH:mm') })}
            </p>
          )}
        </>
      ),
      footer: (
        <Space style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <Button onClick={() => dialog.destroy()}>{t('common:button.cancel')}</Button>
          <Button
            danger
            onClick={() => {
              clearDraft(initLang);
              dialog.destroy();
            }}
          >
            {t('draftDiscard')}
          </Button>
          <Button
            type="primary"
            onClick={() => {
              const draft = readDraft(initLang);
              if (draft) {
                setFormData(draft.form);
              }
              dialog.destroy();
            }}
          >
            {t('draftRestore')}
          </Button>
        </Space>
      ),
    });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initLang, readDraft, clearDraft]);

  useEffect(() => {
    (async () => {
      setCategoryOptionsLoading(true);
      try {
        const options = await fetchFlattenedCategoryOptions(initLang);
        setCategoryOptions(options);
      } catch {
        setCategoryOptions([]);
      } finally {
        setCategoryOptionsLoading(false);
      }
      try {
        const resp = await fetchListLanguages(
          new PaginationQuery({ orderBy: ['sortOrder'] }),
        );
        setLanguageOptions(
          resp.items
            ?.filter((l: Language) => l.isEnabled !== false)
            .map((l: Language) => ({
              label: l.nativeName || '',
              value: l.languageCode || '',
            })) || [],
        );
      } catch (error) {
        console.error('Failed to load language list:', error);
        notification.error({ message: t('loadLanguageFailed'), placement: 'topRight' });
      }

      if (isCreateMode) {
        const fresh = emptyForm(initLang);
        setFormData(fresh);
        refreshSavedSnapshot(fresh);
      } else {
        await fetchPost(initLang);
      }
      maybePromptPendingDraft();
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [initLang, isCreateMode, postId]);

  const handleLanguageChange = async (newLang: string) => {
    setLang(newLang);
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev);
      next.set('lang', newLang);
      return next;
    });
    // 分类名称依赖当前语言，按新语言重建选项
    setCategoryOptionsLoading(true);
    fetchFlattenedCategoryOptions(newLang)
      .then(setCategoryOptions)
      .catch(() => setCategoryOptions([]))
      .finally(() => setCategoryOptionsLoading(false));
    // 切语言前先把旧语言的未保存修改暂存本地草稿，避免被服务端数据覆盖丢失
    if (hasUnsavedChanges(formData)) {
      saveDraft(formData);
    }
    if (!isCreateMode) {
      await fetchPost(newLang);
    } else {
      patch({ lang: newLang });
    }
  };

  /** 一键翻译（当前已有内容时先确认覆盖） */
  const handleTranslate = async () => {
    if (formData.title || formData.content) {
      const confirmed = await new Promise<boolean>((resolve) => {
        modal.confirm({
          title: t('translationExists'),
          okText: t('common:button.ok'),
          cancelText: t('common:button.cancel'),
          onOk: () => resolve(true),
          onCancel: () => resolve(false),
        });
      });
      if (!confirmed) return;
    }

    try {
      const title = await translateMutation.mutateAsync({
        sourceLanguage: 'auto',
        targetLanguage: lang,
        content: formData.title,
      });
      patch({ title });
    } catch {
      message.error(t('translateTitleFailed'));
      return;
    }

    try {
      const content = await translateMutation.mutateAsync({
        sourceLanguage: 'auto',
        targetLanguage: lang,
        content: formData.content,
      });
      patch({ content });
    } catch {
      message.error(t('translateContentFailed'));
    }

    // 摘要非空时一并翻译（失败不影响整体流程）
    if (formData.summary) {
      try {
        const summary = await translateMutation.mutateAsync({
          sourceLanguage: 'auto',
          targetLanguage: lang,
          content: formData.summary,
        });
        patch({ summary });
      } catch {
        console.error('Summary translation failed');
      }
    }
  };

  /** 编辑器正文插图：先压缩再上传（onProgress 上报全局进度 toast） */
  const handleUploadImage = async (
    file: File,
    onProgress?: (percent: number) => void,
  ): Promise<string> => {
    try {
      const compressed = await compressImageFile(file);
      const resp = await uploadMediaAsset(
        {},
        compressed,
        (progressEvent: { loaded?: number; total?: number }) => {
          if (!onProgress) return;
          const total = progressEvent?.total ?? 0;
          onProgress(total > 0 ? Math.floor(((progressEvent.loaded ?? 0) / total) * 100) : -1);
        },
      );
      return (resp as { objectName?: string })?.objectName || '';
    } catch (error) {
      console.error('Image upload failed:', error);
      message.error((error as Error)?.message || t('publishFailed'));
      return '';
    }
  };

  /** Word 导入警告 → 展示文案（i18n 留在 UI 层，解析模块只出 code + 上下文） */
  const wordImportWarningText = useCallback(
    (warning: WordImportWarning) => {
      const text = t(`import.warning.${warning.code}`);
      return warning.context ? `${text} (${warning.context})` : text;
    },
    [t],
  );

  const wordInputRef = useRef<HTMLInputElement>(null);
  const mdInputRef = useRef<HTMLInputElement>(null);
  const [importing, setImporting] = useState(false);

  /**
   * 导入 Word 文档：解析（mammoth → 清洗 → 抽取标题/摘要/图片占位）→
   * 确认弹窗展示解析结果 → 逐张上传图片替换占位 → 预填表单（强制富文本编辑器）。
   */
  const handleWordImportFile = async (file: File) => {
    setImporting(true);
    try {
      const result = await parseWordDocument(file);
      const confirmed = await new Promise<boolean>((resolve) => {
        modal.confirm({
          title: t('import.confirmTitle'),
          width: 520,
          content: (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
              <p style={{ margin: 0 }}>{`${t('import.parsedTitle')}: ${result.title || t('import.noTitle')}`}</p>
              {result.summary && (
                <p style={{ margin: 0 }}>
                  {`${t('import.parsedSummary')}: ${result.summary.slice(0, 80)}${result.summary.length > 80 ? '…' : ''}`}
                </p>
              )}
              <p style={{ margin: 0 }}>{`${t('import.parsedImages')}: ${result.images.length}`}</p>
              {result.warnings.length > 0 && (
                <ul style={{ color: 'var(--ant-color-warning)', margin: '4px 0 0', paddingLeft: 18 }}>
                  {result.warnings.map((w, i) => (
                    <li key={i}>{wordImportWarningText(w)}</li>
                  ))}
                </ul>
              )}
              <p style={{ color: 'var(--ant-color-text-tertiary)', margin: '8px 0 0' }}>
                {t('import.confirmDesc')}
              </p>
              {formData.editorType !== EditorType.RICH_TEXT && (
                <p style={{ color: 'var(--ant-color-warning)', margin: 0 }}>
                  {t('import.editorSwitchNote')}
                </p>
              )}
            </div>
          ),
          okText: t('common:button.ok'),
          cancelText: t('common:button.cancel'),
          onOk: () => resolve(true),
          onCancel: () => resolve(false),
        });
      });
      if (!confirmed) return;

      // 逐张上传图片：antd message 按 key 复用同一实例滚动进度
      const progressKey = 'word-import-progress';
      const totalImages = result.images.length;
      const { contentHtml, thumbnail } = await uploadWordImages(
        result,
        handleUploadImage,
        (done, total) => {
          message.loading({
            key: progressKey,
            content: t('import.uploadingImages', { done, total: total || totalImages }),
            duration: 0,
          });
        },
      );
      message.destroy(progressKey);

      patch({
        content: contentHtml,
        title: result.title || formData.title,
        summary: result.summary || formData.summary,
        // 缩略图为帖子级字段：仅在当前为空时用文档首图补位，不覆盖已设置的图
        thumbnail: formData.thumbnail ? formData.thumbnail : thumbnail,
        editorType: EditorType.RICH_TEXT,
      });
      message.success(t('import.applied'));
    } catch (error) {
      if (error instanceof WordImportError) {
        message.error(
          error.code === 'doc-format' ? t('import.docFormatError') : t('import.parseFailed'),
        );
      } else {
        console.error('Word import failed:', error);
        message.error(t('import.parseFailed'));
      }
    } finally {
      setImporting(false);
    }
  };

  /** 导入 Markdown 文档：MD 编辑器直填原文；富文本编辑器经 marked 转 HTML。 */
  const handleMarkdownImportFile = async (file: File) => {
    setImporting(true);
    try {
      const text = await file.text();
      if (!text.trim()) {
        message.warning(t('import.emptyFile'));
        return;
      }
      const apply = () => {
        const isMarkdown = formData.editorType === EditorType.MARKDOWN;
        patch({
          content: isMarkdown ? text : (marked.parse(text, { async: false }) as string),
          // 标题为空时取首个一级标题补位
          title: formData.title || (/^#\s+(.+)$/m.exec(text)?.[1]?.trim() ?? ''),
        });
        message.success(t('import.applied'));
      };
      // 已有内容先确认覆盖
      if (formData.content?.trim()) {
        const confirmed = await new Promise<boolean>((resolve) => {
          modal.confirm({
            title: t('import.mdConfirmTitle'),
            content: t('import.mdConfirmDesc'),
            okText: t('common:button.ok'),
            cancelText: t('common:button.cancel'),
            onOk: () => resolve(true),
            onCancel: () => resolve(false),
          });
        });
        if (!confirmed) return;
      }
      apply();
    } catch (error) {
      console.error('Markdown import failed:', error);
      message.error(t('import.parseFailed'));
    } finally {
      setImporting(false);
    }
  };

  /**
   * 保存文章（status 决定保存为草稿还是发布）。
   * 新建模式下保存成功后会自动切换为编辑模式（后续保存走 Update）。
   * 返回空字符串表示成功，否则返回错误提示文案。
   */
  const savePost = async (nextStatus: string): Promise<string> => {
    if (!formData.title) return t('requiredTitle');
    if (!formData.content) return t('requiredContent');
    if (!formData.categoryIds || formData.categoryIds.length === 0) {
      return t('requiredCategory');
    }

    const wasCreateMode = isCreateMode;
    // 全部为空的 seo 不提交，避免用空对象覆盖服务端已有值
    const seo = formData.seo ?? {};
    const hasSeo = Object.values(seo).some(
      (v) => typeof v === 'string' && v.length > 0,
    );
    const data: Record<string, unknown> = {
      editorType: formData.editorType,
      status: nextStatus,
      code: formData.code || '',
      isFeatured: formData.isFeatured ?? false,
      sortOrder: formData.sortOrder ?? 0,
      disallowComment: formData.disallowComment ?? false,
      categoryIds: formData.categoryIds ?? [],
      // 缩略图为帖子级字段，全语言共用一张
      thumbnail: formData.thumbnail || '',
      // 自定义字段为帖子级：组件值为 JSON 字符串（后端按模型校验）
      customFields:
        formData.customFields && Object.keys(formData.customFields).length > 0
          ? formData.customFields
          : undefined,
      translations: [
        {
          title: formData.title,
          content: formData.content,
          languageCode: lang,
          summary: formData.summary || '',
          slug: formData.slug || '',
          seo: hasSeo ? seo : undefined,
        },
      ],
    };
    // 始终携带 publishTime 进掩码：未设置时提交 null，由后端置空该列（支持清空）
    (data as { publishTime?: string | null }).publishTime =
      formData.publishTime ?? null;

    try {
      if (wasCreateMode) {
        // useCreatePost 接收裸 values，内部再包 { data }
        const created = await createMutation.mutateAsync(data);
        // 先按创建模式的 key 清理本地草稿，再切换为编辑模式
        clearDraft(lang);
        if (created?.id) {
          createdIdRef.current = created.id;
          setFormData((prev) => ({ ...prev, id: created.id }));
        }
      } else {
        await updateMutation.mutateAsync({
          id: formData.id || '0',
          data,
          maskKeys: POST_SAVE_MASK_KEYS,
        });
        clearDraft(lang);
      }

      setStatus(nextStatus);
      refreshSavedSnapshot({ ...formData, status: nextStatus });
      // 保存成功后丢弃挂起的本地暂存定时器，防止其晚于 clearDraft 触发、把已入库内容写回草稿
      if (draftSaveTimerRef.current) {
        clearTimeout(draftSaveTimerRef.current);
        draftSaveTimerRef.current = undefined;
      }
      return '';
    } catch (error) {
      console.error('Failed to save post:', error);
      return wasCreateMode ? t('publishFailed') : t('saveDraftFailed');
    }
  };

  /** 保存为服务端草稿 */
  const handleSaveDraft = async () => {
    setSaving(true);
    try {
      const resp = await savePost('POST_STATUS_DRAFT');
      if (resp) {
        message.error(resp);
        return;
      }
      message.success(t('saveDraftSuccess'));

      // 新建模式下保存草稿后已生成文章，切换到编辑路由，后续保存走更新
      if (isCreateMode && createdIdRef.current) {
        leavingBySaveRef.current = true;
        await navigate(
          {
            pathname: `/content/posts/edit/${createdIdRef.current}`,
            search: searchParams.toString(),
          },
          { replace: true },
        );
        leavingBySaveRef.current = false;
      }
    } finally {
      setSaving(false);
    }
  };

  /**
   * 发布文章。设置了未来发布时间的未发布文章会转为定时发布（SCHEDULED），
   * 到达时间后由后端调度器自动置为已发布。
   */
  const handlePublish = async () => {
    setSaving(true);
    try {
      const publishTime = formData.publishTime;
      let target = 'POST_STATUS_PUBLISHED';
      if (publishTime) {
        const ts = new Date(publishTime).getTime();
        const isFuture = !Number.isNaN(ts) && ts > Date.now() + 60_000;
        const isScheduled = status === 'POST_STATUS_SCHEDULED';
        const isPublished = status === 'POST_STATUS_PUBLISHED';
        if (isFuture && !isScheduled && !isPublished) {
          target = 'POST_STATUS_SCHEDULED';
        }
      }

      const resp = await savePost(target);
      if (resp) {
        message.error(resp);
        return;
      }

      message.success(
        target === 'POST_STATUS_SCHEDULED' ? t('scheduleSuccess') : t('publishSuccess'),
      );
      leavingBySaveRef.current = true;
      goBack();
    } finally {
      setSaving(false);
    }
  };

  const editorTypeOptions = useMemo(
    () =>
      POST_EDITOR_TYPE_OPTIONS.map((o) => ({
        value: o.value,
        label: t(`editorTypeMap.${o.key}`),
      })),
    [t],
  );

  return (
    <ContentContainer heightMode="fixed" padding="0" bottomMargin={0}>
      <div style={{ height: '100%', display: 'flex', flexDirection: 'column', overflow: 'hidden' }}>
        {editLock.heldByName && (
          <Alert
            type="warning"
            showIcon
            style={{ margin: '8px 16px 0' }}
            message={t('editLockHeld', { name: editLock.heldByName, since: editLock.heldSince ?? '' })}
          />
        )}
        {/* 头部：单行沉浸式编辑顶栏（返回 + 标题 + 状态 | 语言 + 翻译 + 编辑器切换 + 设置开关） */}
        <div
          style={{
            alignItems: 'center',
            background: 'var(--ant-color-bg-container)',
            borderBottom: '1px solid var(--ant-color-split)',
            display: 'flex',
            flexShrink: 0,
            gap: 10,
            padding: '10px 16px',
            position: 'relative',
            zIndex: 2,
          }}
        >
          <Button
            type="text"
            icon={<ArrowLeftOutlined />}
            onClick={goBack}
            style={{ flexShrink: 0 }}
          />
          <Divider type="vertical" style={{ margin: 0, height: 18, flexShrink: 0 }} />
          <Input
            placeholder={t('titlePlaceholder')}
            variant="borderless"
            style={{
              flex: 1,
              fontSize: 16,
              fontWeight: 600,
              minWidth: 160,
              paddingInline: 6,
            }}
            value={formData.title}
            onChange={(e) => patch({ title: e.target.value })}
          />
          <div style={{ alignItems: 'center', display: 'flex', flexShrink: 0, gap: 8 }}>
            <AiGenerateButton
              scene="POST_TITLE"
              onGenerate={(content) => patch({ title: content })}
            />
            {!isCreateMode && status && (
              <Tag color={getPostStatusColor(status)} style={{ marginInlineEnd: 0 }}>
                {getPostStatusLabel(t, status)}
              </Tag>
            )}
            <Divider type="vertical" style={{ margin: 0, height: 18 }} />
            <Select
              value={lang}
              size="small"
              style={{ width: 128 }}
              onChange={handleLanguageChange}
              options={languageOptions.map((option) => ({
                label: (
                  <span style={{ alignItems: 'center', display: 'inline-flex', gap: 6 }}>
                    <span
                      title={option.hasTranslation ? t('hasTranslation') : t('noTranslation')}
                      style={{
                        background: option.hasTranslation
                          ? 'var(--ant-color-success)'
                          : 'var(--ant-color-warning)',
                        borderRadius: '50%',
                        display: 'inline-block',
                        flexShrink: 0,
                        height: 6,
                        width: 6,
                      }}
                    />
                    <span>{option.label}</span>
                  </span>
                ),
                value: option.value,
              }))}
            />
            <Tooltip title={t('oneClickTranslate')}>
              <Button
                size="small"
                icon={<TranslationOutlined />}
                loading={translateMutation.isPending}
                onClick={handleTranslate}
              />
            </Tooltip>
            {/* 导入：Word(.docx) 走完整解析管线（图片上传/标题摘要抽取），Markdown 直读 */}
            <Dropdown
              disabled={importing}
              menu={{
                items: [
                  { key: 'word', icon: <FileWordOutlined />, label: t('import.word') },
                  { key: 'markdown', icon: <FileMarkdownOutlined />, label: t('import.markdown') },
                ],
                onClick: ({ key }) => {
                  if (key === 'word') wordInputRef.current?.click();
                  if (key === 'markdown') mdInputRef.current?.click();
                },
              }}
            >
              <Button
                size="small"
                icon={<ImportOutlined />}
                loading={importing}
                title={t('import.menu')}
              />
            </Dropdown>
            <Segmented
              size="small"
              value={formData.editorType}
              onChange={(v) => patch({ editorType: String(v) })}
              options={editorTypeOptions}
            />
            {collaborators.length > 0 && (
              <Tooltip title={collaborators.map((u) => u.name).join('、')}>
                <Space size={0}>
                  {collaborators.map((u) => (
                    <span
                      key={u.name}
                      title={u.name}
                      style={{
                        width: 24,
                        height: 24,
                        borderRadius: '50%',
                        background: u.color,
                        color: '#fff',
                        fontSize: 12,
                        display: 'inline-flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        border: '2px solid var(--ant-color-bg-container)',
                        marginLeft: -6,
                      }}
                    >
                      {u.name.slice(0, 1)}
                    </span>
                  ))}
                </Space>
              </Tooltip>
            )}
            <Tooltip title={t('settings')}>
              <Button
                size="small"
                type={settingsOpen ? 'primary' : 'default'}
                ghost={settingsOpen}
                icon={<SettingOutlined />}
                onClick={() => setSettingsOpen((v) => !v)}
              />
            </Tooltip>
          </div>
        </div>

        {/* 主体：左侧编辑器 + 右侧内嵌设置栏（移除多余的竖向文字轨） */}
        <div style={{ flex: 1, minHeight: 0, display: 'flex', overflow: 'hidden' }}>
          <div style={{ flex: 1, minWidth: 0, minHeight: 0, display: 'flex', flexDirection: 'column' }}>
            {/* 富文本：AI 生成收进工具栏右侧；Markdown 无工具栏槽，保留紧凑状态条 */}
            {formData.editorType !== EditorType.RICH_TEXT && (
              <div
                style={{
                  alignItems: 'center',
                  background: 'var(--ant-color-bg-container)',
                  display: 'flex',
                  justifyContent: 'space-between',
                  padding: '4px 12px',
                }}
              >
                <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
                  Markdown
                </span>
                <AiGenerateButton
                  scene="POST_BODY"
                  context={formData.title ? t('aiContextTitle', { title: formData.title }) : undefined}
                  onGenerate={(content) => {
                    const base = formData.content?.trim();
                    patch({ content: base ? `${base}\n\n${content}` : content });
                  }}
                />
              </div>
            )}
            <div style={{ flex: 1, minHeight: 0 }}>
              <Editor
                height="100%"
                value={formData.content}
                editorType={formData.editorType}
                placeholder={t('contentPlaceholder')}
                uploadImage={handleUploadImage}
                collaboration={collaboration}
                onCollaboratorsChange={setCollaborators}
                toolbarExtra={
                  <AiGenerateButton
                    scene="POST_BODY"
                    context={formData.title ? t('aiContextTitle', { title: formData.title }) : undefined}
                    onGenerate={(content) => {
                      const base = formData.content?.trim();
                      patch({ content: base ? `${base}\n\n${content}` : content });
                    }}
                  />
                }
                onChange={(v) => patch({ content: v })}
              />
            </div>
          </div>

          {/* 右侧：可收起内嵌设置栏 */}
          <aside
            style={{
              height: '100%',
              flexShrink: 0,
              overflow: 'hidden',
              transition: 'width 0.25s ease',
              width: settingsOpen ? 320 : 0,
              background: 'var(--ant-color-bg-container)',
              borderLeft: settingsOpen ? '1px solid var(--ant-color-split)' : 'none',
            }}
          >
            <div style={{ height: '100%', width: 320, display: 'flex', flexDirection: 'column' }}>
              <div
                style={{
                  flexShrink: 0,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  borderBottom: '1px solid var(--ant-color-split)',
                  padding: '10px 16px',
                }}
              >
                <span style={{ fontSize: 13, fontWeight: 600 }}>{t('settings')}</span>
                <Button
                  size="small"
                  type="text"
                  icon={<CloseOutlined style={{ fontSize: 12 }} />}
                  onClick={() => setSettingsOpen(false)}
                />
              </div>
              <div style={{ minHeight: 0, flex: 1, overflowY: 'auto', padding: '12px 16px' }}>
                <PostSettingsPanel
                  formData={formData}
                  patch={patch}
                  categoryOptions={categoryOptions}
                  categoryOptionsLoading={categoryOptionsLoading}
                />
              </div>
            </div>
          </aside>
        </div>

        {/* 底部操作栏：左辅助查看/分发，右核心保存/发布 */}
        <div
          style={{
            alignItems: 'center',
            background: 'var(--ant-color-bg-container)',
            borderTop: '1px solid var(--ant-color-split)',
            display: 'flex',
            flexShrink: 0,
            flexWrap: 'wrap',
            gap: 8,
            justifyContent: 'space-between',
            padding: '10px 16px',
          }}
        >
          <Space size={4}>
            <Button
              type="text"
              size="small"
              icon={<FileTextOutlined />}
              disabled={!formData.content?.trim()}
              title={t('draftPreviewTip')}
              onClick={() =>
                openDraftPreviewWindow({
                  title: formData.title,
                  content: formData.content ?? '',
                  editorType: formData.editorType,
                  bannerText: t('draftPreviewBanner'),
                  docTitle: formData.title || t('draftPreviewUntitled'),
                })
              }
            >
              {t('previewDraft')}
            </Button>
            <Button
              type="text"
              size="small"
              icon={<EyeOutlined />}
              disabled={!postId}
              loading={createPreviewToken.isPending}
              title={postId ? undefined : t('versionNeedSave')}
              onClick={async () => {
                if (!postId) return;
                try {
                  const tk = await createPreviewToken.mutateAsync({ id: postId });
                  window.open(
                    `${cendBaseUrl()}/${cendLocalePrefix(i18n.language)}/post/detail?id=${postId}&preview_token=${tk.token ?? ''}`,
                    '_blank',
                    'noopener',
                  );
                } catch (error) {
                  console.error('Create preview token failed:', error);
                }
              }}
            >
              {t('previewOnCend')}
            </Button>
            <Button
              type="text"
              size="small"
              icon={<HistoryOutlined />}
              disabled={!postId}
              title={postId ? undefined : t('versionNeedSave')}
              onClick={() => setVersionsOpen(true)}
            >
              {t('versionHistory')}
            </Button>
            <Button
              type="text"
              size="small"
              icon={<ShareAltOutlined />}
              disabled={!postId}
              title={postId ? undefined : t('distributeNeedSave')}
              onClick={() => setSocialDistOpen(true)}
            >
              {t('distributeToSocial')}
            </Button>
          </Space>

          <Space size={8}>
            <Button onClick={handleSaveDraft} loading={saving}>
              {t('saveDraft')}
            </Button>
            <Button type="primary" onClick={handlePublish} loading={saving}>
              {t('publish')}
            </Button>
          </Space>
        </div>
      </div>

      {/* 导入源文件（隐藏触发）：Word/Markdown 均在纯前端解析，零后端参与 */}
      <input
        ref={wordInputRef}
        type="file"
        accept=".docx"
        style={{ display: 'none' }}
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = '';
          if (file) void handleWordImportFile(file);
        }}
      />
      <input
        ref={mdInputRef}
        type="file"
        accept=".md,.markdown,text/markdown"
        style={{ display: 'none' }}
        onChange={(e) => {
          const file = e.target.files?.[0];
          e.target.value = '';
          if (file) void handleMarkdownImportFile(file);
        }}
      />

      {/* 社交分发：以本文章为源帖预填新建分发 */}
      <SocialDistributionDrawer
        open={socialDistOpen}
        prefill={{
          postId: postId ?? undefined,
          postTitle: formData.title || undefined,
          overrideText: formData.title ? `${formData.title}` : undefined,
        }}
        onClose={() => setSocialDistOpen(false)}
        onSuccess={() => setSocialDistOpen(false)}
      />

      {/* 版本历史：查看快照/与当前内容 diff/一键恢复 */}
      <VersionHistoryDrawer
        open={versionsOpen}
        onClose={() => setVersionsOpen(false)}
        kind="post"
        targetId={postId}
        lang={lang}
        currentContent={formData.content ?? ''}
        onRestored={() => {
          // 恢复后重新拉取服务端数据覆盖表单（本地草稿不再相关）；
          // 待表单落定后再清草稿，防止拉取期间挂起的暂存定时器把旧内容写回
          fetchPost(lang)
            .then(() => clearDraft(lang))
            .catch((error) => {
              console.error('Refetch post after restore failed:', error);
            });
        }}
      />
    </ContentContainer>
  );
};

export default PostEditPage;
