import { CompassIcon } from 'lucide-react';
import { Link } from 'react-router-dom';
import { EmptyState } from '@/components/shared/EmptyState';
import { Button } from '@/components/ui/button';

export function NotFoundPage() {
  return (
    <EmptyState
      icon={<CompassIcon className="size-8" />}
      title="Página não encontrada"
      description="A rota acessada não existe nesta aplicação."
      action={
        <Button asChild variant="outline" size="sm">
          <Link to="/plans">Ir para planos</Link>
        </Button>
      }
    />
  );
}
