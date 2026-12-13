import type { Task, TaskDetail, TaskSummary } from '@visual-coordinator/contracts';
import {
  ArrowLeftIcon,
  BotIcon,
  CheckCircle2Icon,
  CircleAlertIcon,
  GitBranchIcon,
  MessageSquareTextIcon,
  TerminalIcon,
} from 'lucide-react';
import { Link, useParams } from 'react-router-dom';
import { EmptyState } from '@/components/shared/EmptyState';
import { QueryErrorAlert } from '@/components/shared/QueryErrorAlert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { useTaskQuery } from '../hooks/usePlans';

const STATUS_META: Record<
  Task['status'],
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
> = {
  pending: { label: 'Pendente', variant: 'outline' },
  ready: { label: 'Pronta', variant: 'default' },
  running: { label: 'Executando', variant: 'default' },
  needs_attention: { label: 'Atenção', variant: 'destructive' },
  completed: { label: 'Concluída', variant: 'secondary' },
};

function RelatedTasks({
  title,
  tasks,
  planId,
}: {
  title: string;
  tasks: TaskSummary[];
  planId: string;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <GitBranchIcon className="size-4" />
          {title}
        </CardTitle>
      </CardHeader>
      <CardContent>
        {tasks.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nenhuma tarefa relacionada.</p>
        ) : (
          <div className="flex flex-col gap-2">
            {tasks.map((task) => (
              <Link
                key={task.id}
                to={`/plans/${planId}/tasks/${task.id}`}
                className="flex items-center justify-between gap-3 rounded-lg border p-3 transition-colors hover:bg-accent"
              >
                <span className="line-clamp-2 text-sm font-medium">{task.title}</span>
                <Badge variant={STATUS_META[task.status].variant} className="shrink-0">
                  {STATUS_META[task.status].label}
                </Badge>
              </Link>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}

function ActivityThread({ detail }: { detail: TaskDetail }) {
  const items = [
    ...detail.events.map((event) => ({
      id: `event-${event.id}`,
      date: event.created_at,
      kind: 'event' as const,
      title: event.type,
      message: typeof event.payload.to === 'string' ? `Status: ${event.payload.to}` : null,
    })),
    ...detail.logs.map((log) => ({
      id: `log-${log.id}`,
      date: log.created_at,
      kind: 'log' as const,
      title: log.agent_id || log.level || 'Agente',
      message: log.message,
    })),
  ].sort((left, right) => left.date.localeCompare(right.date));

  return (
    <Card>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          <MessageSquareTextIcon className="size-5" />
          Atividade
        </CardTitle>
        <CardDescription>Logs e eventos registrados durante a execução da tarefa.</CardDescription>
      </CardHeader>
      <CardContent>
        {items.length === 0 ? (
          <EmptyState
            icon={<TerminalIcon className="size-7" />}
            title="Nenhuma atividade registrada"
            description="Os logs enviados pelo agente aparecerão nesta thread."
            className="border-0"
          />
        ) : (
          <ol className="relative ml-2 border-l pl-6">
            {items.map((item) => (
              <li key={item.id} className="relative pb-6 last:pb-0">
                <span className="absolute -left-[31px] top-0 flex size-5 items-center justify-center rounded-full bg-muted text-muted-foreground">
                  {item.kind === 'log' ? (
                    <MessageSquareTextIcon className="size-3" />
                  ) : (
                    <TerminalIcon className="size-3" />
                  )}
                </span>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-sm font-medium">{item.title}</span>
                  <time className="text-xs text-muted-foreground">
                    {new Date(item.date).toLocaleString()}
                  </time>
                </div>
                {item.message ? (
                  <p className="mt-1 whitespace-pre-wrap text-sm text-muted-foreground">
                    {item.message}
                  </p>
                ) : null}
              </li>
            ))}
          </ol>
        )}
      </CardContent>
    </Card>
  );
}

export function TaskDetailPage() {
  const { planId, taskId } = useParams<{ planId: string; taskId: string }>();
  const taskQuery = useTaskQuery(planId, taskId);

  if (taskQuery.isPending) {
    return (
      <div className="flex flex-col gap-6">
        <Skeleton className="h-8 w-2/3" />
        <Skeleton className="h-28 w-full rounded-xl" />
        <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
          <Skeleton className="h-80 rounded-xl" />
          <Skeleton className="h-56 rounded-xl" />
        </div>
      </div>
    );
  }

  if (taskQuery.isError) {
    return (
      <div className="flex flex-col gap-4">
        <QueryErrorAlert
          title="Não foi possível carregar a tarefa"
          error={taskQuery.error}
          onRetry={() => void taskQuery.refetch()}
          isRetrying={taskQuery.isFetching}
        />
        <Button asChild variant="outline" size="sm" className="w-fit">
          <Link to={planId ? `/plans/${planId}` : '/plans'}>
            <ArrowLeftIcon />
            Voltar para o plano
          </Link>
        </Button>
      </div>
    );
  }

  const detail = taskQuery.data;
  if (!detail) {
    return (
      <EmptyState
        icon={<CircleAlertIcon className="size-8" />}
        title="Tarefa não encontrada"
        description="A tarefa solicitada não está disponível."
      />
    );
  }

  const status = STATUS_META[detail.task.status];
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-2">
          <Button asChild variant="ghost" size="sm" className="-ml-3">
            <Link to={`/plans/${detail.plan.id}`}>
              <ArrowLeftIcon />
              {detail.plan.title}
            </Link>
          </Button>
          <h1 className="text-2xl font-semibold tracking-tight">{detail.task.title}</h1>
          <div className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>ID: {detail.task.id}</span>
            {detail.task.assigned_to ? (
              <>
                <span>·</span>
                <span className="flex items-center gap-1">
                  <BotIcon className="size-4" />
                  {detail.task.assigned_to}
                </span>
              </>
            ) : null}
          </div>
        </div>
        <Badge variant={status.variant}>{status.label}</Badge>
      </div>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <div className="flex min-w-0 flex-col gap-6">
          <Card>
            <CardHeader>
              <CardTitle>Descrição da tarefa</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="whitespace-pre-wrap text-sm leading-6">
                {detail.task.spec || 'Sem descrição.'}
              </p>
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <CheckCircle2Icon className="size-5" />
                Resultado
              </CardTitle>
            </CardHeader>
            <CardContent>
              <p className="whitespace-pre-wrap text-sm leading-6">
                {detail.task.result || 'Nenhum resultado registrado.'}
              </p>
            </CardContent>
          </Card>
          <ActivityThread detail={detail} />
        </div>
        <div className="flex flex-col gap-6">
          <RelatedTasks title="Depende de" tasks={detail.dependencies} planId={detail.plan.id} />
          <RelatedTasks
            title="Tarefas dependentes"
            tasks={detail.dependents}
            planId={detail.plan.id}
          />
        </div>
      </div>
    </div>
  );
}
