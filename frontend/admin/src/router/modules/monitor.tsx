import type { AppRouteObject } from '@/core/router/types';
import { createLazyRoute } from '@/core/router';

/**
 * 运维监控路由配置
 * 独立于系统管理：聚合服务器监控、监控告警、在线会话
 */
export const monitorRoutes: AppRouteObject[] = [
  {
    name: 'monitor',
    path: 'monitor',
    meta: {
      title: 'routes:monitor',
      icon: 'lucide:monitor-cog',
      order: 2006,
      keepAlive: true,
    },
    children: [
      {
        name: 'server-monitor',
        path: 'server-monitor',
        element: createLazyRoute(() => import('@/pages/app/system/server-monitor')),
        meta: {
          title: 'routes:server-monitor',
          icon: 'lucide:activity',
          order: 1,
        },
      },
      {
        name: 'monitor-alerts',
        path: 'monitor-alerts',
        element: createLazyRoute(() => import('@/pages/app/system/monitor-alert')),
        meta: {
          title: 'routes:monitor-alerts',
          icon: 'lucide:bell-ring',
          order: 2,
        },
      },
      {
        name: 'online-sessions',
        path: 'online-sessions',
        element: createLazyRoute(() => import('@/pages/app/system/online-session')),
        meta: {
          title: 'routes:online-sessions',
          icon: 'lucide:users',
          order: 3,
        },
      },
    ],
  },
];

export default monitorRoutes;
