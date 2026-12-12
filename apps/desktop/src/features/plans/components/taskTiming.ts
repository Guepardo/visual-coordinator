import type { PlanAggregate, Task } from '@visual-coordinator/contracts';

type TaskEvent = PlanAggregate['events'][number];

export type TaskTiming = {
  startedAt: number | null;
  finishedAt: number | null;
};

export function getTaskTiming(task: Task, events: TaskEvent[]): TaskTiming {
  let startedAt: number | null = null;
  let finishedAt: number | null = null;

  for (const event of events
    .filter((candidate) => candidate.task_id === task.id)
    .sort((left, right) => left.created_at.localeCompare(right.created_at))) {
    const timestamp = Date.parse(event.created_at);
    if (Number.isNaN(timestamp)) continue;
    if (event.type === 'task.started') {
      startedAt = timestamp;
      finishedAt = null;
    } else if (event.type === 'task.completed' && startedAt !== null) {
      finishedAt = timestamp;
    }
  }

  return { startedAt, finishedAt };
}

export function formatElapsed(milliseconds: number): string {
  const totalSeconds = Math.max(0, Math.floor(milliseconds / 1000));
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;
  return [hours, minutes, seconds].map((value) => String(value).padStart(2, '0')).join(':');
}
