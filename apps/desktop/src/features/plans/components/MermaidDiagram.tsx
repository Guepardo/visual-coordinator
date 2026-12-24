import { useEffect, useId, useMemo, useState } from 'react';
import { TriangleAlertIcon } from 'lucide-react';
import { useTheme } from '@/components/shared/ThemeProvider';
import { Skeleton } from '@/components/ui/skeleton';

type MermaidTheme = 'default' | 'dark';
type MermaidModule = typeof import('mermaid');

let mermaidModulePromise: Promise<MermaidModule> | null = null;
let initializedTheme: MermaidTheme | null = null;

async function loadMermaid(theme: MermaidTheme): Promise<MermaidModule['default']> {
  if (!mermaidModulePromise) {
    mermaidModulePromise = import('mermaid');
  }
  const module = await mermaidModulePromise;
  const mermaid = module.default;
  if (initializedTheme !== theme) {
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: 'strict',
      theme,
      fontFamily: 'Geist Variable, sans-serif',
    });
    initializedTheme = theme;
  }
  return mermaid;
}

function sanitizeId(value: string): string {
  return value.replace(/[^a-zA-Z0-9_-]/g, '-');
}

type RenderState = { status: 'loading' } | { status: 'ready'; svg: string } | { status: 'error' };

interface MermaidDiagramProps {
  source: string;
  revision: number;
}

export function MermaidDiagram({ source, revision }: MermaidDiagramProps) {
  const { resolvedTheme } = useTheme();
  const reactId = useId();
  const [state, setState] = useState<RenderState>({ status: 'loading' });
  const theme: MermaidTheme = resolvedTheme === 'dark' ? 'dark' : 'default';

  const renderId = useMemo(
    () => sanitizeId(`mermaid-${reactId}-r${revision}`),
    [reactId, revision],
  );

  useEffect(() => {
    let cancelled = false;
    setState({ status: 'loading' });

    async function renderDiagram() {
      try {
        const mermaid = await loadMermaid(theme);
        if (cancelled) return;

        const parsed = await mermaid.parse(source, { suppressErrors: true });
        if (!parsed) {
          if (!cancelled) setState({ status: 'error' });
          return;
        }

        const result = await mermaid.render(renderId, source);
        if (cancelled) return;
        setState({ status: 'ready', svg: result.svg });
      } catch {
        if (!cancelled) setState({ status: 'error' });
      }
    }

    void renderDiagram();
    return () => {
      cancelled = true;
    };
  }, [renderId, source, theme]);

  const sourceLines = source.split('\n');
  const diagramType = sourceLines[0]?.trim() || 'mermaid';

  return (
    <div
      className="my-4 overflow-hidden rounded-lg border border-border bg-card"
      data-mermaid-diagram=""
    >
      <div className="flex items-center justify-between gap-2 border-b border-border px-3 py-2">
        <span className="text-xs font-medium text-muted-foreground">Mermaid · fluxo de dados</span>
        <span className="font-mono text-[11px] text-muted-foreground">{diagramType}</span>
      </div>

      {state.status === 'loading' && (
        <div className="flex flex-col gap-2 p-4" aria-label="Carregando diagrama Mermaid">
          <Skeleton className="h-4 w-2/3" />
          <Skeleton className="h-16 w-full" />
        </div>
      )}

      {state.status === 'ready' && (
        <div
          className="overflow-x-auto p-4 [&_svg]:mx-auto [&_svg]:h-auto [&_svg]:max-w-full"
          // Mermaid runs with securityLevel: 'strict'; its SVG output is sanitized by Mermaid.
          dangerouslySetInnerHTML={{ __html: state.svg }}
        />
      )}

      {state.status === 'error' && (
        <div className="space-y-3 p-4" role="alert">
          <div className="flex items-start gap-2 text-sm text-destructive">
            <TriangleAlertIcon className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
            <p>Não foi possível renderizar o diagrama. O código-fonte permanece visível.</p>
          </div>
          <pre className="overflow-x-auto rounded-md border border-border bg-muted p-3 font-mono text-xs leading-relaxed text-foreground">
            <code>{`\`\`\`mermaid\n${sourceLines.join('\n')}\n\`\`\``}</code>
          </pre>
        </div>
      )}
    </div>
  );
}
