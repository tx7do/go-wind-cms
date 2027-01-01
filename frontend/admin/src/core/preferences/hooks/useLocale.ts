import {useCallback, useMemo} from 'react';

import zhCN from 'antd/locale/zh_CN';
import enUS from 'antd/locale/en_US';
import zhTW from 'antd/locale/zh_TW';
import jaJP from 'antd/locale/ja_JP';
import koKR from 'antd/locale/ko_KR';
import esES from 'antd/locale/es_ES';
import frFR from 'antd/locale/fr_FR';
import arEG from 'antd/locale/ar_EG';
import deDE from 'antd/locale/de_DE';
import ptBR from 'antd/locale/pt_BR';
import ruRU from 'antd/locale/ru_RU';
import viVN from 'antd/locale/vi_VN';
import thTH from 'antd/locale/th_TH';
import idID from 'antd/locale/id_ID';
import type {Locale} from 'antd/es/locale';

import {usePreferences} from './usePreferences';
import type {SupportedLanguagesType} from '../types/layout';
import {localeNativeNames, supportedLocales as localeCodes} from '@/locales';

/**
 * Ant Design 语言包映射
 */
const antdLocales: Record<SupportedLanguagesType, Locale> = {
    'zh-CN': zhCN,
    'en-US': enUS,
    'zh-TW': zhTW,
    'ja-JP': jaJP,
    'ko-KR': koKR,
    'es-ES': esES,
    'fr-FR': frFR,
    'ar-SA': arEG,
    'de-DE': deDE,
    'pt-BR': ptBR,
    'ru-RU': ruRU,
    'vi-VN': viVN,
    'th-TH': thTH,
    'id-ID': idID,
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

    // 获取语言显示名称（母语名不随界面语言变化）
    const getLocaleName = useCallback((lang: SupportedLanguagesType): string => {
        return localeNativeNames[lang] ?? lang;
    }, []);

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
