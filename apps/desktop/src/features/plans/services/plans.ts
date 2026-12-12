import {
  planAggregateSchema,
  plansResponseSchema,
  type PlanAggregate,
  type Plan,
} from '@visual-coordinator/contracts';

const baseUrl = 'http://127.0.0.1:4317';
async function request(path: string): Promise<unknown> {
  const response = await fetch(`${baseUrl}${path}`);
  if (!response.ok) throw new Error(`Backend returned ${response.status}`);
  return response.json();
}
export async function listPlans(): Promise<Plan[]> {
  return plansResponseSchema.parse(await request('/api/plans')).plans;
}
export async function getPlan(id: string): Promise<PlanAggregate> {
  return planAggregateSchema.parse(await request(`/api/plans/${encodeURIComponent(id)}`));
}
