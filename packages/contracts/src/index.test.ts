import { describe, expect, it } from 'vitest';
import {
  healthResponseSchema,
  planAggregateSchema,
  taskDetailSchema,
  plansResponseSchema,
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
