import type {Locale} from '@/i18n/config';

/**
 * 支持的语言类型（单一事实源：@/i18n/config locales）
 */
export type SupportedLanguagesType = Locale;

/**
 * 内容区域宽度
 * compact 紧凑宽度
 * wide 宽屏
 */
export type ContentCompactType = 'compact' | 'wide';

/**
 * 页面切换动画
 */
export type PageTransitionType = 'fade' | 'fade-down' | 'fade-slide' | 'fade-up';
