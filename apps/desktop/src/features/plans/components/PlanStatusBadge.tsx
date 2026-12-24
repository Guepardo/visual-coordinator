import type { Plan, ReviewState } from '@visual-coordinator/contracts';
import { CheckIcon } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { cn } from 'cn';

const STATUS_META: Record<
  Plan['status'],
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
> = {
  draft: { label: 'Rascunho', variant: 'outline' },
  active: { label: 'Ativo', variant: 'default' },
  completed: { label: 'Concluído', variant: 'secondary' },
  cancelled: { label: 'Cancelado', variant: 'destructive' },
};

const REVIEW_META: Record<
  ReviewState,
  { label: string; dotClassName: string; approved?: boolean }
> = {
  planning: { label: 'Em planejamento', dotClassName: 'bg-muted-foreground' },
  in_review: { label: 'Em revisão', dotClassName: 'bg-warning' },
  approved: { label: 'Aprovado', dotClassName: 'bg-success', approved: true },
};

interface PlanStatusBadgeProps {
  status: Plan['status'];
  /** When provided, renders the review-cycle badge derived from plan status + document review_state. */
  reviewState?: ReviewState;
}

export function PlanStatusBadge({ status, reviewState }: PlanStatusBadgeProps) {
  if (reviewState) {
    const meta = REVIEW_META[reviewState];
    return (
      <Badge variant="secondary" className="h-6 gap-1.5 rounded-full px-2.5 text-xs font-medium">
        {meta.approved ? (
          <CheckIcon className="size-3 text-success" aria-hidden="true" />
        ) : (
          <span className={cn('size-2 rounded-full', meta.dotClassName)} aria-hidden="true" />
        )}
        {meta.label}
      </Badge>
    );
  }

  const meta = STATUS_META[status];
  return <Badge variant={meta.variant}>{meta.label}</Badge>;
}
