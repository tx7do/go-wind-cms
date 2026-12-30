import type { AppRouteObject } from '@/core/router/types';
import { createLazyRoute } from '@/core/router';

/**
 * 租户管理路由配置
 * 包括租户成员管理、租户配额等页面
 */
export const tenantRoutes: AppRouteObject[] = [
  {
    name: 'tenant',
    path: 'tenant',
    meta: {
      title: 'routes:tenant',
      icon: 'lucide:building-2',
      order: 2000,
    },
    children: [
      {
        name: 'tenant-members',
        path: 'members',
        element: createLazyRoute(() => import('@/pages/app/tenant/tenant')),
        meta: {
          title: 'routes:tenant-members',
          icon: 'lucide:users',
          order: 1,
        },
      },
      {
        name: 'tenant-quotas',
        path: 'quotas',
        element: createLazyRoute(() => import('@/pages/app/system/tenant-quota')),
        meta: {
          title: 'routes:tenant-quotas',
          icon: 'lucide:gauge',
          order: 2,
        },
      },
    ],
  },
];

export default tenantRoutes;
