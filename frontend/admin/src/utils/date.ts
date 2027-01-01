import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import 'dayjs/locale/zh-cn';
import 'dayjs/locale/zh-tw';
import 'dayjs/locale/ja';
import 'dayjs/locale/ko';
import 'dayjs/locale/es';
import 'dayjs/locale/fr';
import 'dayjs/locale/ar-sa';
import 'dayjs/locale/de';
import 'dayjs/locale/pt-br';
import 'dayjs/locale/ru';
import 'dayjs/locale/vi';
import 'dayjs/locale/th';
import 'dayjs/locale/id';
import i18n from 'i18next';

dayjs.extend(relativeTime);

// 当前界面语言（用于 Intl/dayjs 日期格式化）；i18n 未就绪或语言为空时回落 zh-CN
const getUiLocale = (): string => (typeof i18n.language === 'string' && i18n.language) || 'zh-CN';

// 界面语言 → dayjs 语言包（dayjs 按主语言分包，没有 ja-JP/es-ES/fr-FR 这类地区变体）
const DAYJS_LOCALES: Record<string, string> = {
    'zh-CN': 'zh-cn',
    'zh-TW': 'zh-tw',
    'ja-JP': 'ja',
    'ko-KR': 'ko',
    'es-ES': 'es',
    'fr-FR': 'fr',
    'ar-SA': 'ar-sa',
    'de-DE': 'de',
    'pt-BR': 'pt-br',
    'ru-RU': 'ru',
    'vi-VN': 'vi',
    'th-TH': 'th',
    'id-ID': 'id',
    'en-US': 'en',
};

/** 取界面语言对应的 dayjs 语言包名；未知/未传时按当前界面语言，再未知回落 en */
export const dayjsLocaleFor = (locale?: string): string =>
    DAYJS_LOCALES[locale ?? ''] ?? DAYJS_LOCALES[getUiLocale()] ?? 'en';

/** dayjs 实例按界面语言本地化（dddd/ A / fromNow 等文案随语言） */
export const localizeDayjs = <T extends dayjs.ConfigType>(value: T, locale?: string): dayjs.Dayjs =>
    dayjs(value).locale(dayjsLocaleFor(locale));

/** 相对时间（如「5 分钟前」/「5 minutes ago」），跟随界面语言；无效值返回 '-' */
export const fromNowLocalized = (value?: dayjs.ConfigType | null, locale?: string): string => {
    if (value === undefined || value === null || value === '') return '-';
    const d = localizeDayjs(value, locale);
    return d.isValid() ? d.fromNow() : '-';
};

export function formatDate(dateString: string | undefined) {
    if (!dateString) return '';
    return new Date(dateString).toLocaleString();
}

// 格式化日期时间（随界面语言：ja-JP → 2024/01/31 14:30，es-ES → 31/01/2024, 14:30）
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
        return date.toLocaleString(getUiLocale(), {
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
