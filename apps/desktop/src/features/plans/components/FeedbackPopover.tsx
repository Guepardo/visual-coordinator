import { useRef, useState } from 'react';
import { PlusIcon, XIcon } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Popover, PopoverAnchor, PopoverContent, PopoverTitle } from '@/components/ui/popover';
import { Textarea } from '@/components/ui/textarea';

interface FeedbackPopoverProps {
  sectionHeading: string;
  excerpt: string;
  anchorLeft: number;
  anchorTop: number;
  onAdd: (comment: string) => void;
  onDismiss: () => void;
}

export function FeedbackPopover({
  sectionHeading,
  excerpt,
  anchorLeft,
  anchorTop,
  onAdd,
  onDismiss,
}: FeedbackPopoverProps) {
  const [comment, setComment] = useState('');
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const trimmedComment = comment.trim();

  return (
    <Popover
      open
      onOpenChange={(nextOpen) => {
        if (!nextOpen) onDismiss();
      }}
    >
      <PopoverAnchor asChild>
        <div
          aria-hidden="true"
          className="pointer-events-none absolute size-px"
          style={{ left: anchorLeft, top: anchorTop }}
        />
      </PopoverAnchor>
      <PopoverContent
        side="bottom"
        align="start"
        sideOffset={6}
        className="w-[330px] max-w-[calc(100vw-2rem)] gap-0 p-0"
        onOpenAutoFocus={(event) => {
          event.preventDefault();
          textareaRef.current?.focus();
        }}
      >
        <div className="space-y-3 p-3">
          <div className="flex items-center justify-between gap-2">
            <PopoverTitle className="text-sm font-medium">Adicionar feedback</PopoverTitle>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              aria-label="Fechar popover de feedback"
              onClick={onDismiss}
            >
              <XIcon />
            </Button>
          </div>

          <div className="space-y-1 rounded-md bg-muted/60 p-2.5">
            <p className="text-[11px] font-medium text-muted-foreground">
              {sectionHeading || 'Documento'} · trecho selecionado
            </p>
            <p className="line-clamp-3 text-xs text-foreground">“{excerpt}”</p>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="feedback-excerpt-comment" className="text-xs">
              Comentário
            </Label>
            <Textarea
              ref={textareaRef}
              id="feedback-excerpt-comment"
              value={comment}
              onChange={(event) => setComment(event.target.value)}
              placeholder="Descreva o ajuste desejado para este trecho..."
              rows={3}
              className="min-h-20 resize-none text-sm"
              onKeyDown={(event) => {
                if ((event.metaKey || event.ctrlKey) && event.key === 'Enter' && trimmedComment) {
                  event.preventDefault();
                  onAdd(trimmedComment);
                }
              }}
            />
          </div>

          <div className="flex items-center justify-end gap-2">
            <Button type="button" variant="outline" size="sm" onClick={onDismiss}>
              Cancelar
            </Button>
            <Button
              type="button"
              size="sm"
              disabled={!trimmedComment}
              onClick={() => onAdd(trimmedComment)}
            >
              <PlusIcon />
              Adicionar feedback
            </Button>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}
