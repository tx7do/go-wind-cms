// zh-CN imports
import zhCN_authentication from '../../messages/zh-CN/authentication.json';
import zhCN_app from '../../messages/zh-CN/app.json';
import zhCN_page from '../../messages/zh-CN/page.json';
import zhCN_menu from '../../messages/zh-CN/menu.json';
import zhCN_common from '../../messages/zh-CN/common.json';
import zhCN_cms from '../../messages/zh-CN/cms.json';
import zhCN_comment from '../../messages/zh-CN/comment.json';
import zhCN_error from '../../messages/zh-CN/error.json';
import zhCN_ui from '../../messages/zh-CN/ui.json';
import zhCN_settings from '../../messages/zh-CN/settings.json';
// en-US imports
import enUS_authentication from '../../messages/en-US/authentication.json';
import enUS_app from '../../messages/en-US/app.json';
import enUS_page from '../../messages/en-US/page.json';
import enUS_menu from '../../messages/en-US/menu.json';
import enUS_common from '../../messages/en-US/common.json';
import enUS_cms from '../../messages/en-US/cms.json';
import enUS_comment from '../../messages/en-US/comment.json';
import enUS_error from '../../messages/en-US/error.json';
import enUS_settings from '../../messages/en-US/settings.json';
import enUS_ui from '../../messages/en-US/ui.json';
// zh-TW imports
import zhTW_authentication from '../../messages/zh-TW/authentication.json';
import zhTW_app from '../../messages/zh-TW/app.json';
import zhTW_page from '../../messages/zh-TW/page.json';
import zhTW_menu from '../../messages/zh-TW/menu.json';
import zhTW_common from '../../messages/zh-TW/common.json';
import zhTW_cms from '../../messages/zh-TW/cms.json';
import zhTW_comment from '../../messages/zh-TW/comment.json';
import zhTW_error from '../../messages/zh-TW/error.json';
import zhTW_settings from '../../messages/zh-TW/settings.json';
import zhTW_ui from '../../messages/zh-TW/ui.json';
// ja-JP imports
import jaJP_authentication from '../../messages/ja-JP/authentication.json';
import jaJP_app from '../../messages/ja-JP/app.json';
import jaJP_page from '../../messages/ja-JP/page.json';
import jaJP_menu from '../../messages/ja-JP/menu.json';
import jaJP_common from '../../messages/ja-JP/common.json';
import jaJP_cms from '../../messages/ja-JP/cms.json';
import jaJP_comment from '../../messages/ja-JP/comment.json';
import jaJP_error from '../../messages/ja-JP/error.json';
import jaJP_settings from '../../messages/ja-JP/settings.json';
import jaJP_ui from '../../messages/ja-JP/ui.json';
// es-ES imports
import esES_authentication from '../../messages/es-ES/authentication.json';
import esES_app from '../../messages/es-ES/app.json';
import esES_page from '../../messages/es-ES/page.json';
import esES_menu from '../../messages/es-ES/menu.json';
import esES_common from '../../messages/es-ES/common.json';
import esES_cms from '../../messages/es-ES/cms.json';
import esES_comment from '../../messages/es-ES/comment.json';
import esES_error from '../../messages/es-ES/error.json';
import esES_settings from '../../messages/es-ES/settings.json';
import esES_ui from '../../messages/es-ES/ui.json';
// fr-FR imports
import frFR_authentication from '../../messages/fr-FR/authentication.json';
import frFR_app from '../../messages/fr-FR/app.json';
import frFR_page from '../../messages/fr-FR/page.json';
import frFR_menu from '../../messages/fr-FR/menu.json';
import frFR_common from '../../messages/fr-FR/common.json';
import frFR_cms from '../../messages/fr-FR/cms.json';
import frFR_comment from '../../messages/fr-FR/comment.json';
import frFR_error from '../../messages/fr-FR/error.json';
import frFR_settings from '../../messages/fr-FR/settings.json';
import frFR_ui from '../../messages/fr-FR/ui.json';

// 支持的语言列表（单一事实源：i18next resources、语言选择面板、偏好设置类型都从这里派生；
// 新增语言只需补一份 messages/<code>/ 目录并在此登记）。
// 语言码与后端语言字典种子 pkg/constants/default_data.go DefaultLanguages 对齐。
export const locales = ['zh-CN', 'en-US', 'zh-TW', 'ja-JP', 'es-ES', 'fr-FR'] as const;

// 语言原生名（语言选择面板用；原生名不随界面语言变化）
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
 * 把任意语言标签（小程序 systemInfo.language、navigator.language 等）归并到受支持的语言。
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
    menu: zhCN_menu,
    common: zhCN_common,
    cms: zhCN_cms,
    comment: zhCN_comment,
    error: zhCN_error,
    ui: zhCN_ui,
    settings: zhCN_settings,
  },
  'en-US': {
    authentication: enUS_authentication,
    app: enUS_app,
    page: enUS_page,
    menu: enUS_menu,
    common: enUS_common,
    cms: enUS_cms,
    comment: enUS_comment,
    error: enUS_error,
    settings: enUS_settings,
    ui: enUS_ui,
  },
  'zh-TW': {
    authentication: zhTW_authentication,
    app: zhTW_app,
    page: zhTW_page,
    menu: zhTW_menu,
    common: zhTW_common,
    cms: zhTW_cms,
    comment: zhTW_comment,
    error: zhTW_error,
    ui: zhTW_ui,
    settings: zhTW_settings,
  },
  'ja-JP': {
    authentication: jaJP_authentication,
    app: jaJP_app,
    page: jaJP_page,
    menu: jaJP_menu,
    common: jaJP_common,
    cms: jaJP_cms,
    comment: jaJP_comment,
    error: jaJP_error,
    ui: jaJP_ui,
    settings: jaJP_settings,
  },
  'es-ES': {
    authentication: esES_authentication,
    app: esES_app,
    page: esES_page,
    menu: esES_menu,
    common: esES_common,
    cms: esES_cms,
    comment: esES_comment,
    error: esES_error,
    ui: esES_ui,
    settings: esES_settings,
  },
  'fr-FR': {
    authentication: frFR_authentication,
    app: frFR_app,
    page: frFR_page,
    menu: frFR_menu,
    common: frFR_common,
    cms: frFR_cms,
    comment: frFR_comment,
    error: frFR_error,
    ui: frFR_ui,
    settings: frFR_settings,
  }
};

/**
 * 递归将嵌套对象的所有叶子节点路径提取出来
 * 例如：{ login: { brand_title: '标题' } } => { 'login.brand_title': '标题' }
 */
function flattenObject(obj: Record<string, any>, prefix = ''): Record<string, string> {
  return Object.keys(obj).reduce((acc: Record<string, string>, key: string) => {
    const newKey = prefix ? `${prefix}.${key}` : key;
    if (typeof obj[key] === 'object' && obj[key] !== null && !Array.isArray(obj[key])) {
      // 递归处理嵌套对象
      Object.assign(acc, flattenObject(obj[key], newKey));
    } else {
      acc[newKey] = obj[key];
    }
    return acc;
  }, {});
}

/**
 * 将资源转换为 react-i18next 支持的格式
 * 将所有消息扁平化到一个命名空间中，支持直接访问（如 t('login.brand_title')）
 */
export function getFlattenedMessages(): Record<Locale, Record<string, string>> {
  const result = {} as Record<Locale, Record<string, string>>;

  (locales as unknown as Locale[]).forEach(locale => {
    const messages = allMessages[locale];
    // 将整个消息对象扁平化到一个命名空间中
    result[locale] = flattenObject(messages);
  });

  return result;
}
