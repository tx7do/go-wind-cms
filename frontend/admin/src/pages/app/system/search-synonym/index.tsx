import { useMemo, useState } from 'react';
import type { ProColumns } from '@ant-design/pro-components';
import { App, Button, Drawer, Form, Input, Select, Space, Tag, Typography } from 'antd';
import { DeleteOutlined, PlusOutlined } from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import ListTable from '@/components/common/ListTable';
import TableActions from '@/components/common/TableActions';
import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import { apiClient } from '@/api/client';

const { Text } = Typography;

interface SynonymRow {
  id?: string;
  term?: string;
  synonyms?: string[];
  enabled?: boolean;
}

/**
 * 搜索同义词管理页（租户级词库）：检索时查询侧按触发词扩展（OR 组），
 * 免索引重建、保存即时生效。
 */
export default function SearchSynonymPage() {
  const { t } = useTranslation('search-synonym');
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [form] = Form.useForm<{ term: string; synonyms: string[] }>();

  const [drawerOpen, setDrawerOpen] = useState(false);
  const [keyword, setKeyword] = useState('');

  const listQuery = useQuery({
    queryKey: ['searchSynonyms'],
    queryFn: () => apiClient.searchSynonymService.List({}),
  });

  const refresh = () => queryClient.invalidateQueries({ queryKey: ['searchSynonyms'] });

  const createMutation = useMutation({
    mutationFn: (values: { term: string; synonyms: string[] }) => {
      const synonyms = values.synonyms.map((x) => x.trim()).filter(Boolean);
      return apiClient.searchSynonymService.Create({
        data: { term: values.term.trim(), synonyms, enabled: true },
      });
    },
    onSuccess: () => {
      message.success(t('created'));
      form.resetFields();
      setDrawerOpen(false);
      refresh();
    },
    onError: (error: Error) => {
      console.error('create search synonym failed:', error);
      message.error(error?.message || t('saveFailed'));
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => apiClient.searchSynonymService.Delete({ id }),
    onSuccess: () => {
      message.success(t('deleted'));
      refresh();
    },
    onError: (error: Error) => {
      console.error('delete search synonym failed:', error);
      message.error(error?.message || t('deleteFailed'));
    },
  });

  const handleSave = async () => {
    const values = await form.validateFields().catch(() => null);
    if (values === null) return;
    await createMutation.mutateAsync(values);
  };

  const rawItems = useMemo(() => (listQuery.data?.items ?? []) as SynonymRow[], [listQuery.data]);
  const filteredItems = useMemo(() => {
    const kw = keyword.trim().toLowerCase();
    if (!kw) return rawItems;
    return rawItems.filter((item) => {
      const hay = `${item.term ?? ''} ${(item.synonyms ?? []).join(' ')}`.toLowerCase();
      return hay.includes(kw);
    });
  }, [rawItems, keyword]);

  const columns: ProColumns<SynonymRow>[] = [
    {
      title: 'ID',
      dataIndex: 'id',
      search: false,
      width: 72,
      render: (_, record) => (
        <Text
          type="secondary"
          style={{
            fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
            fontSize: 12,
          }}
        >
          #{record.id}
        </Text>
      ),
    },
    {
      title: t('keyword'),
      dataIndex: 'keyword',
      hideInTable: true,
      fieldProps: {
        allowClear: true,
        placeholder: t('keywordPlaceholder'),
      },
    },
    {
      title: t('term'),
      dataIndex: 'term',
      search: false,
      width: 180,
      render: (_, record) => (
        <span style={{ fontWeight: 600, color: 'var(--ant-color-text)' }}>
          {record.term || '—'}
        </span>
      ),
    },
    {
      title: t('synonyms'),
      dataIndex: 'synonyms',
      search: false,
      render: (_, record) => {
        const list = record.synonyms ?? [];
        if (list.length === 0) {
          return <span style={{ color: 'var(--ant-color-text-quaternary)' }}>—</span>;
        }
        return (
          <Space wrap size={[4, 4]}>
            {list.map((word) => (
              <Tag key={word} color="blue" style={{ marginInlineEnd: 0 }}>
                {word}
              </Tag>
            ))}
          </Space>
        );
      },
    },
    {
      title: t('action'),
      valueType: 'option',
      width: 112,
      render: (_, record) => (
        <TableActions
          record={record}
          actions={[
            {
              key: 'delete',
              label: t('common:button.delete'),
              icon: <DeleteOutlined />,
              danger: true,
              confirm: {
                title: t('deleteConfirmTitle'),
                description: t('deleteConfirmDesc', { term: record.term ?? '' }),
              },
              onClick: () => record.id && deleteMutation.mutate(record.id),
            },
          ]}
        />
      ),
    },
  ];

  return (
    <ContentContainer>
      <ListTable<SynonymRow>
        headerTitle={t('title')}
        rowKey="id"
        loading={listQuery.isPending}
        columns={columns}
        search={{
          labelWidth: 'auto',
          defaultCollapsed: false,
          collapseRender: false,
          span: 8,
        }}
        onSubmit={(params) => setKeyword(params.keyword ? String(params.keyword) : '')}
        onReset={() => setKeyword('')}
        request={async () => {
          const resp = await listQuery.refetch();
          const items = (resp.data?.items ?? []) as SynonymRow[];
          return { data: items, total: items.length, success: true };
        }}
        dataSource={filteredItems}
        toolBarRender={() => [
          <Button
            key="create"
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              form.resetFields();
              setDrawerOpen(true);
            }}
          >
            {t('add')}
          </Button>,
        ]}
        options={{
          density: false,
          fullScreen: false,
          setting: false,
          reload: () => void listQuery.refetch(),
        }}
        size="small"
        cardBordered={false}
        pagination={{ pageSize: 15, showSizeChanger: true }}
      />

      <Drawer
        title={t('add')}
        open={drawerOpen}
        placement="right"
        width={500}
        onClose={() => setDrawerOpen(false)}
        destroyOnHidden
        footer={
          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
            <Button onClick={() => setDrawerOpen(false)}>
              {t('common:button.cancel')}
            </Button>
            <Button
              type="primary"
              loading={createMutation.isPending}
              onClick={handleSave}
            >
              {t('common:button.submit')}
            </Button>
          </div>
        }
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="term"
            label={t('term')}
            rules={[{ required: true, message: t('termRequired') }]}
          >
            <Input allowClear placeholder={t('termPlaceholder')} />
          </Form.Item>
          <Form.Item
            name="synonyms"
            label={t('synonyms')}
            rules={[{ required: true, message: t('synonymsRequired') }]}
            extra={t('hint')}
          >
            <Select
              mode="tags"
              tokenSeparators={[',', '，']}
              placeholder={t('synonymsTagsPlaceholder')}
              open={false}
            />
          </Form.Item>
        </Form>
      </Drawer>
    </ContentContainer>
  );
}
