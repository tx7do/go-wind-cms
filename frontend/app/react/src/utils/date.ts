import {locales, DEFAULT_LANGUAGE} from '@/i18n/config';

export function formatDate(dateString: string | undefined) {
    if (!dateString) return ''
    return new Date(dateString).toLocaleString()
}

// 当前 URL 的语言前缀（/ja-JP/... → ja-JP）；静态导出无 middleware，语言只体现在路径上。
// 取不到受支持的语言码时回落默认语言。
const currentUiLocale = (): string => {
    if (typeof window === 'undefined') return DEFAULT_LANGUAGE;
    const match = window.location.pathname.match(/^\/([^/?#]+)/);
    return match && (locales as readonly string[]).includes(match[1]) ? match[1] : DEFAULT_LANGUAGE;
};

// 格式化日期时间（随界面语言：ja-JP → 2024/01/31 14:30，es-ES → 31/01/2024, 14:30）
export const formatDateTime = (timestamp?: string | { seconds?: number } | null, locale: string = currentUiLocale()) => {
    if (!timestamp) return '-';
    try {
        let date: Date;
        if (typeof timestamp === 'object' && timestamp.seconds) {
            date = new Date(timestamp.seconds * 1000);
        } else if (typeof timestamp === 'string') {
            date = new Date(timestamp);
        } else {
            return '-';
        }
        return date.toLocaleString(locale, {
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
        });
    } catch (error) {
        console.warn('formatDateTime failed', error);
        return '-';
    }
};
