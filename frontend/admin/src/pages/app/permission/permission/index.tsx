import SplitPane from '@/components/common/SplitPane';
import { useState } from 'react';

import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import PermissionGroupList from './PermissionGroupList';
import PermissionList from './PermissionList';

/**
 * 权限点管理页面
 * 使用 Splitter 实现左右分栏布局
 */
const PermissionPointManagement = () => {
  const [currentGroupId, setCurrentGroupId] = useState<string | null>(null);
  const [currentGroup, setCurrentGroup] = useState<Record<string, unknown> | null>(null);

  const handleGroupSelect = (groupId: string, group?: Record<string, unknown>) => {
    setCurrentGroupId(groupId);
    setCurrentGroup(group ?? null);
  };

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <SplitPane>
        <SplitPane.Panel collapsible defaultSize="42%" min="28%" max="58%" style={{ display: 'flex', flexDirection: 'column' }}>
          <PermissionGroupList currentGroupId={currentGroupId} onGroupSelect={handleGroupSelect} />
        </SplitPane.Panel>
        <SplitPane.Panel style={{ display: 'flex', flexDirection: 'column' }}>
          <PermissionList groupId={currentGroupId} group={currentGroup} />
        </SplitPane.Panel>
      </SplitPane>
    </ContentContainer>
  );
};

export default PermissionPointManagement;
