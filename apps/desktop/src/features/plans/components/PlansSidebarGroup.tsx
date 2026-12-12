import * as React from 'react';
import { AlertCircleIcon, FolderKanbanIcon, LoaderCircleIcon, RefreshCwIcon } from 'lucide-react';
import { Link, useParams } from 'react-router-dom';
import { Button } from '@/components/ui/button';
import {
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarMenuSkeleton,
} from '@/components/ui/sidebar';
import { usePlansQuery } from '../hooks/usePlans';
import { formatElapsed } from './taskTiming';

export function PlansSidebarGroup({ searchQuery = '' }: { searchQuery?: string }) {
  const { planId } = useParams<{ planId: string }>();
  const plansQuery = usePlansQuery();
  const [now, setNow] = React.useState(() => Date.now());
  const normalizedSearch = searchQuery.trim().toLowerCase();
  const plans = plansQuery.data?.plans ?? [];
  const runningTasks = plansQuery.data?.runningTasks ?? [];
  const filteredPlans = normalizedSearch
    ? plans.filter((plan) => plan.title.toLowerCase().includes(normalizedSearch))
    : plans;
  const filteredRunningTasks = normalizedSearch
    ? runningTasks.filter(
        (task) =>
          task.title.toLowerCase().includes(normalizedSearch) ||
          task.plan_title.toLowerCase().includes(normalizedSearch),
      )
    : runningTasks;

  React.useEffect(() => {
    if (runningTasks.length === 0) return undefined;
    const interval = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(interval);
  }, [runningTasks.length]);

  return (
    <SidebarGroup>
      <SidebarGroupContent>
        {plansQuery.isPending ? (
          <SidebarMenu>
            {Array.from({ length: 4 }).map((_, index) => (
              <SidebarMenuItem key={index}>
                <SidebarMenuSkeleton showIcon />
              </SidebarMenuItem>
            ))}
          </SidebarMenu>
        ) : plansQuery.isError ? (
          <div className="flex flex-col gap-2 rounded-md border border-destructive/30 bg-destructive/5 p-2.5 text-xs text-destructive">
            <div className="flex items-center gap-1.5 font-medium">
              <AlertCircleIcon className="size-3.5 shrink-0" />
              <span>Falha ao carregar planos</span>
            </div>
            <Button
              variant="outline"
              size="xs"
              className="w-fit"
              onClick={() => void plansQuery.refetch()}
              disabled={plansQuery.isFetching}
            >
              <RefreshCwIcon className={plansQuery.isFetching ? 'animate-spin' : undefined} />
              Tentar novamente
            </Button>
          </div>
        ) : (
          <>
            <SidebarGroupLabel className="mt-2">
              Executando agora
              {filteredRunningTasks.length > 0 ? ` · ${filteredRunningTasks.length}` : ''}
            </SidebarGroupLabel>
            <SidebarMenu>
              {filteredRunningTasks.length === 0 ? (
                <SidebarMenuItem className="px-2 py-1 text-xs text-muted-foreground">
                  Nenhuma tarefa em execução.
                </SidebarMenuItem>
              ) : (
                filteredRunningTasks.map((task) => (
                  <SidebarMenuItem key={task.id}>
                    <SidebarMenuButton asChild tooltip={`${task.title} · ${task.plan_title}`}>
                      <Link to={`/plans/${task.plan_id}`}>
                        <LoaderCircleIcon className="text-sidebar-primary motion-safe:animate-spin" />
                        <span className="min-w-0">
                          <span className="block truncate">{task.title}</span>
                          <span className="block truncate text-[11px] font-normal text-muted-foreground">
                            {task.plan_title} ·{' '}
                            {task.started_at
                              ? formatElapsed(now - Date.parse(task.started_at))
                              : '00:00:00'}
                          </span>
                        </span>
                      </Link>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))
              )}
            </SidebarMenu>
            <SidebarGroupLabel className="mt-2">Planos</SidebarGroupLabel>
            {filteredPlans.length === 0 ? (
              <p className="px-2 py-1.5 text-xs text-muted-foreground">
                {plans.length === 0 ? 'Nenhum plano criado.' : 'Nenhum plano encontrado.'}
              </p>
            ) : (
              <SidebarMenu>
                {filteredPlans.map((plan) => (
                  <SidebarMenuItem key={plan.id}>
                    <SidebarMenuButton asChild isActive={plan.id === planId} tooltip={plan.title}>
                      <Link to={`/plans/${plan.id}`}>
                        <FolderKanbanIcon />
                        <span className="truncate">{plan.title}</span>
                      </Link>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
              </SidebarMenu>
            )}
          </>
        )}
      </SidebarGroupContent>
    </SidebarGroup>
  );
}
