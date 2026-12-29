import { useState, useEffect, useMemo, useCallback, useRef } from 'react';
import { Tree, Select, Input, Button, App, theme } from 'antd';
import {
  ExpandOutlined,
  ShrinkOutlined,
  CloseCircleOutlined,
  FolderOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { useTranslation } from 'react-i18next';

import { PaginationQuery } from '@/core';
import { fetchListOrgUnits } from '@/api/hooks/org-unit';
import { fetchListTenants } from '@/api/hooks/tenant';
import { useUserStore } from '@/stores/user';

interface OrgListProps {
  currentOrgUnitId: string | undefined;
  currentTenantId: string | undefined;
  onTenantSelect: (tenantId: string | undefined) => void;
  onOrgSelect: (orgUnitId: string | undefined) => void;
  /** 外部选中态（组织架构页复用，issue #5）：传入后组件不触碰用户页 store
      的 currentOrgUnitId，选中以本键回显、完整节点经 onOrgSelectNode 上抛 */
  externalSelectedKey?: React.Key | undefined;
  onOrgSelectNode?: (node: OrgTreeItem | null) => void;
}

interface OrgTreeItem {
  key: React.Key;
  id: string;
  title: string;
  children?: OrgTreeItem[];
}

/**
 * 左侧组织树列表
 * 包含租户选择器（非租户用户可见）、搜索、树操作
 */
const OrgList: React.FC<OrgListProps> = ({
  currentOrgUnitId,
  currentTenantId,
  onTenantSelect,
  onOrgSelect,
  externalSelectedKey,
  onOrgSelectNode,
}) => {
  const { t } = useTranslation('user');
  const { message } = App.useApp();
  const isTenantUser = useUserStore((s) => s.isTenantUser());

  // 租户下拉
  const [tenantOptions, setTenantOptions] = useState<{ label: string; value: string }[]>([]);

  // 组织树
  const [treeData, setTreeData] = useState<OrgTreeItem[]>([]);
  // 左栏三段式回显（issue #4）：当前选择 → 搜索框 → 机构树
  const [selectedTitle, setSelectedTitle] = useState<string>('');
  const [expandedKeys, setExpandedKeys] = useState<React.Key[]>([]);
  const [selectedKeys, setSelectedKeys] = useState<React.Key[]>([]);
  const [searchValue, setSearchValue] = useState('');
  const [autoExpandParent, setAutoExpandParent] = useState(true);

  // 用 ref 持有 t/message/treeData，避免把它们放进 effect 依赖：
  // - t 来自 useTranslation，切换语言时会变化，会导致组织树被重新拉取并重置展开/选中状态；
  // - treeData 进入搜索 effect 依赖会导致每次重拉都清空用户手动展开的节点。
  const tRef = useRef(t);
  const messageRef = useRef(message);
  const treeDataRef = useRef(treeData);
  useEffect(() => {
    tRef.current = t;
    messageRef.current = message;
    treeDataRef.current = treeData;
  }, [t, message, treeData]);

  // 获取有效租户 ID
  const effectiveTenantId = useMemo(() => {
    if (isTenantUser) {
      const userStore = useUserStore.getState();
      return userStore.tenantId ?? '0';
    }
    return currentTenantId ?? '0';
  }, [isTenantUser, currentTenantId]);

  // 加载租户列表（非租户用户）
  useEffect(() => {
    if (!isTenantUser) {
      fetchListTenants(new PaginationQuery({ formValues: { status: 'ON' } }))
        .then((res) => {
          const opts = (res.items || []).map((item: { name?: string; code?: string; id?: string | number }) => ({
            label: item.name ?? item.code ?? String(item.id ?? ''),
            value: String(item.id ?? ''),
          }));
          setTenantOptions(opts);
        })
        .catch((error: unknown) => {
          console.error('fetch tenants failed:', error);
          setTenantOptions([]);
        });
    }
  }, [isTenantUser]);

  // 加载组织树（API 已返回树形结构，与 PermissionGroupList 一致）
  const fetchOrgUnits = useCallback(async () => {
    try {
      const res = await fetchListOrgUnits(
        new PaginationQuery({
          formValues: {
            ...(effectiveTenantId ? { tenant_id: effectiveTenantId } : {}),
            status: 'ON',
          },
        }),
      );
      const items = (res.items || []) as Array<{ id?: string; name?: string; children?: unknown[] }>;
      // API 已返回树形结构，只需清理空 children
      cleanEmptyChildren(items);
      const tree = mapToAntTree(items);
      setTreeData(tree);
      // 默认折叠全部节点，与 Vue 版一致
    } catch (error: unknown) {
      console.error('fetch org units failed:', error);
      messageRef.current.error((error instanceof Error ? error.message : '') || tRef.current('fetchFailed'));
      setTreeData([]);
    }
  }, [effectiveTenantId]);

  useEffect(() => {
    const timer = setTimeout(() => {
      void fetchOrgUnits();
    }, 0);
    return () => clearTimeout(timer);
  }, [fetchOrgUnits]);

  // 租户切换
  const handleTenantChanged = (value: string | undefined) => {
    onTenantSelect(value);
    // 清除选中
    setSelectedKeys([]);
    onOrgSelect(undefined);
    // 清空搜索词：搜索 effect 现在只依赖 [searchValue]，
    // 若不清空，切换租户后 treeData 变成新 key 集合，但 expandedKeys 仍指向旧树
    // 的 key（在新树里不存在），导致展开态错乱。
    setSearchValue('');
  };

  // 选中组织节点
  const handleSelect = (keys: React.Key[], info: { node?: OrgTreeItem }) => {
    setSelectedKeys(keys);
    if (keys.length > 0) {
      const node = info.node;
      setSelectedTitle(String(node?.title ?? ''));
      if (externalSelectedKey !== undefined) {
        onOrgSelectNode?.(node ?? null);
      } else {
        onOrgSelect(node?.id);
      }
    } else {
      setSelectedTitle('');
      if (externalSelectedKey !== undefined) {
        onOrgSelectNode?.(null);
      } else {
        onOrgSelect(undefined);
      }
    }
  };

  // 同步 selectedKeys 与 currentOrgUnitId（树数据加载后重建选中状态）
  useEffect(() => {
    const timer = setTimeout(() => {
      if (currentOrgUnitId == null) {
        setSelectedKeys([]);
        return;
      }
      if (treeData.length === 0) return;
      const findKeyByOrgId = (nodes: OrgTreeItem[]): React.Key | null => {
        for (const node of nodes) {
          if (node.id === currentOrgUnitId) return node.key;
          if (node.children?.length) {
            const found = findKeyByOrgId(node.children);
            if (found) return found;
          }
        }
        return null;
      };
      const key = findKeyByOrgId(treeData);
      if (key) {
        setSelectedKeys([key]);
      }
    }, 0);
    return () => clearTimeout(timer);
  }, [currentOrgUnitId, treeData]);

  // 搜索自动展开：只依赖 searchValue，treeData 经 ref 读取。
  // 避免把 treeData 放入依赖导致每次重拉（租户/语言切换）都清空用户手动展开的节点。
  useEffect(() => {
    const timer = setTimeout(() => {
      const q = searchValue.trim();
      if (!q) {
        setExpandedKeys([]);
        setAutoExpandParent(false);
        return;
      }
      const parentKeys = new Set<React.Key>();
      collectMatchParents(treeDataRef.current, q.toLowerCase(), parentKeys);
      setExpandedKeys([...parentKeys]);
      setAutoExpandParent(true);
    }, 0);
    return () => clearTimeout(timer);
  }, [searchValue]);

  // 展开全部
  const handleExpandAll = () => {
    setExpandedKeys(collectAllKeys(treeData));
    setAutoExpandParent(true);
  };

  // 折叠全部
  const handleCollapseAll = () => {
    setExpandedKeys([]);
    setAutoExpandParent(false);
  };

  // 取消选中
  const handleClearSelect = () => {
    setSelectedTitle('');
    setSelectedKeys([]);
    if (externalSelectedKey !== undefined) {
      onOrgSelectNode?.(null);
    } else {
      onOrgSelect(undefined);
    }
  };

  const { token } = theme.useToken();

  return (
    <div
      className="shadow-[0_1px_2px_rgba(0,0,0,0.05)] dark:shadow-none"
      style={{
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
        overflow: 'hidden',
        borderRadius: token.borderRadiusLG,
        border: `1px solid ${token.colorBorderSecondary}`,
        backgroundColor: token.colorBgContainer,
      }}
    >
      {/* 头部标题栏 */}
      <div
        style={{
          flex: '0 0 auto',
          padding: '12px 12px 10px',
          borderBottom: `1px solid ${token.colorBorderSecondary}`,
        }}
      >
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            marginBottom: 10,
          }}
        >
          <span
            style={{
              fontSize: 14,
              fontWeight: 600,
              color: token.colorTextHeading,
            }}
          >
            {t('searchOrg')}
          </span>
          <div style={{ display: 'flex', alignItems: 'center', gap: 2 }}>
            <Button type="text" size="small" icon={<ExpandOutlined />} onClick={handleExpandAll} title={t('expandAll')} />
            <Button type="text" size="small" icon={<ShrinkOutlined />} onClick={handleCollapseAll} title={t('collapseAll')} />
            <Button type="text" size="small" icon={<CloseCircleOutlined />} onClick={handleClearSelect} title={t('clearSelect')} />
          </div>
        </div>

        {/* 当前选择回显 */}
        <div
          className="mb-2.5 flex items-center justify-between gap-2 rounded-md border border-slate-200 bg-slate-50/70 px-2.5 py-1.5 text-xs dark:border-[#243247] dark:bg-[#0f172a]/55"
          title={selectedTitle || t('allUnits')}
        >
          <span className="shrink-0 text-slate-500 dark:text-slate-400">
            {t('currentSelection')}
          </span>
          <span
            className={
              selectedTitle
                ? 'truncate font-medium text-blue-600 dark:text-blue-300'
                : 'truncate font-medium text-slate-600 dark:text-slate-300'
            }
          >
            {selectedTitle || t('allUnits')}
          </span>
        </div>

        {/* 租户选择器（仅非租户用户可见） */}
        {!isTenantUser && (
          <Select
            showSearch
            allowClear
            style={{ width: '100%', marginBottom: 8 }}
            placeholder={t('tenantIdPlaceholder')}
            value={currentTenantId ?? undefined}
            options={tenantOptions}
            onChange={(value) => handleTenantChanged(value != null ? String(value) : undefined)}
          />
        )}

        {/* 搜索栏（撑满整行） */}
        <Input
          allowClear
          prefix={<SearchOutlined style={{ color: token.colorTextQuaternary }} />}
          style={{ width: '100%' }}
          placeholder={t('searchOrg')}
          value={searchValue}
          onChange={(e) => setSearchValue(e.target.value)}
        />
      </div>

      {/* 组织树 */}
      <div style={{ flex: 1, minHeight: 0, overflow: 'auto', padding: '4px 4px 8px' }}>
        <Tree
          blockNode
          expandedKeys={expandedKeys}
          autoExpandParent={autoExpandParent}
          selectedKeys={
            externalSelectedKey !== undefined
              ? externalSelectedKey
                ? [externalSelectedKey]
                : []
              : selectedKeys
          }
          treeData={treeData}
          onExpand={(keys) => {
            setExpandedKeys(keys);
            setAutoExpandParent(false);
          }}
          onSelect={handleSelect}
          titleRender={(nodeData: OrgTreeItem) => {
            const title = nodeData.title;
            const q = searchValue.trim();
            const highlighted = (() => {
              if (!q || !title) return title;
              const idx = title.toLowerCase().indexOf(q.toLowerCase());
              if (idx === -1) return title;
              return (
                <span>
                  {title.substring(0, idx)}
                  <span style={{ color: 'var(--gowind-primary-text)', fontWeight: 600 }}>
                    {title.substring(idx, idx + q.length)}
                  </span>
                  {title.substring(idx + q.length)}
                </span>
              );
            })();
            // 节点图标（issue #4）：树节点视觉锚点
            return (
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, minWidth: 0 }}>
                <FolderOutlined style={{ color: token.colorTextSecondary, fontSize: 14 }} />
                {highlighted}
              </span>
            );
          }}
        />
      </div>
    </div>
  );
};

