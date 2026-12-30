import {
  useMutation,
  useQuery,
  type UseMutationOptions,
  type UseQueryOptions,
} from '@tanstack/react-query';
import {
  type flowservicev1_CreateFlowRuleRequest,
  type flowservicev1_ListFlowRuleResponse,
  type flowservicev1_UpdateFlowRuleRequest,
} from '@/api/generated/admin/service/v1';
import { apiClient } from '@/api/client';

// ==============================
// 自动化 Flow 规则管理
// ==============================

/** 内容事件族（post/page 与 webhook 一致；comment/media/user 为 Flow v2 扩展族，负载带字段快照） */
export const FLOW_EVENT_OPTIONS = [
  'post.created',
  'post.updated',
  'post.published',
  'post.deleted',
  'page.created',
  'page.updated',
  'page.published',
  'page.deleted',
  'comment.created',
  'media.created',
  'user.created',
].map((v) => ({ value: v, label: v }));

/** 实体状态条件候选 */
export const FLOW_STATUS_CONDITION_OPTIONS = [
  { value: '', labelKey: 'statusAny' },
  { value: 'POST_STATUS_PUBLISHED', labelKey: 'statusPostPublished' },
  { value: 'POST_STATUS_DRAFT', labelKey: 'statusPostDraft' },
  { value: 'POST_STATUS_SCHEDULED', labelKey: 'statusPostScheduled' },
  { value: 'POST_STATUS_ARCHIVED', labelKey: 'statusPostArchived' },
  { value: 'PAGE_STATUS_PUBLISHED', labelKey: 'statusPagePublished' },
  { value: 'PAGE_STATUS_DRAFT', labelKey: 'statusPageDraft' },
] as const;

export function useListFlowRules(
  options?: UseQueryOptions<flowservicev1_ListFlowRuleResponse, Error>,
) {
  return useQuery({
    queryKey: ['listFlowRules'],
    // AGENTS 铁律：List 禁传空 sorting[]，排序走 orderBy
    queryFn: () =>
      apiClient.flowRuleService.List({
        orderBy: JSON.stringify([{ field: 'created_at', direction: 'DESC' }]),
      } as never),
    ...options,
  });
}

export function useCreateFlowRule(
  options?: UseMutationOptions<
    Awaited<ReturnType<typeof apiClient.flowRuleService.Create>>,
    Error,
    flowservicev1_CreateFlowRuleRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.flowRuleService.Create(req),
    ...options,
  });
}

export function useUpdateFlowRule(
  options?: UseMutationOptions<
    Awaited<ReturnType<typeof apiClient.flowRuleService.Update>>,
    Error,
    flowservicev1_UpdateFlowRuleRequest
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.flowRuleService.Update(req),
    ...options,
  });
}

export function useDeleteFlowRule(
  options?: UseMutationOptions<
    Awaited<ReturnType<typeof apiClient.flowRuleService.Delete>>,
    Error,
    { id: string }
  >,
) {
  return useMutation({
    mutationFn: (req) => apiClient.flowRuleService.Delete(req),
    ...options,
  });
}
