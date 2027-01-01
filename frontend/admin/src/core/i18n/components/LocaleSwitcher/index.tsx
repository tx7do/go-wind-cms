import { Select } from 'antd';
import { useLocaleSync } from '@/core/i18n';
import { supportedLocales, localeNativeNames, localeFlags } from '@/locales';
import { usePreferencesStore } from '@/core/preferences';

export const LocaleSwitcher = () => {
  const { changeLocale } = useLocaleSync();

  return (
    <Select
      size="small"
      value={usePreferencesStore((s) => s.preferences.app.locale)}
      options={supportedLocales.map((lng) => ({
        label: `${localeFlags[lng] ? `${localeFlags[lng]} ` : ''}${localeNativeNames[lng]}`,
        value: lng,
      }))}
      onChange={(value) => changeLocale(value)}
    />
  );
};