export default OrgList;

// ========== 工具函数 ==========

/**
 * 将 API 返回的树形 OrgUnit 数据映射为 antd Tree 所需的格式
 * API 已返回 children 树形结构，只需添加 key/title 并递归处理
 */
function mapToAntTree(items: Array<{ id?: string; name?: string; children?: unknown[] }>): OrgTreeItem[] {
  if (!items || items.length === 0) return [];
  return items.map((item) => {
    const node: OrgTreeItem = {
      key: item.id ?? '',
      id: item.id ?? '',
      title: item.name || '',
    };
    if (item.children && item.children.length > 0) {
      node.children = mapToAntTree(item.children as Array<{ id?: string; name?: string; children?: unknown[] }>);
    }
    return node;
  });
}

/**
 * 清理 API 返回树形数据中的空 children 数组
 */
function cleanEmptyChildren(nodes: Array<{ children?: unknown[] }>): void {
  nodes.forEach((n) => {
    if (n.children) {
      if (n.children.length === 0) {
        delete n.children;
      } else {
        cleanEmptyChildren(n.children as Array<{ children?: unknown[] }>);
      }
    }
  });
}

/**
 * 收集树所有节点 key
 */
function collectAllKeys(tree: OrgTreeItem[]): React.Key[] {
  const keys: React.Key[] = [];
  const walk = (nodes: OrgTreeItem[]) => {
    nodes.forEach((n) => {
      keys.push(n.key);
      if (n.children?.length) walk(n.children);
    });
  };
  walk(tree);
  return keys;
}

/**
 * 收集匹配搜索文字的父节点 key
 */
function collectMatchParents(tree: OrgTreeItem[], query: string, parentKeys: Set<React.Key>, parents: React.Key[] = []) {
  tree.forEach((node) => {
    const title = (node.title || '').toLowerCase();
    if (title.includes(query)) {
      parents.forEach((p) => parentKeys.add(p));
    }
    if (node.children?.length) {
      collectMatchParents(node.children, query, parentKeys, [...parents, node.key]);
    }
  });
}
