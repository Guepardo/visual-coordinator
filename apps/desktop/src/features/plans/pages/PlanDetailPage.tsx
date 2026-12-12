import { ArrowLeftIcon, FileQuestionIcon } from 'lucide-react';
import { Link, useParams } from 'react-router-dom';
import { EmptyState } from '@/components/shared/EmptyState';
import { QueryErrorAlert } from '@/components/shared/QueryErrorAlert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { PlanEventsCard } from '../components/PlanEventsCard';
import { PlanGraph } from '../components/PlanGraph';
import { PlanStatusBadge } from '../components/PlanStatusBadge';
import { usePlanQuery } from '../hooks/usePlans';

export function PlanDetailPage() {
  const { planId } = useParams<{ planId: string }>();
  const aggregateQuery = usePlanQuery(planId);

  if (aggregateQuery.isPending) {
    return (
      <div className="flex flex-col gap-6">
        <div className="flex items-start justify-between gap-4">
          <div className="space-y-2">
            <Skeleton className="h-7 w-64" />
            <Skeleton className="h-4 w-96 max-w-full" />
          </div>
          <Skeleton className="h-6 w-20 rounded-full" />
        </div>
        <Skeleton className="h-[520px] w-full rounded-xl" />
        <Card>
          <CardHeader>
            <Skeleton className="h-5 w-24" />
          </CardHeader>
          <CardContent className="space-y-3">
            <Skeleton className="h-4 w-full" />
            <Skeleton className="h-4 w-5/6" />
            <Skeleton className="h-4 w-2/3" />
          </CardContent>
        </Card>
      </div>
    );
  }

  if (aggregateQuery.isError) {
    return (
      <div className="flex flex-col gap-4">
        <QueryErrorAlert
          title="Não foi possível consultar o plano"
          error={aggregateQuery.error}
          onRetry={() => void aggregateQuery.refetch()}
          isRetrying={aggregateQuery.isFetching}
        />
        <div>
          <Button asChild variant="outline" size="sm">
            <Link to="/plans">
              <ArrowLeftIcon />
              Voltar para planos
            </Link>
          </Button>
        </div>
      </div>
    );
  }

  const aggregate = aggregateQuery.data;
  if (!aggregate) {
    return (
      <EmptyState
        icon={<FileQuestionIcon className="size-8" />}
        title="Plano não encontrado"
        description="O plano solicitado não está disponível ou foi removido."
        action={
          <Button asChild variant="outline" size="sm">
            <Link to="/plans">Voltar para planos</Link>
          </Button>
        }
      />
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-semibold tracking-tight">{aggregate.plan.title}</h1>
          <p className="text-sm text-muted-foreground">
            {aggregate.plan.description || 'Sem descrição'}
          </p>
        </div>
        <PlanStatusBadge status={aggregate.plan.status} />
      </div>

      <PlanGraph aggregate={aggregate} />

      <PlanEventsCard events={aggregate.events} />
    </div>
  );
}
