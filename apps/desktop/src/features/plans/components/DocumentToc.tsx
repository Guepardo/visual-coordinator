import type { PlanSection } from '@visual-coordinator/contracts';
import { cn } from 'cn';

interface DocumentTocProps {
  sections: PlanSection[];
  activeSectionId: string | null;
  onNavigate?: (sectionId: string) => void;
  className?: string;
}

function indentClass(level: number): string {
  if (level <= 1) return 'pl-2';
  if (level === 2) return 'pl-5';
  if (level === 3) return 'pl-8';
  return 'pl-11';
}

export function DocumentToc({
  sections,
  activeSectionId,
  onNavigate,
  className,
}: DocumentTocProps) {
  const entries = sections.filter(
    (section) => section.level > 0 && section.heading.trim().length > 0,
  );

  return (
    <nav aria-label="Índice do documento" className={cn('flex flex-col gap-1', className)}>
      <div className="flex items-center justify-between gap-2 px-2 pb-2">
        <span className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
          Neste documento
        </span>
        <span className="text-[11px] text-muted-foreground">
          {entries.length} {entries.length === 1 ? 'seção' : 'seções'}
        </span>
      </div>

      {entries.length === 0 ? (
        <p className="px-2 py-1 text-xs text-muted-foreground">
          Nenhuma seção com título neste documento.
        </p>
      ) : (
        <ul className="flex flex-col gap-0.5">
          {entries.map((section) => {
            const isActive = section.id === activeSectionId;
            return (
              <li key={section.id}>
                <a
                  href={`#${section.id}`}
                  aria-current={isActive ? 'location' : undefined}
                  onClick={(event) => {
                    event.preventDefault();
                    onNavigate?.(section.id);
                  }}
                  className={cn(
                    'flex min-h-8 items-center gap-2 rounded-md pr-2 text-xs transition-colors',
                    indentClass(section.level),
                    isActive
                      ? 'bg-secondary font-medium text-secondary-foreground'
                      : 'text-muted-foreground hover:bg-muted hover:text-foreground',
                  )}
                >
                  <span className="truncate">{section.heading}</span>
                </a>
              </li>
            );
          })}
        </ul>
      )}
    </nav>
  );
}
