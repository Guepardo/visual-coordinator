import { AlertCircleIcon, RefreshCwIcon } from 'lucide-react';
import { Alert, AlertAction, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';

interface QueryErrorAlertProps {
  title?: string;
  error: unknown;
  fallbackMessage?: string;
  onRetry?: () => void;
  isRetrying?: boolean;
}

export function QueryErrorAlert({
  title = 'Erro ao carregar dados',
  error,
  fallbackMessage = 'Não foi possível concluir a requisição.',
  onRetry,
  isRetrying = false,
}: QueryErrorAlertProps) {
  const message = error instanceof Error ? error.message : fallbackMessage;

  return (
    <Alert variant="destructive">
      <AlertCircleIcon />
      <AlertTitle>{title}</AlertTitle>
      <AlertDescription>{message}</AlertDescription>
      {onRetry && (
        <AlertAction>
          <Button variant="outline" size="sm" onClick={onRetry} disabled={isRetrying}>
            <RefreshCwIcon className={isRetrying ? 'animate-spin' : undefined} />
            Tentar novamente
          </Button>
        </AlertAction>
      )}
    </Alert>
  );
}
