import type { Plan } from '@visual-coordinator/contracts';
import { Badge } from '@/components/ui/badge';

const STATUS_META: Record<
  Plan['status'],
  { label: string; variant: 'default' | 'secondary' | 'destructive' | 'outline' }
> = {
  draft: { label: 'Rascunho', variant: 'outline' },
  active: { label: 'Ativo', variant: 'default' },
  completed: { label: 'Concluído', variant: 'secondary' },
  cancelled: { label: 'Cancelado', variant: 'destructive' },
};

export function PlanStatusBadge({ status }: { status: Plan['status'] }) {
  const meta = STATUS_META[status];
  return <Badge variant={meta.variant}>{meta.label}</Badge>;
}
