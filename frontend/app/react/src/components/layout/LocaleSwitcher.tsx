'use client';

import React from 'react';
import {useTranslations} from 'next-intl';
import {Globe} from 'lucide-react';
import {Button} from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';

import {locales, localeNativeNames, useI18n} from '@/i18n';

export const LocaleSwitcher: React.FC = () => {
    const t = useTranslations('navbar');
    const {locale, changeLocale} = useI18n('menu');

    // 语言选项：原生名，不随界面语言变化
    const localeOptions: { key: string; label: string }[] = locales.map(key => ({
        key,
        label: localeNativeNames[key],
    }));

    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button
                    variant="ghost"
                    size="icon"
                    className="h-10 min-w-10 rounded-lg"
                    aria-label={t('aria.language_switcher')}
                >
                    <Globe className="h-4 w-4"/>
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
                {localeOptions.map(opt => (
                    <DropdownMenuItem
                        key={opt.key}
                        onClick={() => changeLocale(opt.key)}
                        className={locale === opt.key ? 'font-bold' : ''}
                    >
                        {opt.label}
                    </DropdownMenuItem>
                ))}
            </DropdownMenuContent>
        </DropdownMenu>
    );
};
