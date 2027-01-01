// zh-CN imports
import zhCN_authentication from '../../messages/zh-CN/authentication.json';
import zhCN_app from '../../messages/zh-CN/app.json';
import zhCN_page from '../../messages/zh-CN/page.json';
import zhCN_navbar from '../../messages/zh-CN/navbar.json';
import zhCN_menu from '../../messages/zh-CN/menu.json';
import zhCN_enum from '../../messages/zh-CN/enum.json';
import zhCN_error from '../../messages/zh-CN/error.json';
import zhCN_component from '../../messages/zh-CN/component.json';
import zhCN_common from '../../messages/zh-CN/common.json';
import zhCN_comment from '../../messages/zh-CN/comment.json';
import zhCN_cms from '../../messages/zh-CN/cms.json';
import zhCN_ui from '../../messages/zh-CN/ui.json';
import zhCN_settings from '../../messages/zh-CN/settings.json';
import zhCN_preferences from '../../messages/zh-CN/preferences.json';
// en-US imports
import enUS_cms from '../../messages/en-US/cms.json';
import enUS_authentication from '../../messages/en-US/authentication.json';
import enUS_app from '../../messages/en-US/app.json';
import enUS_preferences from '../../messages/en-US/preferences.json';
import enUS_page from '../../messages/en-US/page.json';
import enUS_navbar from '../../messages/en-US/navbar.json';
import enUS_menu from '../../messages/en-US/menu.json';
import enUS_enum from '../../messages/en-US/enum.json';
import enUS_error from '../../messages/en-US/error.json';
import enUS_component from '../../messages/en-US/component.json';
import enUS_common from '../../messages/en-US/common.json';
import enUS_settings from '../../messages/en-US/settings.json';
import enUS_ui from '../../messages/en-US/ui.json';
import enUS_comment from '../../messages/en-US/comment.json';
// zh-TW imports
import zhTW_authentication from '../../messages/zh-TW/authentication.json';
import zhTW_app from '../../messages/zh-TW/app.json';
import zhTW_page from '../../messages/zh-TW/page.json';
import zhTW_navbar from '../../messages/zh-TW/navbar.json';
import zhTW_menu from '../../messages/zh-TW/menu.json';
import zhTW_enum from '../../messages/zh-TW/enum.json';
import zhTW_error from '../../messages/zh-TW/error.json';
import zhTW_component from '../../messages/zh-TW/component.json';
import zhTW_common from '../../messages/zh-TW/common.json';
import zhTW_comment from '../../messages/zh-TW/comment.json';
import zhTW_cms from '../../messages/zh-TW/cms.json';
import zhTW_ui from '../../messages/zh-TW/ui.json';
import zhTW_settings from '../../messages/zh-TW/settings.json';
import zhTW_preferences from '../../messages/zh-TW/preferences.json';
// ja-JP imports
import jaJP_authentication from '../../messages/ja-JP/authentication.json';
import jaJP_app from '../../messages/ja-JP/app.json';
import jaJP_page from '../../messages/ja-JP/page.json';
import jaJP_navbar from '../../messages/ja-JP/navbar.json';
import jaJP_menu from '../../messages/ja-JP/menu.json';
import jaJP_enum from '../../messages/ja-JP/enum.json';
import jaJP_error from '../../messages/ja-JP/error.json';
import jaJP_component from '../../messages/ja-JP/component.json';
import jaJP_common from '../../messages/ja-JP/common.json';
import jaJP_comment from '../../messages/ja-JP/comment.json';
import jaJP_cms from '../../messages/ja-JP/cms.json';
import jaJP_ui from '../../messages/ja-JP/ui.json';
import jaJP_settings from '../../messages/ja-JP/settings.json';
import jaJP_preferences from '../../messages/ja-JP/preferences.json';
// es-ES imports
import esES_authentication from '../../messages/es-ES/authentication.json';
import esES_app from '../../messages/es-ES/app.json';
import esES_page from '../../messages/es-ES/page.json';
import esES_navbar from '../../messages/es-ES/navbar.json';
import esES_menu from '../../messages/es-ES/menu.json';
import esES_enum from '../../messages/es-ES/enum.json';
import esES_error from '../../messages/es-ES/error.json';
import esES_component from '../../messages/es-ES/component.json';
import esES_common from '../../messages/es-ES/common.json';
import esES_comment from '../../messages/es-ES/comment.json';
import esES_cms from '../../messages/es-ES/cms.json';
import esES_ui from '../../messages/es-ES/ui.json';
import esES_settings from '../../messages/es-ES/settings.json';
import esES_preferences from '../../messages/es-ES/preferences.json';
// fr-FR imports
import frFR_authentication from '../../messages/fr-FR/authentication.json';
import frFR_app from '../../messages/fr-FR/app.json';
import frFR_page from '../../messages/fr-FR/page.json';
import frFR_navbar from '../../messages/fr-FR/navbar.json';
import frFR_menu from '../../messages/fr-FR/menu.json';
import frFR_enum from '../../messages/fr-FR/enum.json';
import frFR_error from '../../messages/fr-FR/error.json';
import frFR_component from '../../messages/fr-FR/component.json';
import frFR_common from '../../messages/fr-FR/common.json';
import frFR_comment from '../../messages/fr-FR/comment.json';
import frFR_cms from '../../messages/fr-FR/cms.json';
import frFR_ui from '../../messages/fr-FR/ui.json';
import frFR_settings from '../../messages/fr-FR/settings.json';
import frFR_preferences from '../../messages/fr-FR/preferences.json';

