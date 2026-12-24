import type { PlanAggregate } from '@visual-coordinator/contracts';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

const EVENT_LABELS: Record<string, string> = {
  'plan.document_updated': 'Documento atualizado',
  'plan.submitted': 'Documento submetido para revisão',
  'plan.feedback_submitted': 'Lote de feedback enviado',
  'plan.feedback_addressed': 'Feedback atendido',
  'plan.approved': 'Plano aprovado',
};

export function eventLabel(type: string): string {
  return EVENT_LABELS[type] ?? type;
}

export function PlanEventsCard({ events }: { events: PlanAggregate['events'] }) {
  const orderedEvents = events.slice().reverse();

  return (
    <Card>
      <CardHeader>
        <CardTitle>Eventos</CardTitle>
      </CardHeader>
      <CardContent>
        {orderedEvents.length === 0 ? (
          <p className="text-sm text-muted-foreground">Nenhum evento registrado.</p>
        ) : (
          <ul className="divide-y divide-border text-sm">
            {orderedEvents.map((event) => (
              <li
                key={event.id}
                className="flex items-center justify-between gap-4 py-2.5 first:pt-0 last:pb-0"
              >
                <Badge variant="outline" title={event.type}>
                  {eventLabel(event.type)}
                </Badge>
                <time className="text-xs text-muted-foreground" dateTime={event.created_at}>
                  {new Date(event.created_at).toLocaleString('pt-BR')}
                </time>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
