import { ArrowLeftIcon, FileQuestionIcon } from 'lucide-react';
import { Link, useParams } from 'react-router-dom';
import { EmptyState } from '@/components/shared/EmptyState';
import { QueryErrorAlert } from '@/components/shared/QueryErrorAlert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';
import { PlanDocumentWorkspace } from '../components/PlanDocumentWorkspace';
import { usePlanQuery } from '../hooks/usePlans';

export function PlanDetailPage() {
  const { planId } = useParams<{ planId: string }>();
  const aggregateQuery = usePlanQuery(planId);

  if (aggregateQuery.isPending) {
    return (
      <div className="flex h-[calc(100svh-6rem)] min-h-0 flex-col gap-4 md:h-[calc(100svh-7rem)]">
        <div className="flex items-start justify-between gap-4">
          <div className="space-y-2">
            <div className="flex items-center gap-2.5">
              <Skeleton className="h-8 w-64" />
              <Skeleton className="h-6 w-28 rounded-full" />
            </div>
            <Skeleton className="h-4 w-96 max-w-full" />
          </div>
        </div>
        <div className="flex min-h-0 flex-1 gap-4">
          <div className="hidden w-[220px] shrink-0 flex-col gap-2 lg:flex">
            <Skeleton className="h-3 w-28" />
            {Array.from({ length: 6 }).map((_, index) => (
              <Skeleton key={index} className="h-8 w-full rounded-md" />
            ))}
          </div>
          <Card className="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
            <CardHeader className="border-b">
              <Skeleton className="h-4 w-40" />
            </CardHeader>
            <CardContent className="space-y-3 p-7">
              <Skeleton className="h-5 w-36" />
              <Skeleton className="h-4 w-full" />
              <Skeleton className="h-4 w-5/6" />
              <Skeleton className="h-32 w-full rounded-lg" />
              <Skeleton className="h-4 w-2/3" />
            </CardContent>
          </Card>
        </div>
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

  return <PlanDocumentWorkspace aggregate={aggregate} />;
}
