import type { Node, NodeProps } from '@xyflow/react';
import { Handle, Position } from '@xyflow/react';
import type { Task } from '@visual-coordinator/contracts';
import { CheckCircle2Icon, CircleAlertIcon, CircleDotIcon, CircleIcon } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { cn } from '@/lib/utils';
import { formatElapsed } from './taskTiming';

export type TaskNodeData = {
  task: Task;
  dependencyCount: number;
  dependentCount: number;
  startedAt: number | null;
  finishedAt: number | null;
  now: number;
};
export type TaskFlowNode = Node<TaskNodeData, 'task'>;

const STATUS_META: Record<
  Task['status'],
  { label: string; icon: typeof CircleIcon; className: string }
> = {
  pending: { label: 'Pendente', icon: CircleIcon, className: 'text-muted-foreground' },
  ready: { label: 'Pronta', icon: CircleDotIcon, className: 'text-chart-4' },
  running: { label: 'Executando', icon: CircleDotIcon, className: 'text-sidebar-primary' },
  needs_attention: { label: 'Atenção', icon: CircleAlertIcon, className: 'text-destructive' },
  completed: { label: 'Concluída', icon: CheckCircle2Icon, className: 'text-chart-2' },
};

export function TaskNode({ data, selected }: NodeProps<TaskFlowNode>) {
  const meta = STATUS_META[data.task.status];
  const StatusIcon = meta.icon;
  return (
    <div
      className={cn(
        'relative min-w-60 rounded-xl border bg-card p-3 text-card-foreground shadow-sm transition-shadow hover:shadow-md',
        selected && 'ring-2 ring-ring ring-offset-2 ring-offset-background',
        data.task.status === 'running' && 'border-sidebar-primary/70',
      )}
    >
      <Handle
        type="target"
        position={Position.Left}
        className="!size-2 !border-2 !border-card !bg-muted-foreground"
      />
      <div className="flex items-start gap-2">
        <StatusIcon className={cn('mt-0.5 size-4 shrink-0', meta.className)} />
        <p className="line-clamp-2 text-sm font-medium leading-5">{data.task.title}</p>
      </div>
      <div className="mt-3 flex items-center justify-between gap-2">
        <Badge variant="outline" className="text-[10px]">
          {meta.label}
        </Badge>
        <span className="text-[10px] text-muted-foreground">
          {data.dependencyCount} dep. · {data.dependentCount} seg.
        </span>
      </div>
      {data.startedAt !== null ? (
        <p className="mt-2 font-mono text-[11px] text-muted-foreground">
          {data.task.status === 'completed' && data.finishedAt !== null ? 'Levou' : 'Em execução'}{' '}
          {formatElapsed((data.finishedAt ?? data.now) - data.startedAt)}
        </p>
      ) : null}
      {data.task.assigned_to ? (
        <p className="mt-2 truncate text-[11px] text-muted-foreground">
          agente: {data.task.assigned_to}
        </p>
      ) : null}
      <Handle
        type="source"
        position={Position.Right}
        className="!size-2 !border-2 !border-card !bg-muted-foreground"
      />
    </div>
  );
}