// 支持的语言列表（单一事实源：路由 locales、语言切换菜单、偏好设置类型都从这里派生；
// 新增语言只需补一份 messages/<code>/ 目录并在此登记）。
// 语言码与后端语言字典种子 pkg/constants/default_data.go DefaultLanguages 对齐。
export const locales = ['zh-CN', 'en-US', 'zh-TW', 'ja-JP', 'es-ES', 'fr-FR'] as const;

// 语言原生名（语言切换菜单用；原生名不随界面语言变化）
export const localeNativeNames: Record<Locale, string> = {
    'zh-CN': '简体中文',
    'en-US': 'English',
    'zh-TW': '繁體中文',
    'ja-JP': '日本語',
    'es-ES': 'Español',
    'fr-FR': 'Français',
};

export const DEFAULT_LANGUAGE = 'zh-CN';
export const DEFAULT_TIME_ZONE = 'Asia/Shanghai';

export type Locale = (typeof locales)[number];
export const defaultLocale: Locale = DEFAULT_LANGUAGE as Locale;

export function validateLocale(locale?: string): Locale {
    if (!locale || !locales.includes(locale as Locale)) {
        return defaultLocale;
    }
    return locale as Locale;
}

/**
 * 把任意语言标签（浏览器 navigator.language、内容语言码等）归并到受支持的语言。
 * 中文按文字体系分流：简体 → zh-CN，繁体（zh-Hant/zh-TW/zh-HK/zh-MO）→ zh-TW；
 * 其余语言取主语言首个命中项（ja → ja-JP，es-MX → es-ES，fr-CA → fr-FR）。
 */
export function resolveLocale(tag?: string | null): Locale {
    const normalized = (tag ?? '').trim().toLowerCase();
    if (!normalized) return defaultLocale;
    const exact = locales.find(l => l.toLowerCase() === normalized);
    if (exact) return exact;
    if (normalized === 'zh' || normalized.startsWith('zh-')) {
        const traditional = normalized.startsWith('zh-hant') || /^zh-(tw|hk|mo)\b/.test(normalized);
        return traditional ? 'zh-TW' : 'zh-CN';
    }
    const primary = normalized.split('-')[0];
    const byPrimary = locales.find(l => l.split('-')[0] === primary);
    return byPrimary ?? defaultLocale;
}

export const allMessages: Record<Locale, Record<string, Record<string, unknown>>> = {
    'zh-CN': {
        authentication: zhCN_authentication,
        app: zhCN_app,
        page: zhCN_page,
        navbar: zhCN_navbar,
        menu: zhCN_menu,
        enum: zhCN_enum,
        error: zhCN_error,
        component: zhCN_component,
        common: zhCN_common,
        comment: zhCN_comment,
        cms: zhCN_cms,
        ui: zhCN_ui,
        settings: zhCN_settings,
        preferences: zhCN_preferences,
    },
    'en-US': {
        cms: enUS_cms,
        authentication: enUS_authentication,
        app: enUS_app,
        preferences: enUS_preferences,
        page: enUS_page,
        navbar: enUS_navbar,
        menu: enUS_menu,
        enum: enUS_enum,
        error: enUS_error,
        component: enUS_component,
        common: enUS_common,
        settings: enUS_settings,
        ui: enUS_ui,
        comment: enUS_comment,
    },
    'zh-TW': {
        authentication: zhTW_authentication,
        app: zhTW_app,
        page: zhTW_page,
        navbar: zhTW_navbar,
        menu: zhTW_menu,
        enum: zhTW_enum,
        error: zhTW_error,
        component: zhTW_component,
        common: zhTW_common,
        comment: zhTW_comment,
        cms: zhTW_cms,
        ui: zhTW_ui,
        settings: zhTW_settings,
        preferences: zhTW_preferences,
    },
    'ja-JP': {
        authentication: jaJP_authentication,
        app: jaJP_app,
        page: jaJP_page,
        navbar: jaJP_navbar,
        menu: jaJP_menu,
        enum: jaJP_enum,
        error: jaJP_error,
        component: jaJP_component,
        common: jaJP_common,
        comment: jaJP_comment,
        cms: jaJP_cms,
        ui: jaJP_ui,
        settings: jaJP_settings,
        preferences: jaJP_preferences,
    },
    'es-ES': {
        authentication: esES_authentication,
        app: esES_app,
        page: esES_page,
        navbar: esES_navbar,
        menu: esES_menu,
        enum: esES_enum,
        error: esES_error,
        component: esES_component,
        common: esES_common,
        comment: esES_comment,
        cms: esES_cms,
        ui: esES_ui,
        settings: esES_settings,
        preferences: esES_preferences,
    },
    'fr-FR': {
        authentication: frFR_authentication,
        app: frFR_app,
        page: frFR_page,
        navbar: frFR_navbar,
        menu: frFR_menu,
        enum: frFR_enum,
        error: frFR_error,
        component: frFR_component,
        common: frFR_common,
        comment: frFR_comment,
        cms: frFR_cms,
        ui: frFR_ui,
        settings: frFR_settings,
        preferences: frFR_preferences,
    }
};
