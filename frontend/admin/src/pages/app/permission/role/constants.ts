/**
 * 角色模块枚举映射常量
 */

type TFn = (key: string, options?: Record<string, unknown>) => string;

// ========== 角色状态（与菜单模块一致：ON/OFF） ==========

export const STATUS_COLORS: Record<string, string> = {
  ON: 'success',
  OFF: 'error',
};

export function getStatusMap(t: TFn) {
  return {
    ON: { text: t('statusMap.ON'), color: STATUS_COLORS.ON },
    OFF: { text: t('statusMap.OFF'), color: STATUS_COLORS.OFF },
  };
}

export function getStatusOptions(t: TFn) {
  return [
    { label: t('statusMap.ON'), value: 'ON' },
    { label: t('statusMap.OFF'), value: 'OFF' },
  ];
}

// ========== 权限树构建 ==========

interface TreeNode {
  key: number | string;
  title: string;
  children?: TreeNode[];
}

/**
 * 根据权限组和权限列表构建权限树。
 * 权限组 API 返回嵌套结构（children 含子组），需递归处理。
 * 每个组节点下附加匹配的权限（通过 groupId 关联）。
 * 权限 ID 已是 uint64 字符串，叶子 key 直接用字符串 ID。
 */
export type PermissionGroupNode = { id?: number | string; title?: string; name?: string; code?: string; children?: PermissionGroupNode[] };
export type PermissionItem = {
  id?: number | string;
  title?: string;
  name?: string;
  code?: string;
  groupId?: number | string;
};

export function buildPermissionTree(
  groups: PermissionGroupNode[],
  permissions: PermissionItem[],
): TreeNode[] {
  if (!groups || groups.length === 0) return [];

  return groups.map((group) => {
    // 子权限组（递归）
    const subGroups = buildPermissionTree(group.children || [], permissions);
    // 匹配的权限
    const matchedPerms = (permissions || [])
      .filter((p) => String(p.groupId) === String(group.id))
      .map((p) => ({
        key: String(p.id),
        title: p.title || p.name || p.code || String(p.id),
      }));

    const children = [...subGroups, ...matchedPerms];
    return {
      key: `g_${group.id}`,
      title: group.title || group.name || group.code || String(group.id),
      children: children.length > 0 ? children : undefined,
    };
  });
}

/**
 * 从权限树勾选值中提取所有权限 ID（过滤掉权限组 g_xxx 等非 ID key）
 */
export function filterIds(values: unknown[]): string[] {
  if (!Array.isArray(values)) return [];
  return values
    .flat(Infinity)
    .filter((v): v is string => typeof v === 'string' && v !== '' && !v.startsWith('g_'));
}

/**
 * 递归收集树中所有「叶子节点」（无 children）的 key。
 * 用于提交勾选值时剥离父节点 key：
 * 这些 Tree 默认开启父子联动，勾选某父节点下全部子节点时父节点会被自动勾选，
 * 其 key（权限组/父菜单的 ID）会混入 checkedKeys。若直接 filterIds 提交，
 * 组/父菜单 ID 会被后端当作权限/菜单 ID 处理，可能造成越权绑定。
 * 这里用叶子集合对 checkedKeys 求交集，只保留真正的叶子 ID。
 */
export function extractLeafIds(checkedKeys: unknown[], treeData: TreeNode[]): string[] {
  if (!Array.isArray(checkedKeys) || !Array.isArray(treeData)) return [];
  const leafIds = new Set<string | number>();
  const collect = (nodes: TreeNode[]) => {
    for (const node of nodes) {
      if (node.children && node.children.length > 0) {
        collect(node.children);
      } else {
        leafIds.add(node.key);
      }
    }
  };
  collect(treeData);
  // 只返回权限 ID key，过滤权限组 key（g_xxx）
  return checkedKeys
    .flat(Infinity)
    .filter((v): v is string => typeof v === 'string' && leafIds.has(v) && !v.startsWith('g_'));
}

// ========== 权限继承（父子角色） ==========

/**
 * 按父角色权限上限集（cap）过滤权限树数据源——在 buildPermissionTree 之前调用。
 * 只保留 cap 内的权限点，以及（递归）仍含至少一个保留权限点的权限组。
 * cap 为 null/undefined/空数组表示无父角色（根角色），原样返回全量。
 */
export function filterPermissionsByCap(
  groups: PermissionGroupNode[],
  permissions: PermissionItem[],
  capIds: string[] | null | undefined,
): { groups: PermissionGroupNode[]; permissions: PermissionItem[] } {
  if (!capIds || capIds.length === 0) return { groups, permissions };
  const cap = new Set(capIds.map(String));
  const kept = (permissions || []).filter((p) => cap.has(String(p.id)));
  const filterGroups = (list: PermissionGroupNode[]): PermissionGroupNode[] =>
    (list || [])
      .map((g) => ({ ...g, children: filterGroups(g.children || []) }))
      .filter(
        (g) => (g.children?.length ?? 0) > 0 || kept.some((p) => String(p.groupId) === String(g.id)),
      );
  return { groups: filterGroups(groups), permissions: kept };
}

