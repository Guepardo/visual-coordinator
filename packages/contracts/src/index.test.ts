import { describe, expect, it } from 'vitest';
import { healthResponseSchema, planAggregateSchema, plansResponseSchema } from './index';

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
});
