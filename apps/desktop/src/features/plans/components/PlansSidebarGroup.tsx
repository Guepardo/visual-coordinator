import { AlertCircleIcon, FolderKanbanIcon, RefreshCwIcon } from 'lucide-react';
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

export function PlansSidebarGroup({ searchQuery = '' }: { searchQuery?: string }) {
  const { planId } = useParams<{ planId: string }>();
  const plansQuery = usePlansQuery();
  const normalizedSearch = searchQuery.trim().toLowerCase();
  const plans = plansQuery.data ?? [];
  const filteredPlans = normalizedSearch
    ? plans.filter((plan) => plan.title.toLowerCase().includes(normalizedSearch))
    : plans;

  return (
    <SidebarGroup>
      <SidebarGroupLabel>Planos</SidebarGroupLabel>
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
        ) : filteredPlans.length === 0 ? (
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
      </SidebarGroupContent>
    </SidebarGroup>
  );
}
