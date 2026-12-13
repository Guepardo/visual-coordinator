import { z } from 'zod';

export const healthResponseSchema = z.object({ status: z.literal('ok') });
export type HealthResponse = z.infer<typeof healthResponseSchema>;

export const planStatusSchema = z.enum(['draft', 'active', 'completed', 'cancelled']);
export const taskStatusSchema = z.enum([
  'pending',
  'ready',
  'running',
  'needs_attention',
  'completed',
]);
export const planSchema = z.object({
  id: z.string(),
  title: z.string(),
  description: z.string(),
  status: planStatusSchema,
  created_at: z.string(),
  updated_at: z.string(),
});
export const taskSchema = z.object({
  id: z.string(),
  plan_id: z.string(),
  title: z.string(),
  spec: z.string(),
  result: z.string(),
  assigned_to: z.string(),
  status: taskStatusSchema,
  position: z.number(),
  created_at: z.string(),
  updated_at: z.string(),
  completed_at: z.string().nullable(),
});
export const dependencySchema = z.object({
  task_id: z.string(),
  depends_on_task_id: z.string(),
  created_at: z.string(),
});
export const eventSchema = z.object({
  id: z.string(),
  plan_id: z.string(),
  task_id: z.string(),
  type: z.string(),
  payload: z.record(z.string(), z.unknown()),
  created_at: z.string(),
});
export const taskLogSchema = z.object({
  id: z.string(),
  task_id: z.string(),
  level: z.string(),
  message: z.string(),
  agent_id: z.string(),
  metadata: z.record(z.string(), z.unknown()),
  created_at: z.string(),
});
export const taskSummarySchema = taskSchema.pick({
  id: true,
  title: true,
  status: true,
  assigned_to: true,
});
export const taskEventSchema = eventSchema.pick({
  id: true,
  task_id: true,
  type: true,
  payload: true,
  created_at: true,
});
export const runningTaskSummarySchema = z.object({
  id: z.string(),
  plan_id: z.string(),
  plan_title: z.string(),
  title: z.string(),
  status: z.literal('running'),
  assigned_to: z.string(),
  started_at: z.string().nullable(),
  updated_at: z.string(),
});
export const plansResponseSchema = z.object({
  plans: z.array(planSchema),
  running_tasks: z.array(runningTaskSummarySchema),
});
export const planAggregateSchema = z.object({
  plan: planSchema,
  tasks: z.array(taskSchema),
  dependencies: z.array(dependencySchema),
  events: z.array(eventSchema),
});
export const taskDetailSchema = z.object({
  task: taskSchema,
  plan: planSchema.pick({ id: true, title: true }),
  dependencies: z.array(taskSummarySchema),
  dependents: z.array(taskSummarySchema),
  logs: z.array(taskLogSchema),
  events: z.array(taskEventSchema),
});
export type Plan = z.infer<typeof planSchema>;
export type Task = z.infer<typeof taskSchema>;
export type PlanAggregate = z.infer<typeof planAggregateSchema>;
export type RunningTaskSummary = z.infer<typeof runningTaskSummarySchema>;
export type TaskLog = z.infer<typeof taskLogSchema>;
export type TaskSummary = z.infer<typeof taskSummarySchema>;
export type TaskEvent = z.infer<typeof taskEventSchema>;
export type TaskDetail = z.infer<typeof taskDetailSchema>;
