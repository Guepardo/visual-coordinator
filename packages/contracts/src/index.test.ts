import { describe, expect, it } from 'vitest';
import {
  documentReceiptSchema,
  documentRevisionEventSchema,
  feedbackBatchSchema,
  feedbackInputSchema,
  healthResponseSchema,
  planAggregateSchema,
  planDocumentSchema,
  planFeedbackListSchema,
  planFeedbackSchema,
  planSectionSchema,
  planStatusSchema,
  plansResponseSchema,
  reviewStateSchema,
  taskDetailSchema,
} from './index';

describe('health contract', () => {
  it('accepts the backend response', () => {
    expect(healthResponseSchema.parse({ status: 'ok' })).toEqual({ status: 'ok' });
  });
});

describe('plan contracts', () => {
  const plan = {
    id: 'p1',
    title: 'MVP',
    description: '',
    status: 'draft',
    created_at: 'now',
    updated_at: 'now',
  };
  it('accepts plan list and aggregate responses', () => {
    expect(plansResponseSchema.parse({ plans: [plan], running_tasks: [] }).plans).toHaveLength(1);
    expect(
      planAggregateSchema.parse({ plan, tasks: [], dependencies: [], events: [] }).tasks,
    ).toEqual([]);
  });

  it('accepts task detail responses with logs and relationships', () => {
    const task = {
      id: 't1',
      plan_id: 'p1',
      title: 'Implementar tela',
      spec: 'Detalhes',
      result: '',
      assigned_to: 'agent-1',
      status: 'running',
      position: 0,
      created_at: 'now',
      updated_at: 'now',
      completed_at: null,
    };
    const detail = taskDetailSchema.parse({
      task,
      plan: { id: 'p1', title: 'MVP' },
      dependencies: [],
      dependents: [],
      logs: [
        {
          id: 'l1',
          task_id: 't1',
          level: 'info',
          message: 'Executando',
          agent_id: 'agent-1',
          metadata: {},
          created_at: 'now',
        },
      ],
      events: [],
    });
    expect(detail.logs).toHaveLength(1);
  });
});

