import { useState } from 'react';
import type { FeedbackStatus, PlanFeedback } from '@visual-coordinator/contracts';
import { MessageSquareIcon } from 'lucide-react';
import { EmptyState } from '@/components/shared/EmptyState';
import { QueryErrorAlert } from '@/components/shared/QueryErrorAlert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Skeleton } from '@/components/ui/skeleton';
import { cn } from 'cn';
import { formatDateTime, formatRelativeTime } from './relativeTime';

interface FeedbackPanelProps {
  items: PlanFeedback[];
  isPending: boolean;
  isError: boolean;
  error: unknown;
  isFetching: boolean;
  onRetry: () => void;
  editable: boolean;
}

function statusLabel(status: FeedbackStatus): string {
  return status === 'open' ? 'Aberto' : 'Atendido';
}

function sortFeedback(items: PlanFeedback[]): PlanFeedback[] {
  return [...items].sort((a, b) => {
    if (a.status === b.status) {
      return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
    }
    return a.status === 'open' ? -1 : 1;
  });
}

export function FeedbackPanel({
  items,
  isPending,
  isError,
  error,
  isFetching,
  onRetry,
  editable,
}: FeedbackPanelProps) {
  const [filter, setFilter] = useState<FeedbackStatus | null>(null);

  if (isPending) {
    return (
      <div className="flex flex-col gap-2" aria-label="Carregando feedback">
        {Array.from({ length: 3 }).map((_, index) => (
          <div key={index} className="rounded-lg border border-border bg-card p-3">
            <div className="flex items-center justify-between gap-2">
              <Skeleton className="h-3 w-24" />
              <Skeleton className="h-4 w-14 rounded-full" />
            </div>
            <Skeleton className="mt-2 h-3 w-4/5" />
            <Skeleton className="mt-2 h-4 w-full" />
            <Skeleton className="mt-1.5 h-4 w-2/3" />
          </div>
        ))}
      </div>
    );
  }

  if (isError) {
    return (
      <QueryErrorAlert
        title="Não foi possível carregar o feedback"
        error={error}
        onRetry={onRetry}
        isRetrying={isFetching}
      />
    );
  }

  if (items.length === 0) {
    return (
      <EmptyState
        icon={<MessageSquareIcon className="size-7" />}
        title="Nenhum feedback enviado"
        description={
          editable
            ? 'Selecione um trecho do documento para montar um rascunho de feedback.'
            : 'Os feedbacks enviados durante a revisão aparecerão aqui.'
        }
        className="bg-transparent"
      />
    );
  }

  const openCount = items.filter((item) => item.status === 'open').length;
  const addressedCount = items.length - openCount;
  const visibleItems = sortFeedback(
    filter ? items.filter((item) => item.status === filter) : items,
  );

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      <div
        className="flex shrink-0 flex-wrap items-center gap-2"
        role="group"
        aria-label="Filtrar feedback"
      >
        <Button
          type="button"
          size="xs"
          variant={filter === 'open' ? 'secondary' : 'ghost'}
          aria-pressed={filter === 'open'}
          onClick={() => setFilter(filter === 'open' ? null : 'open')}
        >
          Abertos · {openCount}
        </Button>
        <Button
          type="button"
          size="xs"
          variant={filter === 'addressed' ? 'secondary' : 'ghost'}
          aria-pressed={filter === 'addressed'}
          onClick={() => setFilter(filter === 'addressed' ? null : 'addressed')}
        >
          Atendidos · {addressedCount}
        </Button>
      </div>

      {visibleItems.length === 0 ? (
        <p className="text-xs text-muted-foreground">Nenhum feedback com este filtro.</p>
      ) : (
        <ScrollArea className="min-h-0 flex-1">
          <ul className="flex flex-col gap-2 pr-2" aria-label="Lista de feedback">
            {visibleItems.map((item) => (
              <li key={item.id} className="rounded-lg border border-border bg-card p-3 text-sm">
                <div className="flex items-start justify-between gap-2">
                  <span className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                    {item.section_heading || 'Geral'}
                  </span>
                  <Badge
                    variant={item.status === 'open' ? 'outline' : 'secondary'}
                    className={cn(
                      'h-4 px-1.5 text-[10px]',
                      item.status === 'open' && 'border-warning/40 text-warning',
                    )}
                  >
                    {statusLabel(item.status)}
                  </Badge>
                </div>

                {item.excerpt && (
                  <p className="mt-1 line-clamp-3 text-xs text-muted-foreground">
                    “{item.excerpt}”
                  </p>
                )}

                <p className="mt-1.5 text-sm whitespace-pre-wrap text-foreground">{item.comment}</p>

                {item.resolution_note && (
                  <div className="mt-2 space-y-0.5 rounded-md bg-muted/60 p-2">
                    <p className="text-[10px] font-medium tracking-wide text-muted-foreground uppercase">
                      Nota do agente
                    </p>
                    <p className="text-xs whitespace-pre-wrap text-muted-foreground">
                      {item.resolution_note}
                    </p>
                  </div>
                )}

                <div className="mt-2 flex items-center justify-between gap-2 text-[11px] text-muted-foreground">
                  <time dateTime={item.created_at} title={formatDateTime(item.created_at)}>
                    {formatRelativeTime(item.created_at)}
                  </time>
                  {item.addressed_at && (
                    <time dateTime={item.addressed_at} title={formatDateTime(item.addressed_at)}>
                      atendido {formatRelativeTime(item.addressed_at)}
                    </time>
                  )}
                </div>
              </li>
            ))}
          </ul>
        </ScrollArea>
      )}
    </div>
  );
}