/**
 * 收集自身及其全部后代角色 ID（按 parentId 嵌套关系）。
 * 父角色候选下拉用它排除自身与后代，防止在前端就构造出环（后端另有兜底校验）。
 */
export function collectSelfAndDescendantIds(
  items: Array<{ id?: string | number; parentId?: string | number }>,
  selfId?: string,
): string[] {
  if (!selfId) return [];
  const byParent = new Map<string, string[]>();
  for (const it of items || []) {
    const pid = String(it.parentId || '0');
    if (!byParent.has(pid)) byParent.set(pid, []);
    byParent.get(pid)!.push(String(it.id));
  }
  const result = new Set<string>([String(selfId)]);
  const stack = [String(selfId)];
  while (stack.length > 0) {
    const cur = stack.pop()!;
    for (const child of byParent.get(cur) || []) {
      if (!result.has(child)) {
        result.add(child);
        stack.push(child);
      }
    }
  }
  return [...result];
}

/**
 * 把角色列表按 parentId 嵌套为 TreeSelect 数据（森林，缺父的孤行落为根节点），
 * 排除 excludeIds（自身及后代）。
 */
export interface RoleTreeOption {
  value: string;
  title: string;
  children?: RoleTreeOption[];
}

export function buildRoleTreeOptions(
  items: Array<{ id?: string | number; name?: string; code?: string; parentId?: string | number }>,
  excludeIds: string[],
): RoleTreeOption[] {
  const excluded = new Set(excludeIds.map(String));
  type InternalNode = RoleTreeOption & { pid: string; children?: InternalNode[] };
  const nodes = new Map<string, InternalNode>();
  for (const it of items || []) {
    const id = String(it.id);
    if (excluded.has(id)) continue;
    nodes.set(id, {
      value: id,
      title: it.name || it.code || id,
      pid: String(it.parentId || '0'),
    });
  }
  const roots: InternalNode[] = [];
  for (const node of nodes.values()) {
    const parent = node.pid !== '0' ? nodes.get(node.pid) : undefined;
    if (parent) {
      (parent.children ??= []).push(node);
    } else {
      roots.push(node);
    }
  }
  const strip = (list: InternalNode[]): RoleTreeOption[] =>
    list.map((n) => {
      const node: RoleTreeOption = { value: n.value, title: n.title };
      if (n.children && n.children.length > 0) {
        node.children = strip(n.children);
      }
      return node;
    });
  return strip(roots);
}

// ========== 数据权限范围（角色级，五档） ==========

// Tag 颜色语义与 vue-vben/vue-element 既有映射一致：
// ALL=red（全量，最高风险）/ UNIT_AND_CHILD=blue / UNIT_ONLY=orange /
// SELECTED_UNITS=purple / SELF=default。
export const DATA_SCOPE_COLORS: Record<string, string> = {
  ALL: 'red',
  UNIT_AND_CHILD: 'blue',
  UNIT_ONLY: 'orange',
  SELECTED_UNITS: 'purple',
  SELF: 'default',
};

export function getDataScopeMap(t: TFn) {
  const map: Record<string, { text: string; color: string }> = {};
  for (const k of Object.keys(DATA_SCOPE_COLORS)) {
    map[k] = { text: t(`dataScopeMap.${k}`), color: DATA_SCOPE_COLORS[k] };
  }
  return map;
}

export function getDataScopeOptions(t: TFn) {
  return Object.keys(DATA_SCOPE_COLORS).map((k) => ({
    label: t(`dataScopeMap.${k}`),
    value: k,
  }));
}

// ========== 字段权限（User 资源试点） ==========

// 可勾选字段：value 与后端 identity User proto 字段 json_name 逐字一致，
// 提交后经登录聚合写入令牌，命中字段在响应侧被裁剪。
export function getUserFieldPermissionOptions(t: TFn) {
  return [
    { value: 'email', label: t('fieldPerm.field.email') },
    { value: 'mobile', label: t('fieldPerm.field.mobile') },
    { value: 'telephone', label: t('fieldPerm.field.telephone') },
    { value: 'address', label: t('fieldPerm.field.address') },
    { value: 'region', label: t('fieldPerm.field.region') },
    { value: 'lastLoginAt', label: t('fieldPerm.field.lastLoginAt') },
    { value: 'lastLoginIp', label: t('fieldPerm.field.lastLoginIp') },
  ];
}

// ========== 组织单元树（SELECTED_UNITS 自定义授权集） ==========

interface OrgTreeNode {
  key: number | string;
  title: string;
  children?: OrgTreeNode[];
}

/**
 * 把组织单元 API 的嵌套树映射为 antd Tree 数据（key/title）。
 * 空 children 一律省略（children:[] 会渲染无效展开箭头）。
 */
type OrgUnitInput = { id?: string | number; name?: string; children?: OrgUnitInput[] };

export function buildOrgUnitTree(items: OrgUnitInput[]): OrgTreeNode[] {
  const result: OrgTreeNode[] = [];
  for (const item of items || []) {
    const node: OrgTreeNode = {
      key: String(item.id),
      title: item.name || String(item.id),
    };
    const children = buildOrgUnitTree(item.children || []);
    if (children.length > 0) {
      node.children = children;
    }
    result.push(node);
  }
  return result;
}
