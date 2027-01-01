import { useCallback, useEffect, useRef } from 'react';

import { useI18n } from './useI18n';
import { usePreferencesStore } from '@/core/preferences';
import { useDirectionStore } from '@/stores/direction';
import { localeOptions, type SupportedLocale } from '@/locales';

export const useLocaleSync = () => {
  const { i18n } = useI18n();
  // 使用稳定的选择器，避免每次渲染创建新对象
  const locale = usePreferencesStore((state) => state.preferences.app.locale);
  const setPreferences = usePreferencesStore((state) => state.setPreferences);
  const setDirection = useDirectionStore((state) => state.setDirection);

  // 标记是否已初始化
  const initialized = useRef(false);

  // preferences 变更 → 切换 i18n 语言 & 同步 <html lang/dir>
  useEffect(() => {
    if (locale && i18n.language !== locale) {
      i18n.changeLanguage(locale).catch((error) => {
        console.error('Failed to switch language:', error);
      });
    }
    if (locale) {
      document.documentElement.lang = locale;
      const matched = localeOptions.find((item) => item.value === locale);
      if (matched?.dir === 'rtl') {
        setDirection('rtl');
      } else if (matched) {
        setDirection('ltr');
      }
    }
  }, [locale, i18n, setDirection]);

  // i18n 初始化后，只在第一次反向同步到 store
  useEffect(() => {
    if (i18n.isInitialized && !locale && !initialized.current) {
      initialized.current = true;
      const detected = i18n.language as SupportedLocale;
      setPreferences({ app: { locale: detected } });
    }
  }, [i18n.isInitialized, i18n.language, locale, setPreferences]);

  // 便捷切换方法
  const changeLocale = useCallback(
    (newLocale: SupportedLocale) => {
      setPreferences({ app: { locale: newLocale } });
    },
    [setPreferences],
  );

  return { changeLocale };
};
