import SplitPane from '@/components/common/SplitPane';
import { useState } from 'react';

import ContentContainer from '@/layouts/components/PageContainer/ContentContainer';
import DictTypeList from './DictTypeList';
import DictEntryList from './DictEntryList';

/**
 * 字典管理页面
 * 使用 Splitter 实现左右分栏布局：左侧字典类型，右侧字典条目
 */
const DictManagement = () => {
  const [selectedType, setSelectedType] = useState<{
    id?: string;
    typeName?: string;
    [key: string]: unknown;
  } | null>(null);

  return (
    <ContentContainer heightMode="fixed" padding="16px" bottomMargin={0}>
      <SplitPane>
        <SplitPane.Panel collapsible defaultSize="45%" min="25%" max="75%" style={{ display: 'flex', flexDirection: 'column' }}>
          <DictTypeList
            currentTypeId={selectedType?.id ?? null}
            onTypeSelect={setSelectedType}
          />
        </SplitPane.Panel>
        <SplitPane.Panel style={{ display: 'flex', flexDirection: 'column' }}>
          <DictEntryList typeId={selectedType?.id ?? null} typeInfo={selectedType} />
        </SplitPane.Panel>
      </SplitPane>
    </ContentContainer>
  );
};

export default DictManagement;
