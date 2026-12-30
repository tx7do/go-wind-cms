import { useEffect, useMemo, useRef, useState } from 'react';
import type { ActionType, ProColumns } from '@ant-design/pro-components';
import {
  App,
  Button,
  Drawer,
  Empty,
  Popconfirm,
  Tag,
  Typography,
} from 'antd';
import {
  CopyOutlined,
  DeleteOutlined,
  DownloadOutlined,
  EyeOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';
import { useNavigate } from 'react-router-dom';
import dayjs from 'dayjs';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { PaginationQuery } from '@/core';
import type {
  contentservicev1_FormSubmission as FormSubmission,
  contentservicev1_Page as PageItem,
} from '@/api/generated/admin/service/v1';
import { fetchListPages } from '@/api/hooks/page';
import {
  submissionsToCsv,
  useDeleteFormSubmission,
  useFormSubmissionsList,
} from '@/api/hooks/form-submission';

interface PageLookup {
  id: string;
  title: string;
  slug: string;
}

interface SectionLookup {
  id: string;
  name: string;
  type: string;
}

function pickPageTitle(page: PageItem, lang: string): string {
  const tr =
    page.translations?.find((t) => t.languageCode === lang) ||
    page.translations?.[0];
  return tr?.title || page.slug || tr?.slug || `#${page.id}`;
}

function flattenPages(pages: PageItem[]): PageItem[] {
  const out: PageItem[] = [];
  const walk = (list: PageItem[]) => {
    for (const p of list) {
      out.push(p);
      const children = p.children as PageItem[] | undefined;
      if (children && children.length > 0) walk(children);
    }
  };
  walk(pages);
  return out;
}

const SECTION_TYPE_SHORT: Record<string, { zh: string; en: string }> = {
  SECTION_TYPE_FORM: { zh: '表单', en: 'Form' },
  SECTION_TYPE_RICH_TEXT: { zh: '富文本', en: 'Rich Text' },
  SECTION_TYPE_MARKDOWN: { zh: 'Markdown', en: 'Markdown' },
  SECTION_TYPE_CUSTOM: { zh: '自定义', en: 'Custom' },
};

/**
 * 表单提交管理页：
 * 自动解析 page_id / section_id 为可读的页面标题/别名与区块名称，
 * 并支持按来源页面与内容关键词检索。
 */
const FormSubmissionManagement = () => {
  const { t, i18n } = useTranslation('form-submission');
  const navigate = useNavigate();
  const { message } = App.useApp();
  const actionRef = useRef<ActionType>(null);
  const isZh = (i18n.language || '').startsWith('zh');

  const [detail, setDetail] = useState<FormSubmission | undefined>();
  const [items, setItems] = useState<FormSubmission[]>([]);
  const [filterParams, setFilterParams] = useState<{
    pageId?: string;
    sectionId?: string;
    keyword?: string;
  }>({});

  // 页面与区块字典：用于把冷冰冰的 ID 转成人类可读名称
  const [pageMap, setPageMap] = useState<Record<string, PageLookup>>({});
  const [sectionMap, setSectionMap] = useState<Record<string, SectionLookup>>({});

  const listMutation = useFormSubmissionsList();
  const deleteMutation = useDeleteFormSubmission();

  useEffect(() => {
    let cancelled = false;
    fetchListPages(new PaginationQuery({ paging: { page: 1, pageSize: 200 } }))
      .then((resp) => {
        if (cancelled) return;
        const flat = flattenPages((resp?.items ?? []) as PageItem[]);
        const nextPages: Record<string, PageLookup> = {};
        const nextSections: Record<string, SectionLookup> = {};
        for (const p of flat) {
          if (!p.id) continue;
          const slug = p.slug || p.translations?.[0]?.slug || '';
          nextPages[p.id] = {
            id: p.id,
            title: pickPageTitle(p, i18n.language),
            slug,
          };
          for (const s of p.sections ?? []) {
            if (!s.id) continue;
            nextSections[s.id] = {
              id: s.id,
              name: s.name || '',
              type: s.type || '',
            };
          }
        }
        setPageMap(nextPages);
        setSectionMap(nextSections);
      })
      .catch((error: unknown) => {
        console.warn('Load page lookup for form submissions failed:', error);
      });
    return () => {
      cancelled = true;
    };
  }, [i18n.language]);

  const pageSelectOptions = useMemo(
    () =>
      Object.values(pageMap).map((p) => ({
        value: p.id,
        label: p.slug && p.title !== p.slug ? `${p.title} (${p.slug})` : p.title,
      })),
    [pageMap],
  );

  // 客户端按关键词过滤提交内容
  const displayItems = useMemo(() => {
    const kw = (filterParams.keyword ?? '').trim().toLowerCase();
    if (!kw) return items;
    return items.filter((row) => {
      const data = row.data ?? {};
      return Object.entries(data).some(
        ([k, v]) => k.toLowerCase().includes(kw) || String(v ?? '').toLowerCase().includes(kw),
      );
    });
  }, [items, filterParams.keyword]);

  const loadItems = async (params?: Record<string, unknown>) => {
    const pageId = typeof params?.pageId === 'string' && params.pageId ? params.pageId : undefined;
    const sectionId =
      typeof params?.sectionId === 'string' && params.sectionId ? params.sectionId : undefined;
    const keyword = typeof params?.keyword === 'string' ? params.keyword : undefined;

    setFilterParams({ pageId, sectionId, keyword });

    const formValues: Record<string, string> = {};
    if (pageId) formValues.pageId = pageId;
    if (sectionId) formValues.sectionId = sectionId;

    const q = new PaginationQuery({
      paging: { page: 1, pageSize: 200 },
      formValues: Object.keys(formValues).length > 0 ? formValues : undefined,
      orderBy: ['-id'],
    });
    const resp = await listMutation.mutateAsync(q);
    const rows = (resp?.items ?? []) as FormSubmission[];
    setItems(rows);
    return { data: rows, total: Number(resp?.total) || rows.length, success: true };
  };

  const handleDelete = async (record: FormSubmission) => {
    if (!record.id) return;
    try {
      await deleteMutation.mutateAsync({ id: record.id });
      message.success(t('deleteSuccess'));
      actionRef.current?.reload();
    } catch (error) {
      console.error('Delete form submission failed:', error);
    }
  };

  const handleExportCsv = () => {
    if (displayItems.length === 0) {
      message.warning(t('nothingToExport'));
      return;
    }
    const blob = new Blob([submissionsToCsv(displayItems)], { type: 'text/csv;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `form-submissions-${new Date().toISOString().slice(0, 10)}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const renderPageCell = (pageId?: string) => {
    if (!pageId) return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
    const info = pageMap[pageId];
    if (!info) {
      return (
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{pageId}
        </span>
      );
    }
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 1, minWidth: 0 }}>
        <a
          onClick={() => navigate(`/content/pages/edit/${pageId}?lang=${i18n.language}`)}
          style={{
            color: 'var(--gowind-primary-text)',
            cursor: 'pointer',
            fontWeight: 500,
            overflow: 'hidden',
            textDecoration: 'none',
            textOverflow: 'ellipsis',
            whiteSpace: 'nowrap',
          }}
          onMouseEnter={(e) => {
            e.currentTarget.style.color = 'var(--ant-color-primary-hover)';
            e.currentTarget.style.textDecoration = 'underline';
          }}
          onMouseLeave={(e) => {
            e.currentTarget.style.color = 'var(--gowind-primary-text)';
            e.currentTarget.style.textDecoration = 'none';
          }}
        >
          {info.title}
        </a>
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 11,
          }}
        >
          {info.slug ? `${info.slug} · #${pageId}` : `#${pageId}`}
        </span>
      </div>
    );
  };

  const renderSectionCell = (sectionId?: string) => {
    if (!sectionId) return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
    const info = sectionMap[sectionId];
    if (!info) {
      return (
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{sectionId}
        </span>
      );
    }
    const typeLabel = info.type
      ? isZh
        ? SECTION_TYPE_SHORT[info.type]?.zh ?? info.type
        : SECTION_TYPE_SHORT[info.type]?.en ?? info.type
      : undefined;
    const primary = info.name || typeLabel;
    if (!primary) {
      return (
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{sectionId}
        </span>
      );
    }
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 1, minWidth: 0 }}>
        <span
          style={{
            fontSize: 13,
            overflow: 'hidden',
            textOverflow: 'ellipsis',
            whiteSpace: 'nowrap',
          }}
        >
          {primary}
        </span>
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 11,
          }}
        >
          #{sectionId}
        </span>
      </div>
    );
  };

  const columns: ProColumns<FormSubmission>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      search: false,
      align: 'center',
      width: 64,
      render: (_, record) => (
        <span
          style={{
            color: 'var(--ant-color-text-tertiary)',
            fontSize: 12,
            fontVariantNumeric: 'tabular-nums',
          }}
        >
          {record.id}
        </span>
      ),
    },
    {
      title: isZh ? '来源页面' : t('pageId'),
      dataIndex: 'pageId',
      valueType: 'select',
      width: 210,
      fieldProps: {
        options: pageSelectOptions,
        showSearch: true,
        allowClear: true,
        placeholder: isZh ? '选择页面' : 'Select page',
        optionFilterProp: 'label',
      },
      render: (_, record) => renderPageCell(record.pageId),
    },
    {
      title: isZh ? '区块' : t('sectionId'),
      dataIndex: 'sectionId',
      width: 130,
      fieldProps: {
        allowClear: true,
        placeholder: t('sectionId'),
      },
      render: (_, record) => renderSectionCell(record.sectionId),
    },
    {
      // 搜索专用：内容关键词
      title: isZh ? '内容关键词' : 'Keyword',
      dataIndex: 'keyword',
      hideInTable: true,
      fieldProps: {
        allowClear: true,
        placeholder: isZh ? '搜邮箱 / 姓名 / 留言' : 'Search email / name / message',
      },
    },
    {
      title: t('dataSummary'),
      search: false,
      ellipsis: true,
      render: (_, record) => {
        const data = record.data ?? {};
        const entries = Object.entries(data);
        if (entries.length === 0) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        return (
          <div style={{ alignItems: 'center', display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {entries.slice(0, 3).map(([k, v]) => (
              <Tag
                key={k}
                style={{
                  borderRadius: 6,
                  fontSize: 12,
                  marginInlineEnd: 0,
                  maxWidth: 260,
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                <span style={{ color: 'var(--ant-color-text-tertiary)', marginRight: 4 }}>{k}:</span>
                <span>{v || '—'}</span>
              </Tag>
            ))}
            {entries.length > 3 && (
              <span style={{ color: 'var(--ant-color-text-tertiary)', fontSize: 12 }}>
                +{entries.length - 3}
              </span>
            )}
          </div>
        );
      },
    },
    {
      title: t('submittedAt'),
      dataIndex: 'createdAt',
      search: false,
      width: 165,
      render: (_, record) =>
        record.createdAt ? (
          <span
            style={{
              color: 'var(--ant-color-text-secondary)',
              fontSize: 13,
              fontVariantNumeric: 'tabular-nums',
            }}
          >
            {dayjs(record.createdAt).format('YYYY-MM-DD HH:mm:ss')}
          </span>
        ) : (
          <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>
        ),
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 168,
      fixed: 'right',
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'detail',
              label: t('detail'),
              icon: <EyeOutlined />,
              onClick: () => setDetail(record),
            },
            {
              key: 'delete',
              label: t('common:button.delete'),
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

  const detailEntries = Object.entries(detail?.data ?? {});

  return (
    <ContentContainer>
      <ListTable<FormSubmission>
        headerTitle={t('title')}
        actionRef={actionRef}
        loading={listMutation.isPending}
        rowKey="id"
        columns={columns}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 6,
        }}
        request={loadItems}
        dataSource={displayItems}
        toolBarRender={() => [
          <Button key="export" size="small" icon={<DownloadOutlined />} onClick={handleExportCsv}>
            {t('exportCsv')}
          </Button>,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: true,
        }}
        size="small"
        bordered
        cardBordered={false}
        pagination={{
          pageSize: 20,
          showSizeChanger: true,
        }}
      />

      <Drawer
        open={Boolean(detail)}
        onClose={() => setDetail(undefined)}
        title={`${t('detail')} #${detail?.id ?? ''}`}
        width={480}
        destroyOnHidden
        styles={{
          body: { padding: '20px 24px' },
          footer: { padding: '12px 24px' },
        }}
        footer={
          detail && (
            <div
              style={{
                alignItems: 'center',
                display: 'flex',
                justifyContent: 'space-between',
                width: '100%',
              }}
            >
              <Popconfirm
                title={t('deleteConfirm')}
                onConfirm={async () => {
                  await handleDelete(detail);
                  setDetail(undefined);
                }}
              >
                <Button danger type="text" icon={<DeleteOutlined />}>
                  {t('common:button.delete')}
                </Button>
              </Popconfirm>
              <Button onClick={() => setDetail(undefined)}>
                {t('common:button.close', { defaultValue: isZh ? '关闭' : 'Close' })}
              </Button>
            </div>
          )
        }
      >
        {detail && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
            {/* 来源元信息卡片 */}
            <div
              style={{
                border: '1px solid var(--ant-color-border-secondary)',
                borderRadius: 10,
                display: 'grid',
                gap: 14,
                gridTemplateColumns: '1fr 1fr',
                padding: '14px 16px',
              }}
            >
              <div>
                <div style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11, marginBottom: 4 }}>
                  {isZh ? '来源页面' : t('pageId')}
                </div>
                {renderPageCell(detail.pageId)}
              </div>
              <div>
                <div style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11, marginBottom: 4 }}>
                  {isZh ? '区块' : t('sectionId')}
                </div>
                {renderSectionCell(detail.sectionId)}
              </div>
              <div style={{ gridColumn: '1 / -1', borderTop: '1px solid var(--ant-color-split)', paddingTop: 12 }}>
                <div style={{ color: 'var(--ant-color-text-secondary)', fontSize: 11, marginBottom: 4 }}>
                  {t('submittedAt')}
                </div>
                <span style={{ fontSize: 13, fontVariantNumeric: 'tabular-nums' }}>
                  {detail.createdAt ? dayjs(detail.createdAt).format('YYYY-MM-DD HH:mm:ss') : '—'}
                </span>
              </div>
            </div>

            {/* 字段明细 */}
            <div>
              <div
                style={{
                  alignItems: 'center',
                  display: 'flex',
                  justifyContent: 'space-between',
                  marginBottom: 10,
                }}
              >
                <span style={{ alignItems: 'center', display: 'inline-flex', gap: 8, fontSize: 13, fontWeight: 600 }}>
                  <span>{t('dataSummary')}</span>
                  <Tag
                    style={{
                      borderRadius: 999,
                      fontSize: 11,
                      fontVariantNumeric: 'tabular-nums',
                      fontWeight: 400,
                      marginInlineEnd: 0,
                    }}
                  >
                    {detailEntries.length}
                  </Tag>
                </span>
                {detailEntries.length > 0 && (
                  <Button
                    size="small"
                    type="text"
                    icon={<CopyOutlined />}
                    onClick={() => {
                      navigator.clipboard
                        .writeText(JSON.stringify(detail.data ?? {}, null, 2))
                        .then(() => message.success(isZh ? '已复制 JSON' : 'JSON copied'))
                        .catch((err: unknown) => {
                          console.warn('Copy JSON failed:', err);
                        });
                    }}
                  >
                    {isZh ? '复制 JSON' : 'Copy JSON'}
                  </Button>
                )}
              </div>

              {detailEntries.length > 0 ? (
                <div
                  style={{
                    border: '1px solid var(--ant-color-border-secondary)',
                    borderRadius: 10,
                    overflow: 'hidden',
                  }}
                >
                  {detailEntries.map(([key, value], idx) => (
                    <div
                      key={key}
                      style={{
                        borderTop: idx > 0 ? '1px solid var(--ant-color-split)' : 'none',
                        padding: '12px 16px',
                      }}
                    >
                      <div
                        style={{
                          color: 'var(--ant-color-text-secondary)',
                          fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
                          fontSize: 11,
                          marginBottom: 4,
                        }}
                      >
                        {key}
                      </div>
                      <Typography.Text
                        copyable={Boolean(value)}
                        style={{
                          color: 'var(--ant-color-text)',
                          fontSize: 13,
                          whiteSpace: 'pre-wrap',
                          wordBreak: 'break-all',
                        }}
                      >
                        {value || '—'}
                      </Typography.Text>
                    </div>
                  ))}
                </div>
              ) : (
                <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description={t('noData')} />
              )}
            </div>
          </div>
        )}
      </Drawer>
    </ContentContainer>
  );
};

export default FormSubmissionManagement;
