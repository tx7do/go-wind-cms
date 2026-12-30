import SplitPane from '@/components/common/SplitPane';
import { useState } from 'react';

import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import NavigationItemList from './NavigationItemList';
import NavigationList from './NavigationList';

/**
 * 导航管理页面
 * 使用 Splitter 实现左右分栏布局：左侧导航列表，右侧导航项列表
 */
const NavigationManagement = () => {
  const [currentNavigationId, setCurrentNavigationId] = useState<number | null>(
    null,
  );
  const [currentNavigationName, setCurrentNavigationName] = useState<string>('');

  const handleSelect = (id: number, name?: string) => {
    setCurrentNavigationId(id);
    setCurrentNavigationName(name ?? '');
  };

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <SplitPane>
        <SplitPane.Panel
          collapsible
          defaultSize="42%"
          min="28%"
          max="70%"
          style={{ display: 'flex', flexDirection: 'column', minHeight: 0 }}
        >
          <NavigationList
            currentNavigationId={currentNavigationId}
            onNavigationSelect={handleSelect}
          />
        </SplitPane.Panel>
        <SplitPane.Panel
          style={{ display: 'flex', flexDirection: 'column', minHeight: 0 }}
        >
          <NavigationItemList
            navigationId={currentNavigationId}
            navigationName={currentNavigationName}
          />
        </SplitPane.Panel>
      </SplitPane>
    </ContentContainer>
  );
};

export default NavigationManagement;