describe('planning document contracts', () => {
  const section = {
    id: 'sec_1',
    position: 0,
    level: 1,
    heading: 'Objetivo',
    body_markdown: 'Entregar o documento.',
  };
  const document = {
    plan_id: 'p1',
    revision: 1,
    review_state: 'planning',
    submitted_revision: null,
    approved_revision: null,
    updated_at: 'now',
    updated_by: 'agent-1',
    markdown: '# Objetivo\n\nEntregar o documento.',
    sections: [section],
  };
  const feedback = {
    id: 'fb_1',
    plan_id: 'p1',
    batch_id: 'batch_1',
    revision: 1,
    section_id: null,
    section_heading: '',
    excerpt: '',
    comment: 'Ajustar escopo.',
    status: 'open',
    resolution_note: '',
    addressed_by: '',
    created_at: 'now',
    addressed_at: null,
  };

  it('keeps planStatusSchema restricted to the plan lifecycle', () => {
    for (const status of ['draft', 'active', 'completed', 'cancelled']) {
      expect(planStatusSchema.safeParse(status).success).toBe(true);
    }
    for (const status of ['planning', 'in_review', 'approved']) {
      expect(planStatusSchema.safeParse(status).success).toBe(false);
    }
  });

  it('accepts known review states and rejects unknown ones', () => {
    for (const state of ['planning', 'in_review', 'approved']) {
      expect(reviewStateSchema.parse(state)).toBe(state);
    }
    expect(reviewStateSchema.safeParse('draft').success).toBe(false);
    expect(reviewStateSchema.safeParse('rejected').success).toBe(false);
  });

  it('accepts valid sections at level boundaries', () => {
    expect(planSectionSchema.parse({ ...section, level: 0 }).level).toBe(0);
    expect(planSectionSchema.parse({ ...section, level: 6 }).level).toBe(6);
  });

  it('rejects invalid sections', () => {
    expect(planSectionSchema.safeParse({ ...section, level: -1 }).success).toBe(false);
    expect(planSectionSchema.safeParse({ ...section, level: 7 }).success).toBe(false);
    expect(planSectionSchema.safeParse({ ...section, level: 1.5 }).success).toBe(false);
    expect(planSectionSchema.safeParse({ ...section, position: -1 }).success).toBe(false);
    expect(planSectionSchema.safeParse({ ...section, heading: undefined }).success).toBe(false);
    expect(planSectionSchema.safeParse({ ...section, body_markdown: undefined }).success).toBe(
      false,
    );
  });

  it('accepts a document with nullable revisions and empty sections', () => {
    expect(planDocumentSchema.parse(document).sections).toHaveLength(1);
    expect(planDocumentSchema.parse({ ...document, revision: 0, sections: [] }).revision).toBe(0);
    const reviewed = planDocumentSchema.parse({
      ...document,
      review_state: 'in_review',
      submitted_revision: 1,
      approved_revision: null,
    });
    expect(reviewed.submitted_revision).toBe(1);
    expect(reviewed.approved_revision).toBeNull();
    expect(
      planDocumentSchema.parse({
        ...document,
        review_state: 'approved',
        submitted_revision: 2,
        approved_revision: 2,
      }).approved_revision,
    ).toBe(2);
  });

  it('rejects invalid documents', () => {
    expect(planDocumentSchema.safeParse({ ...document, review_state: 'draft' }).success).toBe(
      false,
    );
    expect(planDocumentSchema.safeParse({ ...document, revision: -1 }).success).toBe(false);
    expect(planDocumentSchema.safeParse({ ...document, revision: 1.5 }).success).toBe(false);
    expect(planDocumentSchema.safeParse({ ...document, submitted_revision: -1 }).success).toBe(
      false,
    );
    expect(planDocumentSchema.safeParse({ ...document, approved_revision: '1' }).success).toBe(
      false,
    );
    expect(planDocumentSchema.safeParse({ ...document, markdown: undefined }).success).toBe(false);
    expect(planDocumentSchema.safeParse({ ...document, sections: undefined }).success).toBe(false);
    expect(
      planDocumentSchema.safeParse({ ...document, sections: [{ ...section, level: 9 }] }).success,
    ).toBe(false);
  });

  it('accepts valid feedback, including null section and addressed fields', () => {
    expect(planFeedbackSchema.parse(feedback).section_id).toBeNull();
    const addressed = planFeedbackSchema.parse({
      ...feedback,
      section_id: 'sec_1',
      section_heading: 'Objetivo',
      excerpt: 'Entregar',
      status: 'addressed',
      resolution_note: 'Ajustado',
      addressed_by: 'agent-1',
      addressed_at: 'later',
    });
    expect(addressed.status).toBe('addressed');
    expect(addressed.section_id).toBe('sec_1');
  });

  it('rejects invalid feedback', () => {
    expect(planFeedbackSchema.safeParse({ ...feedback, status: 'resolved' }).success).toBe(false);
    expect(planFeedbackSchema.safeParse({ ...feedback, comment: '' }).success).toBe(false);
    expect(planFeedbackSchema.safeParse({ ...feedback, revision: -1 }).success).toBe(false);
    expect(planFeedbackSchema.safeParse({ ...feedback, section_id: 1 }).success).toBe(false);
    expect(planFeedbackSchema.safeParse({ ...feedback, addressed_at: undefined }).success).toBe(
      false,
    );
    expect(planFeedbackSchema.safeParse({ ...feedback, batch_id: undefined }).success).toBe(false);
  });

  it('validates feedback lists', () => {
    expect(planFeedbackListSchema.parse({ items: [] }).items).toEqual([]);
    expect(planFeedbackListSchema.parse({ items: [feedback] }).items).toHaveLength(1);
    expect(
      planFeedbackListSchema.safeParse({ items: [{ ...feedback, comment: '' }] }).success,
    ).toBe(false);
    expect(planFeedbackListSchema.safeParse({ items: undefined }).success).toBe(false);
  });

  it('accepts valid feedback inputs and rejects missing comments', () => {
    expect(feedbackInputSchema.parse({ comment: 'Comentário' }).section_id).toBeUndefined();
    expect(feedbackInputSchema.parse({ section_id: null, comment: 'Geral' }).section_id).toBeNull();
    const input = feedbackInputSchema.parse({
      section_id: 'sec_1',
      excerpt: 'trecho',
      comment: 'Ajustar',
    });
    expect(input.excerpt).toBe('trecho');
    expect(feedbackInputSchema.safeParse({ comment: '' }).success).toBe(false);
    expect(feedbackInputSchema.safeParse({ section_id: 'sec_1' }).success).toBe(false);
    expect(feedbackInputSchema.safeParse({ comment: 'ok', section_id: 1 }).success).toBe(false);
  });

  it('validates feedback batch size boundaries', () => {
    const item = { comment: 'ok' };
    expect(feedbackBatchSchema.parse({ items: [item] }).items).toHaveLength(1);
    expect(
      feedbackBatchSchema.parse({ items: Array.from({ length: 50 }, () => item) }).items,
    ).toHaveLength(50);
    expect(feedbackBatchSchema.safeParse({ items: [] }).success).toBe(false);
    expect(
      feedbackBatchSchema.safeParse({ items: Array.from({ length: 51 }, () => item) }).success,
    ).toBe(false);
    expect(feedbackBatchSchema.safeParse({ items: [{}] }).success).toBe(false);
  });

  it('validates mutation receipts and revision events', () => {
    expect(documentReceiptSchema.parse({ revision: 2 }).section_id).toBeUndefined();
    expect(documentReceiptSchema.parse({ revision: 2, section_id: 'sec_1' }).section_id).toBe(
      'sec_1',
    );
    expect(documentReceiptSchema.safeParse({}).success).toBe(false);
    expect(documentReceiptSchema.safeParse({ revision: -1 }).success).toBe(false);
    expect(documentReceiptSchema.safeParse({ revision: 1.5 }).success).toBe(false);

    expect(documentRevisionEventSchema.parse({ revision: 0 }).revision).toBe(0);
    expect(documentRevisionEventSchema.parse({ revision: 3 }).revision).toBe(3);
    expect(documentRevisionEventSchema.safeParse({}).success).toBe(false);
    expect(documentRevisionEventSchema.safeParse({ revision: -1 }).success).toBe(false);
    expect(documentRevisionEventSchema.safeParse({ revision: '3' }).success).toBe(false);
    expect(documentRevisionEventSchema.safeParse({ revision: 3.2 }).success).toBe(false);
  });
});
