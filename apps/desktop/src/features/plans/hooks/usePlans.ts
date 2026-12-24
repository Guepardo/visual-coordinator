import { useMutation, useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query';
import type {
  DocumentReceipt,
  FeedbackInput,
  PlanAggregate,
  PlanDocument,
  PlanFeedbackList,
} from '@visual-coordinator/contracts';
import {
  approvePlan,
  getPlan,
  getPlanDocument,
  getPlanFeedback,
  getTaskDetail,
  listPlans,
  PlansApiError,
  sendFeedbackBatch,
  type PlansOverview,
} from '../services/plans';

const POLL_INTERVAL_MS = 5000;

export const plansKeys = {
  all: ['plans'] as const,
  list: () => [...plansKeys.all, 'list'] as const,
  detail: (id: string) => [...plansKeys.all, 'detail', id] as const,
  task: (planId: string, taskId: string) => [...plansKeys.all, 'task', planId, taskId] as const,
  document: (planId: string) => [...plansKeys.all, 'document', planId] as const,
  feedback: (planId: string) => [...plansKeys.all, 'feedback', planId] as const,
};

export interface PlanPollingOptions {
  enabled?: boolean;
  /** Polling interval in milliseconds. Pass `false` to disable polling (e.g. while SSE is connected). */
  refetchInterval?: number | false;
}

function resolvePollingInterval(options?: PlanPollingOptions): number | false {
  return options?.refetchInterval ?? POLL_INTERVAL_MS;
}

export function usePlansQuery() {
  return useQuery<PlansOverview>({
    queryKey: plansKeys.list(),
    queryFn: listPlans,
    refetchInterval: POLL_INTERVAL_MS,
  });
}

export function useTaskQuery(planId: string | undefined, taskId: string | undefined) {
  return useQuery({
    queryKey: plansKeys.task(planId ?? '', taskId ?? ''),
    queryFn: () => getTaskDetail(planId!, taskId!),
    enabled: Boolean(planId && taskId),
    refetchInterval: POLL_INTERVAL_MS,
  });
}

export function usePlanQuery(planId: string | undefined) {
  return useQuery<PlanAggregate>({
    queryKey: plansKeys.detail(planId ?? ''),
    queryFn: () => getPlan(planId!),
    enabled: Boolean(planId),
    refetchInterval: POLL_INTERVAL_MS,
  });
}

export function usePlanDocumentQuery(planId: string | undefined, options?: PlanPollingOptions) {
  return useQuery<PlanDocument>({
    queryKey: plansKeys.document(planId ?? ''),
    queryFn: () => getPlanDocument(planId!),
    enabled: Boolean(planId) && (options?.enabled ?? true),
    refetchInterval: resolvePollingInterval(options),
  });
}

export function usePlanFeedbackQuery(planId: string | undefined, options?: PlanPollingOptions) {
  return useQuery<PlanFeedbackList>({
    queryKey: plansKeys.feedback(planId ?? ''),
    queryFn: () => getPlanFeedback(planId!),
    enabled: Boolean(planId) && (options?.enabled ?? true),
    refetchInterval: resolvePollingInterval(options),
  });
}

function invalidatePlanWorkflow(queryClient: QueryClient, planId: string) {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: plansKeys.document(planId) }),
    queryClient.invalidateQueries({ queryKey: plansKeys.feedback(planId) }),
    queryClient.invalidateQueries({ queryKey: plansKeys.detail(planId) }),
    queryClient.invalidateQueries({ queryKey: plansKeys.list() }),
  ]);
}

function invalidateDocumentOnConflict(queryClient: QueryClient, planId: string, error: Error) {
  if (error instanceof PlansApiError && error.isConflict) {
    void queryClient.invalidateQueries({ queryKey: plansKeys.document(planId) });
  }
}

export interface ApprovePlanVariables {
  planId: string;
  revision: number;
}

export function useApprovePlanMutation() {
  const queryClient = useQueryClient();
  return useMutation<DocumentReceipt, Error, ApprovePlanVariables>({
    mutationFn: ({ planId, revision }) => approvePlan(planId, revision),
    onSuccess: (_receipt, { planId }) => invalidatePlanWorkflow(queryClient, planId),
    onError: (error, { planId }) => invalidateDocumentOnConflict(queryClient, planId, error),
  });
}

export interface SendFeedbackVariables {
  planId: string;
  items: FeedbackInput[];
}

export function useSendFeedbackMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ planId, items }: SendFeedbackVariables) => sendFeedbackBatch(planId, items),
    onSuccess: (_receipt, { planId }) => invalidatePlanWorkflow(queryClient, planId),
    onError: (error, { planId }) => invalidateDocumentOnConflict(queryClient, planId, error),
  });
}
