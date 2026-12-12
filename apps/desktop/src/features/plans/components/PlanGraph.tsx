import { Background, Controls, ReactFlow, type Edge, type Node } from '@xyflow/react';
import type { PlanAggregate } from '@visual-coordinator/contracts';
import '@xyflow/react/dist/style.css';

function statusColor(status: string): string {
  if (status === 'completed') return '#34d399';
  if (status === 'running') return '#60a5fa';
  if (status === 'needs_attention') return '#fb7185';
  if (status === 'ready') return '#fbbf24';
  return '#94a3b8';
}

export function PlanGraph({ aggregate }: { aggregate: PlanAggregate }) {
  const nodes: Node[] = aggregate.tasks.map((task, index) => ({
    id: task.id,
    position: { x: (index % 3) * 280, y: Math.floor(index / 3) * 150 },
    data: { label: `${task.title}\n${task.status}` },
    style: {
      background: '#0f172a',
      border: `2px solid ${statusColor(task.status)}`,
      borderRadius: 12,
      color: '#f8fafc',
      padding: 16,
      width: 230,
    },
  }));
  const edges: Edge[] = aggregate.dependencies.map((dependency) => ({
    id: `${dependency.depends_on_task_id}-${dependency.task_id}`,
    source: dependency.depends_on_task_id,
    target: dependency.task_id,
    style: { stroke: '#64748b' },
  }));
  return (
    <div className="h-[560px] overflow-hidden rounded-xl border border-slate-800 bg-slate-950">
      <ReactFlow nodes={nodes} edges={edges} fitView>
        <Background color="#1e293b" />
        <Controls />
      </ReactFlow>
    </div>
  );
}
