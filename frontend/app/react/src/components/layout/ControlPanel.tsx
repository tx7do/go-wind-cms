'use client';

import {useMemo} from 'react';
import {useTranslations} from 'next-intl';

import XIcon from '@/plugins/xicon';
import {usePreferences} from '@/core/preferences';
import {locales, localeNativeNames, useI18n} from '@/i18n';

import {cn} from '@/lib/utils';

export default function ControlPanel() {
    const t = useTranslations('navbar');
    const {isDark, toggleTheme} = usePreferences();
    const {locale, changeLocale} = useI18n();

    // 语言选项：原生名，不随界面语言变化
    const languageOptions = useMemo(() =>
        locales.map(key => ({key, label: localeNativeNames[key]})), []);

    // 切换语言
    const handleSelectLanguage = (key: string) => {
        changeLocale(key);
    };

    return (
        <div className={cn(
            'fixed top-4 end-4 z-100 flex gap-2 rounded-xl border border-border bg-card/90 p-1.5',
            'backdrop-blur-md shadow-md transition-all duration-300',
            'hover:shadow-lg',
            'max-md:top-3 max-md:end-3 max-md:p-1 max-md:gap-1',
        )}>
            <select
                className={cn(
                    'rounded-lg border border-border bg-background px-3 py-2 text-sm font-medium',
                    'text-foreground cursor-pointer outline-none transition-all duration-300',
                    'hover:border-primary hover:bg-card',
                    'max-md:px-2 max-md:py-1.5 max-md:text-xs',
                )}
                value={locale}
                onChange={(e) => handleSelectLanguage(e.target.value)}
            >
                {languageOptions.map((option) => (
                    <option key={option.key} value={option.key}>
                        {option.label}
                    </option>
                ))}
            </select>
            <button
                className={cn(
                    'flex min-w-9 h-9 items-center justify-center gap-1.5 rounded-lg',
                    'bg-background border border-border text-foreground cursor-pointer',
                    'transition-all duration-300',
                    'hover:-translate-y-0.5 hover:shadow-md hover:border-primary hover:bg-card',
                    'max-md:min-w-8 max-md:h-8 max-md:text-sm',
                )}
                onClick={toggleTheme}
                aria-label={t('aria.toggle_theme')}
            >
                <XIcon key={isDark ? 'sun' : 'moon'} name={isDark ? 'carbon:sun' : 'carbon:moon'} size={18} className="theme-icon-animate"/>
            </button>
        </div>
    );
}
