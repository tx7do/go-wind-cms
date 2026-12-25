export function formatDate(dateString: string | undefined) {
    if (!dateString) return '';
    return new Date(dateString).toLocaleString();
}

// 格式化日期时间
export const formatDateTime = (timestamp?: { seconds?: number } | string | null) => {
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
        return date.toLocaleString('zh-CN', {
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

// 日期格式化
export const DATE_FORMAT = 'YYYY-MM-DD';
export const TIME_FORMAT = 'YYYY-MM-DD HH:mm:ss';
export const TIME_PICKER_FORMAT = 'HH:mm:ss';
