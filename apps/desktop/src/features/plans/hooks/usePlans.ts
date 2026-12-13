import { useQuery } from '@tanstack/react-query';
import type { PlanAggregate } from '@visual-coordinator/contracts';
import { getPlan, getTaskDetail, listPlans, type PlansOverview } from '../services/plans';

const POLL_INTERVAL_MS = 5000;

export const plansKeys = {
  all: ['plans'] as const,
  list: () => [...plansKeys.all, 'list'] as const,
  detail: (id: string) => [...plansKeys.all, 'detail', id] as const,
  task: (planId: string, taskId: string) => [...plansKeys.all, 'task', planId, taskId] as const,
};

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
