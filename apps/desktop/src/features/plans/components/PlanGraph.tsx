import * as React from 'react';
import { Background, Controls, MarkerType, ReactFlow, type Edge } from '@xyflow/react';
import type { PlanAggregate } from '@visual-coordinator/contracts';
import '@xyflow/react/dist/style.css';
import { WorkflowIcon } from 'lucide-react';
import { EmptyState } from '@/components/shared/EmptyState';
import { useTheme } from '@/components/shared/ThemeProvider';
import { Card, CardContent } from '@/components/ui/card';
import { TaskNode, type TaskFlowNode } from './TaskNode';
import { getTaskTiming } from './taskTiming';

const nodeTypes = { task: TaskNode };

function getTaskLevel(
  taskId: string,
  dependenciesByTask: Map<string, string[]>,
  visiting = new Set<string>(),
): number {
  if (visiting.has(taskId)) return 0;
  const dependencies = dependenciesByTask.get(taskId) ?? [];
  if (dependencies.length === 0) return 0;
  const nextVisiting = new Set(visiting).add(taskId);
  return (
    Math.max(...dependencies.map((id) => getTaskLevel(id, dependenciesByTask, nextVisiting))) + 1
  );
}

export function PlanGraph({ aggregate }: { aggregate: PlanAggregate }) {
  const { resolvedTheme } = useTheme();
  const [now, setNow] = React.useState(() => Date.now());
  React.useEffect(() => {
    const hasRunningTask = aggregate.tasks.some((task) => task.status === 'running');
    if (!hasRunningTask) return undefined;
    const interval = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(interval);
  }, [aggregate.tasks]);

  if (aggregate.tasks.length === 0) {
    return (
      <EmptyState
        icon={<WorkflowIcon className="size-8" />}
        title="Nenhuma tarefa neste plano"
        description="As tarefas cadastradas aparecerão aqui organizadas pelo grafo de dependências."
      />
    );
  }

  const dependenciesByTask = new Map<string, string[]>();
  const dependentsByTask = new Map<string, string[]>();
  for (const dependency of aggregate.dependencies) {
    dependenciesByTask.set(dependency.task_id, [
      ...(dependenciesByTask.get(dependency.task_id) ?? []),
      dependency.depends_on_task_id,
    ]);
    dependentsByTask.set(dependency.depends_on_task_id, [
      ...(dependentsByTask.get(dependency.depends_on_task_id) ?? []),
      dependency.task_id,
    ]);
  }

  const levels = new Map<string, number>();
  for (const task of aggregate.tasks)
    levels.set(task.id, getTaskLevel(task.id, dependenciesByTask));
  const levelCounts = new Map<number, number>();
  const nodes: TaskFlowNode[] = aggregate.tasks.map((task) => {
    const level = levels.get(task.id) ?? 0;
    const row = levelCounts.get(level) ?? 0;
    levelCounts.set(level, row + 1);
    return {
      id: task.id,
      type: 'task',
      position: { x: level * 340, y: row * 180 },
      data: {
        task,
        dependencyCount: dependenciesByTask.get(task.id)?.length ?? 0,
        dependentCount: dependentsByTask.get(task.id)?.length ?? 0,
        ...getTaskTiming(task, aggregate.events),
        now,
      },
    };
  });
  const edges: Edge[] = aggregate.dependencies.map((dependency) => ({
    id: `${dependency.depends_on_task_id}-${dependency.task_id}`,
    source: dependency.depends_on_task_id,
    target: dependency.task_id,
    type: 'smoothstep',
    animated: aggregate.tasks.find((task) => task.id === dependency.task_id)?.status === 'running',
    markerEnd: { type: MarkerType.ArrowClosed, color: 'var(--muted-foreground)' },
    style: { stroke: 'var(--muted-foreground)', strokeWidth: 1.5 },
  }));

  return (
    <Card className="overflow-hidden py-0">
      <CardContent className="h-[560px] p-0">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          nodeTypes={nodeTypes}
          colorMode={resolvedTheme}
          fitView
          fitViewOptions={{ padding: 0.2 }}
          minZoom={0.25}
          nodesDraggable={false}
        >
          <Background color="var(--border)" gap={24} size={1} />
          <Controls showInteractive={false} />
        </ReactFlow>
      </CardContent>
    </Card>
  );
}
