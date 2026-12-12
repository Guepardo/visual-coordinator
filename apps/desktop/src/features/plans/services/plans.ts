import {
  planAggregateSchema,
  plansResponseSchema,
  type PlanAggregate,
  type Plan,
  type RunningTaskSummary,
} from '@visual-coordinator/contracts';

const baseUrl = 'http://127.0.0.1:4317';
async function request(path: string): Promise<unknown> {
  const response = await fetch(`${baseUrl}${path}`);
  if (!response.ok) throw new Error(`Backend returned ${response.status}`);
  return response.json();
}
export type PlansOverview = { plans: Plan[]; runningTasks: RunningTaskSummary[] };

export async function listPlans(): Promise<PlansOverview> {
  const response = plansResponseSchema.parse(await request('/api/plans'));
  return { plans: response.plans, runningTasks: response.running_tasks };
}
export async function getPlan(id: string): Promise<PlanAggregate> {
  return planAggregateSchema.parse(await request(`/api/plans/${encodeURIComponent(id)}`));
}
