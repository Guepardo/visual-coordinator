import { FolderKanbanIcon } from 'lucide-react';
import { Link } from 'react-router-dom';
import { EmptyState } from '@/components/shared/EmptyState';
import { QueryErrorAlert } from '@/components/shared/QueryErrorAlert';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { PlanStatusBadge } from '../components/PlanStatusBadge';
import { usePlansQuery } from '../hooks/usePlans';

export function PlansOverviewPage() {
  const plansQuery = usePlansQuery();

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Planos</h1>
        <p className="text-sm text-muted-foreground">
          Selecione um plano na barra lateral ou abaixo para acompanhar o grafo de tarefas e
          eventos.
        </p>
      </div>

      {plansQuery.isPending ? (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {Array.from({ length: 3 }).map((_, index) => (
            <Card key={index}>
              <CardHeader>
                <div className="flex items-center justify-between gap-2">
                  <Skeleton className="h-5 w-36" />
                  <Skeleton className="h-5 w-16 rounded-full" />
                </div>
                <Skeleton className="h-4 w-full" />
              </CardHeader>
              <CardContent>
                <Skeleton className="h-3 w-28" />
              </CardContent>
            </Card>
          ))}
        </div>
      ) : plansQuery.isError ? (
        <QueryErrorAlert
          title="Não foi possível carregar os planos"
          error={plansQuery.error}
          onRetry={() => void plansQuery.refetch()}
          isRetrying={plansQuery.isFetching}
        />
      ) : plansQuery.data.plans.length === 0 ? (
        <EmptyState
          icon={<FolderKanbanIcon className="size-8" />}
          title="Nenhum plano criado"
          description="Crie um plano usando o CLI para acompanhar suas tarefas e dependências por aqui."
        />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {plansQuery.data.plans.map((plan) => (
            <Link key={plan.id} to={`/plans/${plan.id}`} className="group block">
              <Card className="h-full transition-colors group-hover:bg-accent/40">
                <CardHeader>
                  <div className="flex items-start justify-between gap-2">
                    <CardTitle className="line-clamp-1">{plan.title}</CardTitle>
                    <PlanStatusBadge status={plan.status} />
                  </div>
                  <CardDescription className="line-clamp-2">
                    {plan.description || 'Sem descrição'}
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  <p className="text-xs text-muted-foreground">
                    Atualizado em {new Date(plan.updated_at).toLocaleString()}
                  </p>
                </CardContent>
              </Card>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
