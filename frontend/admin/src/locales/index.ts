import {zhCN, type ZhCNResources, allNamespaces as zhCNNamespaces} from './zh-CN';
import {enUS, type EnUSResources} from './en-US';
import {zhTW} from './zh-TW';
import {jaJP} from './ja-JP';
import {esES} from './es-ES';
import {frFR} from './fr-FR';

// 所有命名空间列表（供 i18next ns 配置）
const allNamespaces = zhCNNamespaces;

// 资源映射（供 i18next 初始化，核心 + 扩展全部预加载）
export const resources = {
    'zh-CN': zhCN,
    'en-US': enUS,
    'zh-TW': zhTW,
    'ja-JP': jaJP,
    'es-ES': esES,
    'fr-FR': frFR,
} as const;

// 支持的语言（单一事实源：i18n supportedLngs、语言切换器、antd/ProComponents 语言包、
// 偏好设置类型都从这里派生；新增语言只需补一份 locales/<code>/ 目录并在此登记）
// 语言码与后端语言字典种子 pkg/constants/default_data.go DefaultLanguages 对齐。
export const supportedLocales = ['zh-CN', 'en-US', 'zh-TW', 'ja-JP', 'es-ES', 'fr-FR'] as const;
export type SupportedLocale = typeof supportedLocales[number];

// 语言原生名（语言切换菜单/登录页切换按钮用；原生名不随界面语言变化）
export const localeNativeNames: Record<SupportedLocale, string> = {
    'zh-CN': '简体中文',
    'en-US': 'English',
    'zh-TW': '繁體中文',
    'ja-JP': '日本語',
    'es-ES': 'Español',
    'fr-FR': 'Français',
};

// 语言切换项的旗帜图标。旗帜只给无争议的项：繁体中文配任何一面旗帜都有政治含义，
// 不配（菜单里仅少一个图标，不影响辨识）。
export const localeFlags: Partial<Record<SupportedLocale, string>> = {
    'zh-CN': '🇨🇳',
    'en-US': '🇺🇸',
    'ja-JP': '🇯🇵',
    'es-ES': '🇪🇸',
    'fr-FR': '🇫🇷',
};

// 核心资源类型联合（用于 t() 类型推导）
export type CoreResources = ZhCNResources | EnUSResources;
export type CoreNamespace = keyof CoreResources;
export type CoreKey<N extends CoreNamespace> = keyof CoreResources[N];

// 类型安全 t() 函数（仅核心命名空间）
export type CoreTFunction = <N extends CoreNamespace>(
    namespace: N,
    key: CoreKey<N>,
    params?: Record<string, unknown>
) => string;

// 导出命名空间列表供 i18n 初始化使用
export {allNamespaces};
