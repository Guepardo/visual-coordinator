import { afterEach, describe, expect, it } from 'bun:test';
import {
  approvePlan,
  getPlanDocument,
  getPlanFeedback,
  planDocumentEventsUrl,
  PlansApiError,
  sendFeedbackBatch,
} from './plans';

const originalFetch = globalThis.fetch;

interface RecordedCall {
  url: string;
  init?: RequestInit;
}

function mockFetch(
  handler: (url: string, init?: RequestInit) => Response | Promise<Response>,
): RecordedCall[] {
  const calls: RecordedCall[] = [];
  globalThis.fetch = (async (input: RequestInfo | URL, init?: RequestInit) => {
    const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
    calls.push({ url, init });
    return handler(url, init);
  }) as typeof fetch;
  return calls;
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

const documentFixture = {
  plan_id: 'plan-1',
  revision: 2,
  review_state: 'planning',
  submitted_revision: null,
  approved_revision: null,
  updated_at: '2026-12-23T22:00:00Z',
  updated_by: 'agent-1',
  markdown: '# Plano\n\nTexto',
  sections: [
    {
      id: 'sec_1',
      position: 0,
      level: 1,
      heading: 'Plano',
      body_markdown: 'Texto',
    },
  ],
};

const feedbackFixture = {
  id: 'fb-1',
  plan_id: 'plan-1',
  batch_id: 'batch-1',
  revision: 2,
  section_id: 'sec_1',
  section_heading: 'Plano',
  excerpt: 'Texto',
  comment: 'Detalhar',
  status: 'open',
  resolution_note: '',
  addressed_by: '',
  created_at: '2026-12-23T22:01:00Z',
  addressed_at: null,
};

afterEach(() => {
  globalThis.fetch = originalFetch;
});

describe('plans services', () => {
  it('fetches and validates the plan document', async () => {
    const calls = mockFetch(() => jsonResponse(documentFixture));

    const document = await getPlanDocument('plan/1');

    expect(calls).toHaveLength(1);
    expect(calls[0].url).toBe('http://127.0.0.1:4317/api/plans/plan%2F1/document');
    expect(calls[0].init?.method).toBe('GET');
    expect(document.revision).toBe(2);
    expect(document.sections[0].heading).toBe('Plano');
  });

  it('builds the centralized document events URL', () => {
    expect(planDocumentEventsUrl('plan/1')).toBe(
      'http://127.0.0.1:4317/api/plans/plan%2F1/document/events',
    );
  });

  it('preserves conflict envelope details and current revision', async () => {
    mockFetch(() =>
      jsonResponse(
        {
          error: {
            code: 'conflict',
            message: 'current revision is 3',
            current_revision: 3,
          },
        },
        409,
      ),
    );

    let caught: unknown;
    try {
      await approvePlan('plan-1', 2);
    } catch (error) {
      caught = error;
    }

    expect(caught).toBeInstanceOf(PlansApiError);
    const apiError = caught as PlansApiError;
    expect(apiError.status).toBe(409);
    expect(apiError.code).toBe('conflict');
    expect(apiError.message).toBe('current revision is 3');
    expect(apiError.currentRevision).toBe(3);
    expect(apiError.current_revision).toBe(3);
    expect(apiError.isConflict).toBe(true);
  });

  it('falls back to the HTTP status message when the envelope is absent', async () => {
    mockFetch(() => new Response('not json', { status: 503 }));

    let caught: unknown;
    try {
      await getPlanFeedback('plan-1');
    } catch (error) {
      caught = error;
    }

    expect(caught).toBeInstanceOf(PlansApiError);
    const apiError = caught as PlansApiError;
    expect(apiError.status).toBe(503);
    expect(apiError.code).toBe('http_error');
    expect(apiError.message).toBe('Backend returned 503');
    expect(apiError.currentRevision).toBeNull();
  });

  it('fetches and validates plan feedback', async () => {
    const calls = mockFetch(() => jsonResponse({ items: [feedbackFixture] }));

    const feedback = await getPlanFeedback('plan-1');

    expect(calls[0].url).toBe('http://127.0.0.1:4317/api/plans/plan-1/feedback');
    expect(feedback.items).toHaveLength(1);
    expect(feedback.items[0].comment).toBe('Detalhar');
  });

  it('sends the approval receipt payload and parses the receipt', async () => {
    const calls = mockFetch(() => jsonResponse({ revision: 3 }));

    const receipt = await approvePlan('plan-1', 3);

    expect(calls[0].url).toBe('http://127.0.0.1:4317/api/plans/plan-1/document/approve');
    expect(calls[0].init?.method).toBe('POST');
    expect(JSON.parse(String(calls[0].init?.body))).toEqual({ revision: 3 });
    expect(receipt.revision).toBe(3);
  });

  it('validates and sends a feedback batch, then parses the batch receipt', async () => {
    const calls = mockFetch(() =>
      jsonResponse(
        {
          batch_id: 'batch-1',
          revision: 2,
          items: [feedbackFixture],
        },
        201,
      ),
    );

    const result = await sendFeedbackBatch('plan-1', [
      { section_id: 'sec_1', excerpt: 'Texto', comment: 'Detalhar' },
    ]);

    expect(calls[0].url).toBe('http://127.0.0.1:4317/api/plans/plan-1/feedback');
    expect(calls[0].init?.method).toBe('POST');
    expect(JSON.parse(String(calls[0].init?.body))).toEqual({
      items: [{ section_id: 'sec_1', excerpt: 'Texto', comment: 'Detalhar' }],
    });
    expect(result.batch_id).toBe('batch-1');
    expect(result.revision).toBe(2);
    expect(result.items[0].id).toBe('fb-1');
  });

  it('rejects invalid feedback batches before calling the backend', async () => {
    const calls = mockFetch(() => jsonResponse({}));

    await expect(sendFeedbackBatch('plan-1', [])).rejects.toThrow();
    expect(calls).toHaveLength(0);
  });
});
