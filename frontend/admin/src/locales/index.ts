import {zhCN, type ZhCNResources, allNamespaces as zhCNNamespaces} from './zh-CN';
import {enUS, type EnUSResources} from './en-US';
import {zhTW} from './zh-TW';
import {jaJP} from './ja-JP';
import {koKR} from './ko-KR';
import {esES} from './es-ES';
import {frFR} from './fr-FR';
import {arSA} from './ar-SA';
import {deDE} from './de-DE';
import {ptBR} from './pt-BR';
import {ruRU} from './ru-RU';
import {viVN} from './vi-VN';
import {thTH} from './th-TH';
import {idID} from './id-ID';

// 所有命名空间列表（供 i18next ns 配置）
const allNamespaces = zhCNNamespaces;

// 资源映射（供 i18next 初始化，核心 + 扩展全部预加载）
export const resources = {
    'zh-CN': zhCN,
    'en-US': enUS,
    'zh-TW': zhTW,
    'ja-JP': jaJP,
    'ko-KR': koKR,
    'es-ES': esES,
    'fr-FR': frFR,
    'ar-SA': arSA,
    'de-DE': deDE,
    'pt-BR': ptBR,
    'ru-RU': ruRU,
    'vi-VN': viVN,
    'th-TH': thTH,
    'id-ID': idID,
} as const;

// 支持的语言（单一事实源：i18n supportedLngs、语言切换器、antd/ProComponents 语言包、
// 偏好设置类型都从这里派生；新增语言只需补一份 locales/<code>/ 目录并在此登记）
// 语言码与后端语言字典种子 pkg/constants/default_data.go DefaultLanguages 对齐。
export const supportedLocales = [
    'zh-CN',
    'en-US',
    'zh-TW',
    'ja-JP',
    'ko-KR',
    'es-ES',
    'fr-FR',
    'ar-SA',
    'de-DE',
    'pt-BR',
    'ru-RU',
    'vi-VN',
    'th-TH',
    'id-ID',
] as const;
export type SupportedLocale = typeof supportedLocales[number];

// 语言菜单展示元数据：母语名不随界面语言变化，dir 标记 RTL 语言
export const localeOptions: ReadonlyArray<{
    value: SupportedLocale;
    label: string;
    flag?: string;
    dir?: 'ltr' | 'rtl';
}> = [
    {value: 'zh-CN', label: '简体中文', flag: '🇨🇳'},
    {value: 'en-US', label: 'English', flag: '🇺🇸'},
    {value: 'zh-TW', label: '繁體中文'},
    {value: 'ja-JP', label: '日本語', flag: '🇯🇵'},
    {value: 'ko-KR', label: '한국어', flag: '🇰🇷'},
    {value: 'es-ES', label: 'Español', flag: '🇪🇸'},
    {value: 'fr-FR', label: 'Français', flag: '🇫🇷'},
    {value: 'ar-SA', label: 'العربية', flag: '🇸🇦', dir: 'rtl'},
    {value: 'de-DE', label: 'Deutsch', flag: '🇩🇪'},
    {value: 'pt-BR', label: 'Português', flag: '🇧🇷'},
    {value: 'ru-RU', label: 'Русский', flag: '🇷🇺'},
    {value: 'vi-VN', label: 'Tiếng Việt', flag: '🇻🇳'},
    {value: 'th-TH', label: 'ไทย', flag: '🇹🇭'},
    {value: 'id-ID', label: 'Bahasa Indonesia', flag: '🇮🇩'},
];

// 语言原生名（语言切换菜单/登录页切换按钮用；原生名不随界面语言变化）
export const localeNativeNames: Record<SupportedLocale, string> = {
    'zh-CN': '简体中文',
    'en-US': 'English',
    'zh-TW': '繁體中文',
    'ja-JP': '日本語',
    'ko-KR': '한국어',
    'es-ES': 'Español',
    'fr-FR': 'Français',
    'ar-SA': 'العربية',
    'de-DE': 'Deutsch',
    'pt-BR': 'Português',
    'ru-RU': 'Русский',
    'vi-VN': 'Tiếng Việt',
    'th-TH': 'ไทย',
    'id-ID': 'Bahasa Indonesia',
};

// 语言切换项的旗帜图标。旗帜只给无争议的项：繁体中文配任何一面旗帜都有政治含义，
// 不配（菜单里仅少一个图标，不影响辨识）。
export const localeFlags: Partial<Record<SupportedLocale, string>> = {
    'zh-CN': '🇨🇳',
    'en-US': '🇺🇸',
    'ja-JP': '🇯🇵',
    'ko-KR': '🇰🇷',
    'es-ES': '🇪🇸',
    'fr-FR': '🇫🇷',
    'ar-SA': '🇸🇦',
    'de-DE': '🇩🇪',
    'pt-BR': '🇧🇷',
    'ru-RU': '🇷🇺',
    'vi-VN': '🇻🇳',
    'th-TH': '🇹🇭',
    'id-ID': '🇮🇩',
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
