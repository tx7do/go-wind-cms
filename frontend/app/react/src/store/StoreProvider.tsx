'use client';

import React, {useMemo, type ReactNode} from 'react';
import {QueryClientProvider} from '@tanstack/react-query';

import {
    createAccessStore,
    AccessStoreContext,
} from '@/store/core/access/store';
import {
    createUserStore,
    UserStoreContext,
} from '@/store/core/user/store';
import {
    createLoadingStore,
    LoadingStoreContext,
} from '@/store/core/loading/store';
import {
    createPreferencesStore,
    PreferencesStoreContext,
} from '@/core/preferences/store';
import {RequestClient} from '@/core/transport/rest/request-client';
import {resolveApiErrorMsg} from '@/core/transport/rest/utils';
import {env} from '@/config';
import {allMessages, defaultLocale, validateLocale} from '@/i18n/config';
import {refreshToken as apiRefreshToken} from '@/api/hooks/auth';
import {queryClient} from '@/core';

/**
 * 应用 Store Provider（聚合）
 *
 * Next.js + Zustand 官方推荐模式：
 * 每个请求/客户端创建独立的 store 实例，通过 React Context 注入。
 * 避免全局单例导致的请求间数据泄漏和 SSR hydration 不一致问题。
 *
 * 使用 useMemo 确保 store 实例在组件生命周期内稳定，
 * Provider 重新渲染时不会创建新实例。
 *
 * 同时在客户端引导阶段初始化 RequestClient 单例，
 * 通过 storeApi.getState() 桥接 Context-based stores 到 axios 拦截器 callbacks。
 */
export default function StoreProvider({children}: { children: ReactNode }) {
    const accessStore = useMemo(() => createAccessStore(), []);
    const userStore = useMemo(() => createUserStore(), []);
    const loadingStore = useMemo(() => createLoadingStore(), []);
    const preferencesStore = useMemo(() => createPreferencesStore(), []);

    // 初始化 RequestClient（仅客户端执行一次）
    useMemo(() => {
        if (typeof window === 'undefined') return;

        RequestClient.init(env.apiBaseUrl, {
            getToken: () => {
                const token = accessStore.getState().accessToken;
                return token?.value ?? null;
            },

            getLocale: () => {
                return preferencesStore.getState().preferences.app.locale;
            },

            refreshToken: async () => {
                const state = accessStore.getState();
                const refreshTokenValue = state.refreshToken?.value ?? '';
                if (!refreshTokenValue) return '';

                try {
                    const resp = await apiRefreshToken(refreshTokenValue);
                    const newToken = resp.access_token || '';

                    const now = new Date().getTime();
                    accessStore.getState().setAccessToken({
                        value: newToken,
                        // expires_in 为 int64，proto3 JSON 下是字符串（秒数）
                        expiresAt: resp.expires_in && resp.expires_in !== '0'
                            ? now + Number(resp.expires_in) * 1000
                            : undefined,
                    });

                    // 同时更新 refresh token（如果返回了新的）
                    if (resp.refresh_token) {
                        accessStore.getState().setRefreshToken({
                            value: resp.refresh_token,
                            expiresAt: resp.refresh_expires_in && resp.refresh_expires_in !== '0'
                                ? now + Number(resp.refresh_expires_in) * 1000
                                : undefined,
                        });
                    }

                    return newToken;
                } catch (error) {
                    console.error('refresh token failed:', error);
                    // 刷新失败，执行重新认证
                    accessStore.getState().setLoginExpired(true);
                    return '';
                }
            },

            onReAuthenticate: async (redirect?: boolean) => {
                accessStore.getState().clearTokens();
                userStore.getState().clearUser();

                if (redirect && typeof window !== 'undefined') {
                    const currentPath = window.location.pathname;
                    const locale = preferencesStore.getState().preferences.app.locale;
                    // 确保路径包含 locale 前缀
                    const hasLocalePrefix = /^\/(zh-CN|en-US)/.test(currentPath);
                    const loginPath = hasLocalePrefix
                        ? `${currentPath.split('/').slice(0, 2).join('/')}/login?redirect=${encodeURIComponent(currentPath)}`
                        : `/${locale}/login?redirect=${encodeURIComponent(currentPath)}`;
                    window.location.assign(loginPath);
                }
            },

            onError: (message: string) => {
                // 避免在控制台刷屏，仅在开发环境打印
                if (env.isDev) {
                    console.error('[RequestClient Error]', message);
                }
            },

            // 错误文案统一走 reason → i18n（error.<REASON>），查不到回退默认文案
            getErrorMsg: (error: unknown) => {
                const locale = validateLocale(preferencesStore.getState().preferences.app.locale);
                const dict = (allMessages[locale] ?? allMessages[defaultLocale])?.error as Record<string, string> | undefined;
                return resolveApiErrorMsg(error, dict);
            },
        });
    }, [accessStore, userStore, preferencesStore]);

    return (
        <QueryClientProvider client={queryClient}>
            <PreferencesStoreContext.Provider value={preferencesStore}>
                <AccessStoreContext.Provider value={accessStore}>
                    <UserStoreContext.Provider value={userStore}>
                        <LoadingStoreContext.Provider value={loadingStore}>
                            {children}
                        </LoadingStoreContext.Provider>
                    </UserStoreContext.Provider>
                </AccessStoreContext.Provider>
            </PreferencesStoreContext.Provider>
        </QueryClientProvider>
    );
}
