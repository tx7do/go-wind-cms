import { useRef, useState, useEffect } from 'react';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  DrawerForm,
  ProFormText,
  ProFormRadio,
} from '@ant-design/pro-components';
import { App, TreeSelect, Form, Tree, Spin, Button, Space } from 'antd';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import {
  NodeExpandOutlined,
  NodeCollapseOutlined,
  CheckSquareOutlined,
  BorderOutlined,
} from '@ant-design/icons';

import { PaginationQuery } from '@/core';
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

  // 分组下拉数据
  const [groupTreeData, setGroupTreeData] = useState<ReturnType<typeof buildTreeSelectData>>([]);

  // 菜单树数据 + 勾选 + 展开（key/id 已是 uint64 字符串）
  const [menuTreeData, setMenuTreeData] = useState<PermTreeNode[]>([]);
  const [menuCheckedKeys, setMenuCheckedKeys] = useState<string[]>([]);
  const [menuHalfCheckedKeys, setMenuHalfCheckedKeys] = useState<string[]>([]);
  const [menuExpandedKeys, setMenuExpandedKeys] = useState<React.Key[]>([]);
  const [menuTreeLoading, setMenuTreeLoading] = useState(false);

  // API 树数据 + 勾选 + 展开
  const [apiTreeData, setApiTreeData] = useState<PermTreeNode[]>([]);
  const [apiCheckedKeys, setApiCheckedKeys] = useState<string[]>([]);
  const [apiExpandedKeys, setApiExpandedKeys] = useState<React.Key[]>([]);
  const [apiTreeLoading, setApiTreeLoading] = useState(false);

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
          const tree = buildMenuTree(res?.items);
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

  // 打开时清空上次会话遗留的勾选态，编辑模式再回填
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
    }, 0);
    return () => clearTimeout(timer);
  }, [open, mode, data, groupId]);

  const collectAllKeys = collectAllPermKeys;
  const collectAllNodeKeys = collectAllPermKeys;

  // 树工具栏渲染
  const renderTreeToolbar = (
    treeData: PermTreeNode[],
    _expandedKeys: React.Key[],
    _checkedKeys: React.Key[],
    onExpand: (keys: React.Key[]) => void,
    onCheck: (keys: React.Key[]) => void,
  ) => (
    <Space size={4} style={{ marginBottom: 4 }}>
      <Button
        type="link"
        size="small"
        icon={<NodeExpandOutlined />}
        onClick={() => onExpand(collectAllKeys(treeData))}
        style={{ padding: '0 4px', fontSize: 12 }}
      >
        {t('treeExpandAll')}
      </Button>
      <Button
        type="link"
        size="small"
        icon={<NodeCollapseOutlined />}
        onClick={() => onExpand([])}
        style={{ padding: '0 4px', fontSize: 12 }}
      >
        {t('treeCollapseAll')}
      </Button>
      <Button
        type="link"
        size="small"
        icon={<CheckSquareOutlined />}
        onClick={() => onCheck(collectAllNodeKeys(treeData))}
        style={{ padding: '0 4px', fontSize: 12 }}
      >
        {t('selectAll')}
      </Button>
      <Button
        type="link"
        size="small"
        icon={<BorderOutlined />}
        onClick={() => onCheck([])}
        style={{ padding: '0 4px', fontSize: 12 }}
      >
        {t('deselectAll')}
      </Button>
    </Space>
  );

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
      drawerProps={{ destroyOnHidden: true, onClose: guardClose, size: 700 }}
      layout="horizontal"
      labelCol={{ flex: '0 0 120px' }}
      wrapperCol={{ flex: 'auto' }}
    >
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

      {/* 关联菜单 - Tree（勾选） */}
      <div style={{ marginBottom: 24 }}>
        <label style={{ display: 'block', marginBottom: 8, color: 'var(--ant-color-text)' }}>
          {t('menuIds')}
        </label>
        <Spin spinning={menuTreeLoading}>
          {menuTreeData.length > 0 ? (
            <>
              {renderTreeToolbar(
                menuTreeData,
                menuExpandedKeys,
                menuCheckedKeys,
                (keys) => setMenuExpandedKeys(keys),
                (keys) => {
                  setMenuCheckedKeys(keys as string[]);
                  // 工具栏全选/清空不走 Tree.onCheck：全选时勾选集已覆盖全部父节点，
                  // 清空时则必须把残留半选一并归零，否则清空后保存仍会带出旧目录绑定
                  setMenuHalfCheckedKeys([]);
                },
              )}
              <Tree
                checkable
                checkedKeys={menuCheckedKeys}
                onCheck={(checked, info) => {
                  setMenuCheckedKeys(checked as string[]);
                  setMenuHalfCheckedKeys((info.halfCheckedKeys ?? []) as string[]);
                }}
                expandedKeys={menuExpandedKeys}
                onExpand={(keys) => setMenuExpandedKeys(keys as React.Key[])}
                treeData={menuTreeData}
                style={{
                  maxHeight: 300,
                  overflow: 'auto',
                  border: '1px solid var(--ant-color-border)',
                  borderRadius: 6,
                  padding: 8,
                }}
              />
            </>
          ) : (
            <div
              style={{
                color: 'var(--ant-color-text-quaternary)',
                padding: 16,
                textAlign: 'center',
                border: '1px dashed var(--ant-color-border)',
                borderRadius: 6,
              }}
            >
              {menuTreeLoading ? '' : t('menuIdsPlaceholder')}
            </div>
          )}
        </Spin>
      </div>

      {/* 关联API - Tree（勾选） */}
      <div style={{ marginBottom: 24 }}>
        <label style={{ display: 'block', marginBottom: 8, color: 'var(--ant-color-text)' }}>
          {t('apiIds')}
        </label>
        <Spin spinning={apiTreeLoading}>
          {apiTreeData.length > 0 ? (
            <>
              {renderTreeToolbar(
                apiTreeData,
                apiExpandedKeys,
                apiCheckedKeys,
                (keys) => setApiExpandedKeys(keys),
                (keys) => setApiCheckedKeys(keys as string[]),
              )}
              <Tree
                checkable
                checkedKeys={apiCheckedKeys}
                onCheck={(checked) => {
                  setApiCheckedKeys(checked as string[]);
                }}
                expandedKeys={apiExpandedKeys}
                onExpand={(keys) => setApiExpandedKeys(keys as React.Key[])}
                treeData={apiTreeData}
                style={{
                  maxHeight: 300,
                  overflow: 'auto',
                  border: '1px solid var(--ant-color-border)',
                  borderRadius: 6,
                  padding: 8,
                }}
              />
            </>
          ) : (
            <div
              style={{
                color: 'var(--ant-color-text-quaternary)',
                padding: 16,
                textAlign: 'center',
                border: '1px dashed var(--ant-color-border)',
                borderRadius: 6,
              }}
            >
              {apiTreeLoading ? '' : t('apiIdsPlaceholder')}
            </div>
          )}
        </Spin>
      </div>
    </DrawerForm>
  );
};

export default PermissionDrawer;
