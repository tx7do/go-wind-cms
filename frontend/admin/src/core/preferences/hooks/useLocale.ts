import {useCallback, useMemo} from 'react';

import zhCN from 'antd/locale/zh_CN';
import enUS from 'antd/locale/en_US';
import zhTW from 'antd/locale/zh_TW';
import jaJP from 'antd/locale/ja_JP';
import esES from 'antd/locale/es_ES';
import frFR from 'antd/locale/fr_FR';
import type {Locale} from 'antd/es/locale';
import {useTranslation} from 'react-i18next';

import {usePreferences} from './usePreferences';
import type {SupportedLanguagesType} from '../types/layout';
import {supportedLocales as localeCodes} from '@/locales';

/**
 * Ant Design 语言包映射
 */
const antdLocales: Record<SupportedLanguagesType, Locale> = {
    'zh-CN': zhCN,
    'en-US': enUS,
    'zh-TW': zhTW,
    'ja-JP': jaJP,
    'es-ES': esES,
    'fr-FR': frFR,
};

/**
 * 各语言在 auth 命名空间里的名称键（值 = 语言原生名，各语言包取值一致）
 */
const localeNameKeys: Record<SupportedLanguagesType, string> = {
    'zh-CN': 'langZhCN',
    'en-US': 'langEnUS',
    'zh-TW': 'langZhTW',
    'ja-JP': 'langJaJP',
    'es-ES': 'langEsES',
    'fr-FR': 'langFrFR',
};

/**
 * 语言切换 Hook
 * 提供便捷的语言切换和管理功能，同时支持 Ant Design 国际化
 */
export function useLocale() {
    const {app, updateApp, preferences} = usePreferences();

    // 当前语言
    const locale = app.locale;

    // 是否为中文
    const isZhCN = locale === 'zh-CN';

    // 是否为英文
    const isEnUS = locale === 'en-US';

    // Ant Design 语言包
    const antdLocale = useMemo(() => {
        return antdLocales[locale];
    }, [locale]);

    // 切换语言
    const setLocale = useCallback((newLocale: SupportedLanguagesType) => {
        updateApp({locale: newLocale});

        // 可选：刷新页面以应用语言变更
        // window.location.reload();
    }, [updateApp]);

    // 切换到中文
    const setZhCN = useCallback(() => {
        setLocale('zh-CN');
    }, [setLocale]);

    // 切换到英文
    const setEnUS = useCallback(() => {
        setLocale('en-US');
    }, [setLocale]);

    // 切换到列表中的下一种语言（登录页等只有单个切换按钮的场景，循环点按即可遍历全部语言）
    const toggleLocale = useCallback(() => {
        const index = localeCodes.indexOf(locale);
        const next = localeCodes[(index + 1) % localeCodes.length] ?? localeCodes[0];
        setLocale(next);
    }, [locale, setLocale]);

    const {t} = useTranslation('auth');

    // 获取语言显示名称
    const getLocaleName = useCallback((lang: SupportedLanguagesType): string => {
        return t(localeNameKeys[lang]);
    }, [t]);

    // 当前语言的显示名称
    const localeName = getLocaleName(locale);

    // 获取所有支持的语言列表
    const supportedLocales: Array<{
        value: SupportedLanguagesType;
        label: string;
    }> = localeCodes.map((value) => ({
        value,
        label: getLocaleName(value),
    }));

    return {
        // 当前语言
        locale,
        localeName,

        // Ant Design 语言包
        antdLocale,

        // 语言判断
        isZhCN,
        isEnUS,

        // 切换方法
        setLocale,
        setZhCN,
        setEnUS,
        toggleLocale,

        // 辅助方法
        getLocaleName,
        supportedLocales,

        // 完整偏好设置（供高级使用）
        preferences,
    };
}
