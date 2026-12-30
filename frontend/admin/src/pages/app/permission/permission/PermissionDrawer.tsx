import { useRef, useState, useEffect, useMemo } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormRadio,
} from '@ant-design/pro-components';
import {
  App,
  TreeSelect,
  Form,
  Tree,
  Spin,
  Button,
  Input,
  Tabs,
  Tag,
  Empty,
  Tooltip,
} from 'antd';
import {
  NodeExpandOutlined,
  NodeCollapseOutlined,
  CheckSquareOutlined,
  BorderOutlined,
  SearchOutlined,
  MenuOutlined,
  ApiOutlined,
} from '@ant-design/icons';

import { PaginationQuery } from '@/core';
import { useTranslation } from 'react-i18next';
import { useQueryClient } from '@tanstack/react-query';
import { useCreatePermission, useUpdatePermission } from '@/api/hooks/permission';
import { fetchListPermissionGroups } from '@/api/hooks/permission-group';
import { fetchListMenus } from '@/api/hooks/menu';
import { useDrawerCloseGuard } from '@/components/common/use-drawer-close-guard';
import { fetchListApis } from '@/api/hooks/api';
import {
  getStatusOptions,
  buildTreeSelectData,
  buildMenuTree,
  buildApiTree,
  filterIds,
} from './constants';

interface PermTreeNode {
  key: React.Key;
  value?: React.Key;
  id?: React.Key;
  title?: React.ReactNode;
  selectable?: boolean;
  apiMeta?: {
    isModule?: boolean;
    module?: string;
    count?: number;
    method?: string;
    path?: string;
    description?: string;
  };
  children?: PermTreeNode[];
}

const collectAllPermKeys = (tree: PermTreeNode[]): React.Key[] => {
  const keys: React.Key[] = [];
  const walk = (nodes: PermTreeNode[]) => {
    nodes.forEach((n) => {
      const k = n.key ?? n.value ?? n.id;
      if (k !== undefined) keys.push(k);
      if (n.children?.length) walk(n.children);
    });
  };
  walk(tree);
  return keys;
};

const HTTP_METHOD_COLORS: Record<string, string> = {
  GET: 'blue',
  POST: 'green',
  PUT: 'orange',
  PATCH: 'gold',
  DELETE: 'red',
};

// 收集叶子节点 key（用于 API 统计）
const collectLeafPermKeys = (tree: PermTreeNode[]): string[] => {
  const keys: string[] = [];
  const walk = (nodes: PermTreeNode[]) => {
    nodes.forEach((n) => {
      if (n.children?.length) {
        walk(n.children);
      } else if (n.key !== null && n.key !== undefined) {
        keys.push(String(n.key));
      }
    });
  };
  walk(tree);
  return keys;
};

// 根据关键词 + 「只看已选」过滤树（保留匹配节点的祖先路径）
const filterPermTree = (
  nodes: PermTreeNode[],
  options: { keyword: string; onlySelected: boolean; selectedSet: Set<string> },
): PermTreeNode[] => {
  const { keyword, onlySelected, selectedSet } = options;
  const q = keyword.trim().toLowerCase();
  if (!q && !onlySelected) return nodes;

  const walk = (list: PermTreeNode[]): PermTreeNode[] => {
    const result: PermTreeNode[] = [];
    for (const node of list) {
      const key = String(node.key ?? '');
      const titleText = String(node.title ?? '').toLowerCase();
      const children = node.children?.length ? walk(node.children) : [];

      const matchKeyword = !q || titleText.includes(q);
      const matchSelected = !onlySelected || selectedSet.has(key);
      const selfMatches = matchKeyword && matchSelected;

      if (selfMatches || children.length > 0) {
        result.push({
          ...node,
          ...(node.children?.length
            ? { children: children.length > 0 ? children : node.children }
            : {}),
        });
      }
    }
    return result;
  };

  return walk(nodes);
};

// 过滤状态下安全合并勾选变更：只更新当前可见节点，保留被过滤隐藏的勾选
const mergeFilteredCheck = (
  prevKeys: string[],
  nextVisibleChecked: string[],
  visibleTree: PermTreeNode[],
): string[] => {
  const visibleAll = new Set(collectAllPermKeys(visibleTree).map(String));
  const preserved = prevKeys.filter((k) => !visibleAll.has(k));
  const merged = new Set([...preserved, ...nextVisibleChecked]);
  return Array.from(merged);
};

