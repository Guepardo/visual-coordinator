import { Background, Controls, ReactFlow, type Edge, type Node } from '@xyflow/react';
import type { PlanAggregate, Task } from '@visual-coordinator/contracts';
import '@xyflow/react/dist/style.css';
import { WorkflowIcon } from 'lucide-react';
import { EmptyState } from '@/components/shared/EmptyState';
import { useTheme } from '@/components/shared/ThemeProvider';
import { Card, CardContent } from '@/components/ui/card';

const TASK_STATUS_COLORS: Record<Task['status'], string> = {
  completed: '#16a34a',
  running: '#2563eb',
  needs_attention: '#e11d48',
  ready: '#d97706',
  pending: 'var(--border)',
};

export function PlanGraph({ aggregate }: { aggregate: PlanAggregate }) {
  const { resolvedTheme } = useTheme();

  if (aggregate.tasks.length === 0) {
    return (
      <EmptyState
        icon={<WorkflowIcon className="size-8" />}
        title="Nenhuma tarefa neste plano"
        description="As tarefas cadastradas aparecerão aqui organizadas pelo grafo de dependências."
      />
    );
  }

  const nodes: Node[] = aggregate.tasks.map((task, index) => ({
    id: task.id,
    position: { x: (index % 3) * 280, y: Math.floor(index / 3) * 150 },
    data: { label: `${task.title}\n${task.status}` },
    style: {
      background: 'var(--card)',
      border: `2px solid ${TASK_STATUS_COLORS[task.status]}`,
      borderRadius: 'var(--radius)',
      color: 'var(--card-foreground)',
      padding: 16,
      width: 230,
      fontSize: 13,
      whiteSpace: 'pre-line',
    },
  }));

  const edges: Edge[] = aggregate.dependencies.map((dependency) => ({
    id: `${dependency.depends_on_task_id}-${dependency.task_id}`,
    source: dependency.depends_on_task_id,
    target: dependency.task_id,
    style: { stroke: 'var(--muted-foreground)' },
  }));

  return (
    <Card className="overflow-hidden py-0">
      <CardContent className="h-[520px] p-0">
        <ReactFlow nodes={nodes} edges={edges} colorMode={resolvedTheme} fitView>
          <Background color="var(--border)" />
          <Controls />
        </ReactFlow>
      </CardContent>
    </Card>
  );
}
