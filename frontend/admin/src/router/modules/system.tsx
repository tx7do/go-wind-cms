import { Navigate } from 'react-router-dom';
import type { AppRouteObject } from '@/core/router/types';
import { createLazyRoute } from '@/core/router';

/**
 * 系统管理路由配置
 * 聚焦基础配置与集成（运维监控已拆至 monitor.tsx，租户配额已移至 tenant.tsx）
 */
export const systemRoutes: AppRouteObject[] = [
  {
    name: 'system',
    path: 'system',
    meta: {
      title: 'routes:system',
      icon: 'lucide:settings',
      order: 2005,
      keepAlive: true,
    },
    children: [
      {
        name: 'configs',
        path: 'configs',
        element: createLazyRoute(() => import('@/pages/app/system/config')),
        meta: {
          title: 'routes:configs',
          icon: 'lucide:settings-2',
          order: 1,
        },
      },
      {
        name: 'dict',
        path: 'dict',
        element: createLazyRoute(() => import('@/pages/app/system/dict')),
        meta: {
          title: 'routes:dict',
          icon: 'lucide:library-big',
          order: 2,
        },
      },
      {
        name: 'languages',
        path: 'languages',
        element: createLazyRoute(() => import('@/pages/app/system/language')),
        meta: {
          title: 'routes:languages',
          icon: 'lucide:globe',
          order: 3,
        },
      },
      {
        name: 'files',
        path: 'files',
        element: createLazyRoute(() => import('@/pages/app/system/file')),
        meta: {
          title: 'routes:files',
          icon: 'lucide:file-search',
          order: 4,
        },
      },
      {
        name: 'search-synonym',
        path: 'search-synonym',
        element: createLazyRoute(() => import('@/pages/app/system/search-synonym')),
        meta: {
          title: 'routes:searchSynonym',
          icon: 'lucide:text-search',
          order: 5,
        },
      },
      {
        name: 'tasks',
        path: 'tasks',
        element: createLazyRoute(() => import('@/pages/app/system/task')),
        meta: {
          title: 'routes:tasks',
          icon: 'lucide:list-todo',
          order: 6,
        },
      },
      {
        name: 'flow-rule',
        path: 'flow-rule',
        element: createLazyRoute(() => import('@/pages/app/system/flow-rule')),
        meta: {
          title: 'routes:flow-rule',
          icon: 'lucide:workflow',
          order: 7,
          authority: ['sys:platform_admin'],
        },
      },
      {
        name: 'webhooks',
        path: 'webhooks',
        element: createLazyRoute(() => import('@/pages/app/system/webhook')),
        meta: {
          title: 'routes:webhooks',
          icon: 'lucide:webhook',
          order: 8,
        },
      },
      {
        name: 'access-keys',
        path: 'access-keys',
        element: createLazyRoute(() => import('@/pages/app/system/access-key')),
        meta: {
          title: 'routes:accessKeys',
          icon: 'lucide:key-round',
          order: 9,
        },
      },
      {
        name: 'login-policies',
        path: 'login-policies',
        element: createLazyRoute(() => import('@/pages/app/system/login-policy')),
        meta: {
          title: 'routes:login-policies',
          icon: 'lucide:shield-x',
          order: 10,
        },
      },
      {
        name: 'backup',
        path: 'backup',
        element: createLazyRoute(() => import('@/pages/app/system/backup')),
        meta: {
          title: 'routes:backup',
          icon: 'lucide:database-backup',
          order: 11,
          authority: ['sys:platform_admin'],
        },
      },
      // 兼容旧链接跳转（隐藏菜单项）
      {
        name: 'system-redirect-server-monitor',
        path: 'server-monitor',
        element: <Navigate to="/monitor/server-monitor" replace />,
        meta: { hideInMenu: true, hideInTab: true },
      },
      {
        name: 'system-redirect-monitor-alerts',
        path: 'monitor-alerts',
        element: <Navigate to="/monitor/monitor-alerts" replace />,
        meta: { hideInMenu: true, hideInTab: true },
      },
      {
        name: 'system-redirect-online-sessions',
        path: 'online-sessions',
        element: <Navigate to="/monitor/online-sessions" replace />,
        meta: { hideInMenu: true, hideInTab: true },
      },
      {
        name: 'system-redirect-tenant-quotas',
        path: 'tenant-quotas',
        element: <Navigate to="/tenant/quotas" replace />,
        meta: { hideInMenu: true, hideInTab: true },
      },
    ],
  },
];

export default systemRoutes;
