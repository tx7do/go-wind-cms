import React from "react";
import type {Metadata} from "next";

import './globals.css';

import {env} from "@/config";
import StoreProvider from '@/store/StoreProvider';
import ThemeClientProvider from '@/components/layout/ThemeClientProvider';
import DevToolsClient from '@/components/dev/DevToolsClient';
import initThemeScript from '@/utils/init-theme-script';

export const metadata: Metadata = {
    title: env.appTitle,
    description: env.appDescription,
}

// 根布局必须输出 <html>/<head>/<body>（Next.js 16 强要求，否则 dev 模式报运行时错误）。
// lang/dir 的初始值取默认语言，进入 [locale] 段后由 ClientLocaleLayout 按实际 locale 同步。
export default function RootLayout({children}: { children: React.ReactNode }) {
    return (
        <html
            lang={env.defaultLocale || 'zh-CN'}
            suppressHydrationWarning
            data-scroll-behavior="smooth"
        >
        <head>
            <script
                dangerouslySetInnerHTML={{
                    __html: `(${initThemeScript.toString()})()`,
                }}
            />
        </head>
        <body>
            <StoreProvider>
                <ThemeClientProvider>{children}</ThemeClientProvider>
            </StoreProvider>
            <DevToolsClient/>
        </body>
        </html>
    );
}