interface PermissionDrawerProps {
  open: boolean;
  mode: 'create' | 'edit';
  data?: Record<string, unknown> | null;
  groupId: string;
  onClose: () => void;
  onSuccess: () => void;
}

// 菜单/API 目录的 60s TTL 缓存（对齐上游 staleTime 语义）：准静态目录不再每次
// 开抽屉全量重拉（API 全量 payload 数百行，60 秒内复用）；提交成功面走
// invalidateDirCache 失效，保证下次开抽屉勾选到最新目录。
const DIR_CACHE_TTL_MS = 60_000;
const dirCache = new Map<string, { at: number; data: unknown }>();
const fetchDirCached = <T,>(key: string, fetcher: () => Promise<T>): Promise<T> => {
  const hit = dirCache.get(key);
  if (hit && Date.now() - hit.at < DIR_CACHE_TTL_MS) return Promise.resolve(hit.data as T);
  return fetcher().then((data) => {
    dirCache.set(key, { at: Date.now(), data });
    return data;
  });
};
const invalidateDirCache = (): void => {
  dirCache.clear();
};

/**
 * 权限点编辑/创建抽屉组件
 */
const PermissionDrawer: React.FC<PermissionDrawerProps> = ({
  open,
  mode,
  data,
  groupId,
  onClose,
  onSuccess,
}) => {
  const { t } = useTranslation('permission');
  const formRef = useRef<ProFormInstance>(null);

  // 关闭守卫：遮罩/ESC/X/取消统一，脏数据先确认（docs/form_drawer_close_guard.md）
  const { guardClose, handleValuesChange } = useDrawerCloseGuard(open, onClose);
  const queryClient = useQueryClient();
  const { message } = App.useApp();

  const [confirmLoading, setConfirmLoading] = useState(false);
  const [activeTab, setActiveTab] = useState<'menus' | 'apis'>('menus');

  // 分组下拉数据
  const [groupTreeData, setGroupTreeData] = useState<ReturnType<typeof buildTreeSelectData>>([]);

  // 菜单树数据 + 勾选 + 展开 + 筛选（key/id 已是 uint64 字符串）
  const [menuTreeData, setMenuTreeData] = useState<PermTreeNode[]>([]);
  const [menuCheckedKeys, setMenuCheckedKeys] = useState<string[]>([]);
  const [menuHalfCheckedKeys, setMenuHalfCheckedKeys] = useState<string[]>([]);
  const [menuExpandedKeys, setMenuExpandedKeys] = useState<React.Key[]>([]);
  const [menuTreeLoading, setMenuTreeLoading] = useState(false);
  const [menuSearch, setMenuSearch] = useState('');
  const [menuOnlySelected, setMenuOnlySelected] = useState(false);

  // API 树数据 + 勾选 + 展开 + 筛选
  const [apiTreeData, setApiTreeData] = useState<PermTreeNode[]>([]);
  const [apiCheckedKeys, setApiCheckedKeys] = useState<string[]>([]);
  const [apiExpandedKeys, setApiExpandedKeys] = useState<React.Key[]>([]);
  const [apiTreeLoading, setApiTreeLoading] = useState(false);
  const [apiSearch, setApiSearch] = useState('');
  const [apiOnlySelected, setApiOnlySelected] = useState(false);

  // 加载树形数据
  useEffect(() => {
    if (!open) return;
    let cancelled = false;
    const timer = setTimeout(() => {
      // 加载分组下拉
      fetchListPermissionGroups(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          if (!cancelled) setGroupTreeData(buildTreeSelectData(res?.items || []));
        })
        .catch((error: unknown) => {
          console.error('fetch permission groups failed:', error);
          if (!cancelled) setGroupTreeData([]);
        });

      // 加载菜单树（60s TTL 缓存）
      setMenuTreeLoading(true);
      fetchDirCached('menus', () => fetchListMenus(new PaginationQuery({ formValues: { status: 'ON' } })))
        .then((res) => {
          if (cancelled) return;
          const tree = buildMenuTree(res?.items, t);
          setMenuTreeData(tree);
          // 默认展开全部
          setMenuExpandedKeys(collectAllPermKeys(tree));
        })
        .catch((error: unknown) => {
          console.error('fetch menu tree failed:', error);
          if (!cancelled) setMenuTreeData([]);
        })
        .finally(() => {
          if (!cancelled) setMenuTreeLoading(false);
        });

      // 加载 API 树（60s TTL 缓存）
      setApiTreeLoading(true);
      fetchDirCached('apis', () => fetchListApis(new PaginationQuery({})))
        .then((res) => {
          if (cancelled) return;
          const tree = buildApiTree(res?.items, t);
          setApiTreeData(tree);
          // 默认展开全部
          setApiExpandedKeys(collectAllPermKeys(tree));
        })
        .catch((error: unknown) => {
          console.error('fetch api tree failed:', error);
          if (!cancelled) setApiTreeData([]);
        })
        .finally(() => {
          if (!cancelled) setApiTreeLoading(false);
        });
    }, 0);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [open, t]);

  // 打开时清空上次会话遗留的勾选态与搜索词，编辑模式再回填
  useEffect(() => {
    if (!open) return;
    const timer = setTimeout(() => {
      if (mode === 'edit' && data) {
        formRef.current?.setFieldsValue({
          name: data.name || '',
          code: data.code || '',
          groupId: data.groupId || groupId,
          status: data.status || 'ON',
        });
        setMenuCheckedKeys(Array.isArray(data.menuIds) ? data.menuIds.filter((v): v is string => typeof v === 'string') : []);
        setMenuHalfCheckedKeys([]);
        setApiCheckedKeys(Array.isArray(data.apiIds) ? data.apiIds.filter((v): v is string => typeof v === 'string') : []);
      } else {
        setMenuCheckedKeys([]);
        setMenuHalfCheckedKeys([]);
        setApiCheckedKeys([]);
      }
      setMenuSearch('');
      setMenuOnlySelected(false);
      setApiSearch('');
      setApiOnlySelected(false);
      setActiveTab('menus');
    }, 0);
    return () => clearTimeout(timer);
  }, [open, mode, data, groupId]);

  const menuAllKeys = useMemo(() => collectAllPermKeys(menuTreeData).map(String), [menuTreeData]);
  const apiLeafKeys = useMemo(() => collectLeafPermKeys(apiTreeData), [apiTreeData]);

  const menuCheckedSet = useMemo(
    () => new Set([...menuCheckedKeys, ...menuHalfCheckedKeys]),
    [menuCheckedKeys, menuHalfCheckedKeys],
  );
  const apiCheckedSet = useMemo(() => new Set(apiCheckedKeys), [apiCheckedKeys]);

  const menuSelectedCount = useMemo(
    () => menuAllKeys.filter((k) => menuCheckedKeys.includes(k)).length,
    [menuAllKeys, menuCheckedKeys],
  );
  const apiSelectedCount = useMemo(
    () => apiLeafKeys.filter((k) => apiCheckedSet.has(k)).length,
    [apiLeafKeys, apiCheckedSet],
  );

  const isMenuFiltered = menuSearch.trim() !== '' || menuOnlySelected;
  const isApiFiltered = apiSearch.trim() !== '' || apiOnlySelected;

  const filteredMenuTree = useMemo(
    () => filterPermTree(menuTreeData, { keyword: menuSearch, onlySelected: menuOnlySelected, selectedSet: menuCheckedSet }),
    [menuTreeData, menuSearch, menuOnlySelected, menuCheckedSet],
  );
  const filteredApiTree = useMemo(
    () => filterPermTree(apiTreeData, { keyword: apiSearch, onlySelected: apiOnlySelected, selectedSet: apiCheckedSet }),
    [apiTreeData, apiSearch, apiOnlySelected, apiCheckedSet],
  );

  // 搜索或切换「只看已选」时自动展开匹配到的节点：
  // 过滤态用「派生值」直算（effect 里同步 setState 会触发级联渲染告警），
  // 非过滤态沿用用户手动展开的 keys。
  const effectiveMenuExpandedKeys = useMemo(
    () => (isMenuFiltered ? collectAllPermKeys(filteredMenuTree) : menuExpandedKeys),
    [isMenuFiltered, filteredMenuTree, menuExpandedKeys],
  );
  const effectiveApiExpandedKeys = useMemo(
    () => (isApiFiltered ? collectAllPermKeys(filteredApiTree) : apiExpandedKeys),
    [isApiFiltered, filteredApiTree, apiExpandedKeys],
  );

  // 统一面板工具条
  const renderPanelHeader = (opts: {
    search: string;
    onSearchChange: (val: string) => void;
    searchPlaceholder: string;
    onlySelected: boolean;
    onToggleOnlySelected: () => void;
    selectedCount: number;
    treeData: PermTreeNode[];
    onExpand: (keys: React.Key[]) => void;
    onCheckAll: () => void;
    onClearAll: () => void;
  }) => (
    <div className="flex flex-wrap items-center gap-2 border-b border-slate-200 bg-slate-50/80 px-3 py-2.5 dark:border-[#263349] dark:bg-[#161f30]">
      <Input
        size="small"
        allowClear
        prefix={<SearchOutlined className="text-slate-400" />}
        placeholder={opts.searchPlaceholder}
        value={opts.search}
        onChange={(e) => opts.onSearchChange(e.target.value)}
        className="min-w-[180px] flex-1"
      />
      <Button
        size="small"
        type={opts.onlySelected ? 'primary' : 'default'}
        ghost={opts.onlySelected}
        onClick={opts.onToggleOnlySelected}
      >
        {t('onlySelected', { count: opts.selectedCount })}
      </Button>
      <div className="flex items-center gap-0.5 border-l border-slate-200 pl-2 dark:border-[#263349]">
        <Tooltip title={t('treeExpandAll')}>
          <Button
            type="text"
            size="small"
            icon={<NodeExpandOutlined />}
            onClick={() => opts.onExpand(collectAllPermKeys(opts.treeData))}
          />
        </Tooltip>
        <Tooltip title={t('treeCollapseAll')}>
          <Button
            type="text"
            size="small"
            icon={<NodeCollapseOutlined />}
            onClick={() => opts.onExpand([])}
          />
        </Tooltip>
        <Tooltip title={t('selectAll')}>
          <Button
            type="text"
            size="small"
            icon={<CheckSquareOutlined />}
            onClick={opts.onCheckAll}
          />
        </Tooltip>
        <Tooltip title={t('deselectAll')}>
          <Button
            type="text"
            size="small"
            icon={<BorderOutlined />}
            onClick={opts.onClearAll}
          />
        </Tooltip>
      </div>
    </div>
  );

  // 自定义 API 树节点渲染：模块分组计数 + HTTP 方法彩色徽章 + 等宽路径 + 描述省略
  const renderApiTitle = (node: PermTreeNode) => {
    const meta = node.apiMeta;
    if (!meta) return <span>{node.title}</span>;

    if (meta.isModule) {
      const childIds: string[] = (node.children || []).map((c) => String(c.key));
      const checkedInMod = childIds.filter((id) => apiCheckedSet.has(id)).length;
      const totalInMod = meta.count ?? childIds.length;
      return (
        <span className="inline-flex items-center gap-2">
          <span className="font-semibold text-slate-800 dark:text-slate-100">
            {meta.module}
          </span>
          <span
            className={`rounded-full px-1.5 py-0 text-[11px] leading-4 ${
              checkedInMod > 0
                ? 'bg-blue-500/15 text-blue-600 dark:text-blue-400'
                : 'bg-slate-200/70 text-slate-500 dark:bg-slate-700/60 dark:text-slate-400'
            }`}
          >
            {checkedInMod > 0 ? `${checkedInMod}/${totalInMod}` : totalInMod}
          </span>
        </span>
      );
    }

    const method = meta.method || '';
    const color = HTTP_METHOD_COLORS[method] || 'default';
    const fullTip = [method, meta.path, meta.description].filter(Boolean).join(' ');

    return (
      <div
        className="flex min-w-0 max-w-[540px] items-center gap-2 py-0.5"
        title={fullTip}
      >
        <Tag
          color={color}
          variant="filled"
          className="!m-0 !w-[54px] shrink-0 text-center !font-mono !text-[10px] !font-semibold !leading-[18px]"
        >
          {method || '-'}
        </Tag>
        <span className="shrink-0 font-mono text-xs text-slate-700 dark:text-slate-200">
          {meta.path}
        </span>
        {meta.description ? (
          <span className="min-w-0 truncate text-xs text-slate-500 dark:text-slate-400">
            {meta.description}
          </span>
        ) : null}
      </div>
    );
  };

  // 创建 mutation
  const createMutation = useCreatePermission({
    onSuccess: () => {
      message.success(t('createSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listPermissions'] });
      invalidateDirCache();
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('createFailed'));
    },
  });

  // 更新 mutation
  const updateMutation = useUpdatePermission({
    onSuccess: () => {
      message.success(t('updateSuccess'));
      queryClient.invalidateQueries({ queryKey: ['listPermissions'] });
      invalidateDirCache();
      onSuccess();
      onClose();
    },
    onError: (error: Error) => {
      message.error(error.message || t('updateFailed'));
    },
  });

  // 提交表单
  const handleSubmit = async (values: Record<string, unknown>) => {
    try {
      setConfirmLoading(true);

      const payload = {
        ...values,
        // 菜单绑定 = 勾选节点 ∪ 半选父节点：目录菜单本身是可导航页面，
        // 播种语义为含目录的全量绑定；父子联动下目录呈半选，只提交
        // checkedKeys 会把目录级绑定剥掉（保存后导航目录层级塌陷，实测
        // 53→42 正好丢了 11 个目录绑定）。API 树父节点 key 是
        // 'module_${mod}' 字符串，filterIds 能正确剥离，无需半选合并。
        menuIds: filterIds([
          ...menuCheckedKeys,
          ...menuHalfCheckedKeys,
        ]),
        apiIds: filterIds(apiCheckedKeys),
      };

      if (mode === 'edit' && data?.id) {
        await updateMutation.mutateAsync({ id: String(data.id), values: payload });
      } else {
        await createMutation.mutateAsync({ data: payload });
      }
      return true;
    } catch (error) {
      console.error('save permission failed:', error);
      return false;
    } finally {
      setConfirmLoading(false);
    }
  };

  return (
    <DrawerForm
      formRef={formRef}
      title={mode === 'create' ? t('create') : t('edit')}
      open={open}
      onValuesChange={handleValuesChange}
      initialValues={{
        status: 'ON',
        groupId,
      }}
      onFinish={handleSubmit}
      submitter={{
        searchConfig: {
          submitText: t('common:button.submit'),
          resetText: t('common:button.cancel'),
        },
        submitButtonProps: {
          loading: confirmLoading || createMutation.isPending || updateMutation.isPending,
        },
        resetButtonProps: { onClick: guardClose },
      }}
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 740 }}
      layout="vertical"
    >
      {/* 基础信息：2×2 紧凑卡片 */}
      <div className="mb-4 rounded-lg border border-slate-200 bg-slate-50/50 p-4 pb-0 dark:border-[#263349] dark:bg-[#161f30]/50">
        <div className="grid grid-cols-1 gap-x-4 sm:grid-cols-2">
          <ProFormText
            name="name"
            label={t('name')}
            placeholder={t('namePlaceholder')}
            rules={[{ required: true, message: t('requiredName') }]}
            fieldProps={{ allowClear: true }}
          />

          <ProFormText
            name="code"
            label={t('code')}
            placeholder={t('codePlaceholder')}
            rules={[{ required: true, message: t('requiredCode') }]}
            fieldProps={{ allowClear: true }}
          />

          {/* 所属分组 - TreeSelect（单选） */}
          <Form.Item
            name="groupId"
            label={t('groupId')}
            rules={[{ required: true, message: t('requiredGroupId') }]}
          >
            <TreeSelect
              treeData={groupTreeData}
              placeholder={t('groupIdPlaceholder')}
              allowClear
              showSearch
              treeDefaultExpandAll
            />
          </Form.Item>

          <ProFormRadio.Group
            name="status"
            label={t('status')}
            rules={[{ required: true, message: t('requiredStatus') }]}
            options={getStatusOptions(t)}
            fieldProps={{ optionType: 'button', buttonStyle: 'solid' }}
          />
        </div>
      </div>

      {/* 权限绑定：Tabs 切换，避免双嵌套滚动条 */}
      <Tabs
        activeKey={activeTab}
        onChange={(k) => setActiveTab(k as 'menus' | 'apis')}
        items={[
          {
            key: 'menus',
            label: (
              <span className="inline-flex items-center gap-1.5">
                <MenuOutlined />
                <span>{t('menuIds')}</span>
                <span className="rounded-full bg-slate-200/80 px-1.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                  {menuSelectedCount}/{menuAllKeys.length}
                </span>
              </span>
            ),
            children: (
              <Spin spinning={menuTreeLoading}>
                <div className="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]">
                  {renderPanelHeader({
                    search: menuSearch,
                    onSearchChange: setMenuSearch,
                    searchPlaceholder: t('searchMenuPlaceholder'),
                    onlySelected: menuOnlySelected,
                    onToggleOnlySelected: () => setMenuOnlySelected((v) => !v),
                    selectedCount: menuSelectedCount,
                    treeData: filteredMenuTree,
                    onExpand: (keys) => setMenuExpandedKeys(keys),
                    onCheckAll: () => setMenuCheckedKeys(collectAllPermKeys(menuTreeData).map(String)),
                    onClearAll: () => {
                      setMenuCheckedKeys([]);
                      setMenuHalfCheckedKeys([]);
                    },
                  })}
                  <div className="max-h-[calc(100vh-370px)] min-h-[300px] overflow-auto p-2">
                    {filteredMenuTree.length > 0 ? (
                      <Tree
                        checkable
                        blockNode
                        checkedKeys={menuCheckedKeys}
                        onCheck={(checked, info) => {
                          const next = (Array.isArray(checked) ? checked : checked.checked).map(String);
                          if (isMenuFiltered) {
                            setMenuCheckedKeys((prev) =>
                              mergeFilteredCheck(prev, next, filteredMenuTree),
                            );
                          } else {
                            setMenuCheckedKeys(next);
                          }
                          setMenuHalfCheckedKeys((info.halfCheckedKeys ?? []).map(String));
                        }}
                        expandedKeys={effectiveMenuExpandedKeys}
                        onExpand={(keys) => setMenuExpandedKeys(keys as React.Key[])}
                        treeData={filteredMenuTree}
                      />
                    ) : (
                      <Empty
                        image={Empty.PRESENTED_IMAGE_SIMPLE}
                        description={menuTreeLoading ? '' : t('menuIdsPlaceholder')}
                        className="my-10"
                      />
                    )}
                  </div>
                </div>
              </Spin>
            ),
          },
          {
            key: 'apis',
            label: (
              <span className="inline-flex items-center gap-1.5">
                <ApiOutlined />
                <span>{t('apiIds')}</span>
                <span className="rounded-full bg-slate-200/80 px-1.5 text-[11px] leading-4 text-slate-600 dark:bg-slate-700/70 dark:text-slate-300">
                  {apiSelectedCount}/{apiLeafKeys.length}
                </span>
              </span>
            ),
            children: (
              <Spin spinning={apiTreeLoading}>
                <div className="overflow-hidden rounded-lg border border-slate-200 bg-white dark:border-[#263349] dark:bg-[#111827]">
                  {renderPanelHeader({
                    search: apiSearch,
                    onSearchChange: setApiSearch,
                    searchPlaceholder: t('searchApiPlaceholder'),
                    onlySelected: apiOnlySelected,
                    onToggleOnlySelected: () => setApiOnlySelected((v) => !v),
                    selectedCount: apiSelectedCount,
                    treeData: filteredApiTree,
                    onExpand: (keys) => setApiExpandedKeys(keys),
                    onCheckAll: () => setApiCheckedKeys(collectAllPermKeys(apiTreeData).map(String)),
                    onClearAll: () => setApiCheckedKeys([]),
                  })}
                  <div className="max-h-[calc(100vh-370px)] min-h-[300px] overflow-auto p-2">
                    {filteredApiTree.length > 0 ? (
                      <Tree
                        checkable
                        blockNode
                        checkedKeys={apiCheckedKeys}
                        onCheck={(checked) => {
                          const next = (Array.isArray(checked) ? checked : checked.checked).map(String);
                          if (isApiFiltered) {
                            setApiCheckedKeys((prev) =>
                              mergeFilteredCheck(prev, next, filteredApiTree),
                            );
                          } else {
                            setApiCheckedKeys(next);
                          }
                        }}
                        expandedKeys={effectiveApiExpandedKeys}
                        onExpand={(keys) => setApiExpandedKeys(keys as React.Key[])}
                        treeData={filteredApiTree}
                        titleRender={renderApiTitle}
                      />
                    ) : (
                      <Empty
                        image={Empty.PRESENTED_IMAGE_SIMPLE}
                        description={apiTreeLoading ? '' : t('apiIdsPlaceholder')}
                        className="my-10"
                      />
                    )}
                  </div>
                </div>
              </Spin>
            ),
          },
        ]}
      />
    </DrawerForm>
  );
};

export default PermissionDrawer;
