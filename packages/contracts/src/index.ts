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

export const reviewStateSchema = z.enum(['planning', 'in_review', 'approved']);
export const feedbackStatusSchema = z.enum(['open', 'addressed']);

export const planSectionSchema = z.object({
  id: z.string(),
  position: z.number().int().nonnegative(),
  level: z.number().int().min(0).max(6),
  heading: z.string(),
  body_markdown: z.string(),
});

export const planDocumentSchema = z.object({
  plan_id: z.string(),
  revision: z.number().int().nonnegative(),
  review_state: reviewStateSchema,
  submitted_revision: z.number().int().nonnegative().nullable(),
  approved_revision: z.number().int().nonnegative().nullable(),
  updated_at: z.string(),
  updated_by: z.string(),
  markdown: z.string(),
  sections: z.array(planSectionSchema),
});

export const planFeedbackSchema = z.object({
  id: z.string(),
  plan_id: z.string(),
  batch_id: z.string(),
  revision: z.number().int().nonnegative(),
  section_id: z.string().nullable(),
  section_heading: z.string(),
  excerpt: z.string(),
  comment: z.string().min(1),
  status: feedbackStatusSchema,
  resolution_note: z.string(),
  addressed_by: z.string(),
  created_at: z.string(),
  addressed_at: z.string().nullable(),
});

export const planFeedbackListSchema = z.object({
  items: z.array(planFeedbackSchema),
});

export const feedbackInputSchema = z.object({
  section_id: z.string().nullable().optional(),
  excerpt: z.string().optional(),
  comment: z.string().min(1),
});

export const feedbackBatchSchema = z.object({
  items: z.array(feedbackInputSchema).min(1).max(50),
});

export const documentReceiptSchema = z.object({
  revision: z.number().int().nonnegative(),
  section_id: z.string().optional(),
});

export const documentRevisionEventSchema = z.object({
  revision: z.number().int().nonnegative(),
});

export type Plan = z.infer<typeof planSchema>;
export type Task = z.infer<typeof taskSchema>;
export type PlanAggregate = z.infer<typeof planAggregateSchema>;
export type RunningTaskSummary = z.infer<typeof runningTaskSummarySchema>;
export type TaskLog = z.infer<typeof taskLogSchema>;
export type TaskSummary = z.infer<typeof taskSummarySchema>;
export type TaskEvent = z.infer<typeof taskEventSchema>;
export type TaskDetail = z.infer<typeof taskDetailSchema>;
export type ReviewState = z.infer<typeof reviewStateSchema>;
export type FeedbackStatus = z.infer<typeof feedbackStatusSchema>;
export type PlanSection = z.infer<typeof planSectionSchema>;
export type PlanDocument = z.infer<typeof planDocumentSchema>;
export type PlanFeedback = z.infer<typeof planFeedbackSchema>;
export type PlanFeedbackList = z.infer<typeof planFeedbackListSchema>;
export type FeedbackInput = z.infer<typeof feedbackInputSchema>;
export type FeedbackBatch = z.infer<typeof feedbackBatchSchema>;
export type DocumentReceipt = z.infer<typeof documentReceiptSchema>;
export type DocumentRevisionEvent = z.infer<typeof documentRevisionEventSchema>;
