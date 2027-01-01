import { getCurrentLocale } from './locale'

export function formatDate(dateString: string | undefined) {
    if (!dateString) return ''
    return new Date(dateString).toLocaleString()
}

// 格式化日期时间（随界面语言：ja-JP → 2024/01/31 14:30，es-ES → 31/01/2024, 14:30）
export const formatDateTime = (timestamp?: any, locale: string = getCurrentLocale()) => {
    if (!timestamp) return '-';
    try {
        let date: Date;
        if (timestamp.seconds) {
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
