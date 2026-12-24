import { useEffect, useState } from 'react';
import { SendIcon, XIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';

export interface LocalFeedbackDraft {
  id: string;
  sectionId: string | null;
  sectionHeading: string;
  excerpt: string;
  comment: string;
}

/** Builds the human-readable batch copied to the clipboard (nothing is sent to the backend). */
export function formatFeedbackBatchForClipboard(
  drafts: LocalFeedbackDraft[],
  revision: number,
): string {
  const header = `Lote de feedback — revisão ${revision}`;
  const items = drafts.map((draft, index) => {
    const lines = [
      `${index + 1}. Seção: ${draft.sectionHeading || 'Geral'}`,
      `   Âncora: ${draft.sectionId ?? 'sem seção'}`,
      `   Trecho: ${draft.excerpt ? `“${draft.excerpt}”` : '(sem trecho selecionado)'}`,
      `   Comentário: ${draft.comment}`,
    ];
    return lines.join('\n');
  });
  return [header, ...items].join('\n\n');
}

interface FeedbackComposerProps {
  drafts: LocalFeedbackDraft[];
  revision: number;
  onRemoveDraft: (draftId: string) => void;
  onClearDrafts: () => void;
}

type CopyStatus = { tone: 'success' | 'error'; message: string } | null;

export function FeedbackComposer({
  drafts,
  revision,
  onRemoveDraft,
  onClearDrafts,
}: FeedbackComposerProps) {
  const [status, setStatus] = useState<CopyStatus>(null);
  const [isCopying, setIsCopying] = useState(false);

  useEffect(() => {
    if (drafts.length > 0) setStatus(null);
  }, [drafts.length]);

  async function handleCopyBatch() {
    if (drafts.length === 0 || isCopying) return;

    const clipboard = typeof navigator === 'undefined' ? undefined : navigator.clipboard;
    if (!clipboard || typeof clipboard.writeText !== 'function') {
      setStatus({
        tone: 'error',
        message:
          'Não foi possível copiar o feedback: área de transferência indisponível neste ambiente.',
      });
      return;
    }

    setIsCopying(true);
    try {
      const text = formatFeedbackBatchForClipboard(drafts, revision);
      await clipboard.writeText(text);
      onClearDrafts();
      setStatus({
        tone: 'success',
        message: 'Feedback copiado para a área de transferência. Nada foi enviado ao agente.',
      });
    } catch {
      setStatus({
        tone: 'error',
        message:
          'Não foi possível copiar o feedback para a área de transferência. Verifique a permissão do navegador e tente novamente.',
      });
    } finally {
      setIsCopying(false);
    }
  }

  return (
    <div className="flex flex-col gap-3">
      {drafts.length === 0 ? (
        <p className="text-xs text-muted-foreground">
          Nenhum rascunho local. Selecione um trecho do documento para comentar.
        </p>
      ) : (
        <div
          className="flex max-h-56 flex-col gap-2 overflow-y-auto pr-1"
          role="list"
          aria-label="Feedback em rascunho"
        >
          {drafts.map((draft) => (
            <div
              key={draft.id}
              role="listitem"
              className="rounded-lg border border-border bg-card p-3 text-sm"
            >
              <div className="flex items-start justify-between gap-2">
                <span className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
                  {draft.sectionHeading || 'Geral'}
                </span>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  aria-label={`Remover rascunho de ${draft.sectionHeading || 'Geral'}`}
                  onClick={() => onRemoveDraft(draft.id)}
                >
                  <XIcon />
                </Button>
              </div>
              {draft.excerpt && (
                <p className="mt-1 line-clamp-2 text-xs text-muted-foreground">“{draft.excerpt}”</p>
              )}
              <p className="mt-1.5 text-sm whitespace-pre-wrap text-foreground">{draft.comment}</p>
            </div>
          ))}
        </div>
      )}

      <Button
        type="button"
        className="h-9 w-full"
        size="lg"
        disabled={drafts.length === 0 || isCopying}
        onClick={() => void handleCopyBatch()}
      >
        <SendIcon />
        {isCopying ? 'Copiando...' : `Enviar feedback (${drafts.length})`}
      </Button>

      <p className="text-xs leading-relaxed text-muted-foreground">
        Por enquanto, o envio copia todo o lote para o clipboard do usuário. Nada é enviado ao
        agente.
      </p>

      {status && (
        <p
          role={status.tone === 'error' ? 'alert' : 'status'}
          className={
            status.tone === 'error'
              ? 'text-xs leading-relaxed text-destructive'
              : 'text-xs leading-relaxed text-success'
          }
        >
          {status.message}
        </p>
      )}
    </div>
  );
}
