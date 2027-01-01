import {useLocale} from 'next-intl';

import {locales, resolveLocale, DEFAULT_LANGUAGE} from './config';

export * from './config';
export * from './helpers/useI18n';
export * from './helpers/useApiError';

// 导出语言切换组件
export {LocaleSwitcher} from '@/components/layout/LocaleSwitcher';


// URL 首段语言前缀（/zh-CN/... → zh-CN），只认受支持的语言码
const PATH_LOCALE_RE = new RegExp(`^/(${locales.join('|')})(?:/|$)`);

// 获取当前语言代码（如 zh-CN、en-US）：next-intl 的 URL locale 即内容语言，
// 受支持的语言码原样透传给接口（内容语言字典与界面语言同一套码）
export function useCurrentLocaleLanguageCode(): string {
    const locale = useLocale();
    return resolveLocale(locale);
}

// 获取当前语言代码（如 zh-CN、en-US）
export function currentLocaleLanguageCode(): string {
    if (typeof window !== 'undefined') {
        // 优先从 window.__NEXT_LOCALE__ 获取
        let locale = (window as Window & { __NEXT_LOCALE__?: unknown }).__NEXT_LOCALE__;
        // 如果没有，则尝试从 URL 路径获取
        if (!locale) {
            const match = window.location.pathname.match(PATH_LOCALE_RE);
            if (match) locale = match[1];
        }
        // fallback 到浏览器语言
        if (!locale) locale = navigator.language || DEFAULT_LANGUAGE;
        if (typeof locale === 'string') {
            return resolveLocale(locale);
        }
    }
    return DEFAULT_LANGUAGE;
}
