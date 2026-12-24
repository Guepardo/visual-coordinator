import {
  documentReceiptSchema,
  feedbackBatchSchema,
  planAggregateSchema,
  planDocumentSchema,
  planFeedbackListSchema,
  planSchema,
  plansResponseSchema,
  taskDetailSchema,
  type DocumentReceipt,
  type FeedbackInput,
  type Plan,
  type PlanAggregate,
  type PlanDocument,
  type PlanFeedback,
  type PlanFeedbackList,
  type RunningTaskSummary,
  type TaskDetail,
} from '@visual-coordinator/contracts';

const baseUrl = 'http://127.0.0.1:4317';

const feedbackBatchReceiptSchema = planFeedbackListSchema.extend({
  batch_id: planSchema.shape.id,
  revision: planDocumentSchema.shape.revision,
});

export function planDocumentEventsUrl(planId: string): string {
  return `${baseUrl}/api/plans/${encodeURIComponent(planId)}/document/events`;
}

export interface FeedbackBatchReceipt {
  batch_id: string;
  revision: number;
  items: PlanFeedback[];
}

interface ApiErrorEnvelope {
  code: string;
  message: string;
  currentRevision: number | null;
}

export class PlansApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly currentRevision: number | null;

  constructor(status: number, code: string, message: string, currentRevision: number | null) {
    super(message);
    this.name = 'PlansApiError';
    this.status = status;
    this.code = code;
    this.currentRevision = currentRevision;
  }

  /** Backend envelope field name, for consumers that mirror the API payload. */
  get current_revision(): number | null {
    return this.currentRevision;
  }

  get isConflict(): boolean {
    return this.status === 409 || this.code === 'conflict';
  }
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  body?: unknown;
}

function parseErrorEnvelope(payload: unknown): ApiErrorEnvelope | null {
  if (typeof payload !== 'object' || payload === null) return null;
  const error = (payload as { error?: unknown }).error;
  if (typeof error !== 'object' || error === null) return null;
  const detail = error as Record<string, unknown>;
  const code = typeof detail.code === 'string' ? detail.code : undefined;
  const message = typeof detail.message === 'string' ? detail.message : undefined;
  const rawRevision = detail.current_revision;
  const currentRevision =
    typeof rawRevision === 'number' && Number.isInteger(rawRevision) && rawRevision >= 0
      ? rawRevision
      : null;
  if (!code && !message) return null;
  return { code: code ?? 'http_error', message: message ?? '', currentRevision };
}

async function readJson(response: Response): Promise<unknown> {
  try {
    return await response.json();
  } catch {
    return undefined;
  }
}

async function request(path: string, options: RequestOptions = {}): Promise<unknown> {
  const body = options.body;
  const hasBody = body !== undefined;
  const response = await fetch(`${baseUrl}${path}`, {
    method: options.method ?? 'GET',
    headers: hasBody ? { 'Content-Type': 'application/json' } : undefined,
    body: hasBody ? JSON.stringify(body) : undefined,
  });
  const payload = await readJson(response);
  if (!response.ok) {
    const envelope = parseErrorEnvelope(payload);
    throw new PlansApiError(
      response.status,
      envelope?.code ?? 'http_error',
      envelope?.message || `Backend returned ${response.status}`,
      envelope?.currentRevision ?? null,
    );
  }
  return payload;
}

export type PlansOverview = { plans: Plan[]; runningTasks: RunningTaskSummary[] };

export async function listPlans(): Promise<PlansOverview> {
  const response = plansResponseSchema.parse(await request('/api/plans'));
  return { plans: response.plans, runningTasks: response.running_tasks };
}

export async function getPlan(id: string): Promise<PlanAggregate> {
  return planAggregateSchema.parse(await request(`/api/plans/${encodeURIComponent(id)}`));
}

export async function getTaskDetail(planId: string, taskId: string): Promise<TaskDetail> {
  return taskDetailSchema.parse(
    await request(`/api/plans/${encodeURIComponent(planId)}/tasks/${encodeURIComponent(taskId)}`),
  );
}

export async function getPlanDocument(planId: string): Promise<PlanDocument> {
  return planDocumentSchema.parse(
    await request(`/api/plans/${encodeURIComponent(planId)}/document`),
  );
}

export async function getPlanFeedback(planId: string): Promise<PlanFeedbackList> {
  return planFeedbackListSchema.parse(
    await request(`/api/plans/${encodeURIComponent(planId)}/feedback`),
  );
}

export async function approvePlan(planId: string, revision: number): Promise<DocumentReceipt> {
  return documentReceiptSchema.parse(
    await request(`/api/plans/${encodeURIComponent(planId)}/document/approve`, {
      method: 'POST',
      body: { revision },
    }),
  );
}

export async function sendFeedbackBatch(
  planId: string,
  items: FeedbackInput[],
): Promise<FeedbackBatchReceipt> {
  const payload = feedbackBatchSchema.parse({ items });
  return feedbackBatchReceiptSchema.parse(
    await request(`/api/plans/${encodeURIComponent(planId)}/feedback`, {
      method: 'POST',
      body: payload,
    }),
  );
}
