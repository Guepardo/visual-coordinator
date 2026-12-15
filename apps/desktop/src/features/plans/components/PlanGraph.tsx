import * as React from 'react';
import {
  Background,
  Controls,
  MarkerType,
  ReactFlow,
  useNodesState,
  type Edge,
} from '@xyflow/react';
import type { PlanAggregate } from '@visual-coordinator/contracts';
import dagre from '@dagrejs/dagre';
import '@xyflow/react/dist/style.css';
import { WorkflowIcon } from 'lucide-react';
import { useNavigate } from 'react-router-dom';
import { EmptyState } from '@/components/shared/EmptyState';
import { useTheme } from '@/components/shared/ThemeProvider';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { TaskNode, type TaskFlowNode } from './TaskNode';
import { getTaskTiming } from './taskTiming';

const nodeTypes = { task: TaskNode };
const nodeWidth = 240;
const nodeHeight = 150;

function getLayoutedNodes(nodes: TaskFlowNode[], edges: Edge[]): TaskFlowNode[] {
  const graph = new dagre.graphlib.Graph().setDefaultEdgeLabel(() => ({}));
  graph.setGraph({
    rankdir: 'LR',
    nodesep: 48,
    ranksep: 120,
    marginx: 40,
    marginy: 40,
  });

  for (const node of nodes) {
    graph.setNode(node.id, { width: nodeWidth, height: nodeHeight });
  }
  for (const edge of edges) {
    graph.setEdge(edge.source, edge.target);
  }

  dagre.layout(graph);

  return nodes.map((node) => {
    const layout = graph.node(node.id) as { x: number; y: number };
    return {
      ...node,
      position: {
        x: layout.x - nodeWidth / 2,
        y: layout.y - nodeHeight / 2,
      },
    };
  });
}

export function PlanGraph({ aggregate }: { aggregate: PlanAggregate }) {
  const navigate = useNavigate();
  const { resolvedTheme } = useTheme();
  const [now, setNow] = React.useState(() => Date.now());
  const [nodes, setNodes, onNodesChange] = useNodesState<TaskFlowNode>([]);
  React.useEffect(() => {
    const hasRunningTask = aggregate.tasks.some((task) => task.status === 'running');
    if (!hasRunningTask) return undefined;
    const interval = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(interval);
  }, [aggregate.tasks]);

  const { baseNodes, edges } = React.useMemo(() => {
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

    const baseNodes: TaskFlowNode[] = aggregate.tasks.map((task) => ({
      id: task.id,
      type: 'task',
      position: { x: 0, y: 0 },
      zIndex: 1,
      data: {
        task,
        dependencyCount: dependenciesByTask.get(task.id)?.length ?? 0,
        dependentCount: dependentsByTask.get(task.id)?.length ?? 0,
        ...getTaskTiming(task, aggregate.events),
        now,
      },
    }));
    const edges: Edge[] = aggregate.dependencies.map((dependency) => ({
      id: `${dependency.depends_on_task_id}-${dependency.task_id}`,
      source: dependency.depends_on_task_id,
      target: dependency.task_id,
      type: 'smoothstep',
      animated:
        aggregate.tasks.find((task) => task.id === dependency.task_id)?.status === 'running',
      markerEnd: { type: MarkerType.ArrowClosed, color: 'var(--muted-foreground)' },
      style: { stroke: 'var(--muted-foreground)', strokeWidth: 1.5 },
    }));

    return { baseNodes, edges };
  }, [aggregate.dependencies, aggregate.events, aggregate.tasks, now]);

  React.useEffect(() => {
    const layoutedNodes = getLayoutedNodes(baseNodes, edges);
    setNodes((currentNodes) => {
      const positionsById = new Map(currentNodes.map((node) => [node.id, node.position]));
      return layoutedNodes.map((node) => ({
        ...node,
        position: positionsById.get(node.id) ?? node.position,
      }));
    });
  }, [baseNodes, edges, setNodes]);

  if (aggregate.tasks.length === 0) {
    return (
      <EmptyState
        icon={<WorkflowIcon className="size-8" />}
        title="Nenhuma tarefa neste plano"
        description="As tarefas cadastradas aparecerão aqui organizadas pelo grafo de dependências."
      />
    );
  }

  return (
    <Card className="overflow-hidden py-0">
      <CardHeader className="border-b py-3">
        <CardTitle>Grafo de tarefas</CardTitle>
        <CardDescription>Arraste os cartões e use o mouse para navegar pelo DAG.</CardDescription>
      </CardHeader>
      <CardContent className="h-[560px] p-0">
        <ReactFlow
          nodes={nodes}
          edges={edges}
          nodeTypes={nodeTypes}
          colorMode={resolvedTheme}
          fitView
          fitViewOptions={{ padding: 0.2 }}
          minZoom={0.25}
          nodesDraggable
          nodesConnectable={false}
          onNodesChange={onNodesChange}
          onNodeClick={(_, node) => navigate(`/plans/${aggregate.plan.id}/tasks/${node.id}`)}
        >
          <Background color="var(--border)" gap={24} size={1} />
          <Controls showInteractive={false} />
        </ReactFlow>
      </CardContent>
    </Card>
  );
}
