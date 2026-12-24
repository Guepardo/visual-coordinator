import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type KeyboardEvent,
  type MouseEvent,
  type ReactNode,
} from 'react';
import type { PlanAggregate, PlanSection, ReviewState } from '@visual-coordinator/contracts';
import { useQueryClient } from '@tanstack/react-query';
import {
  AlertCircleIcon,
  CheckIcon,
  FileTextIcon,
  GitBranchIcon,
  HistoryIcon,
  ListTreeIcon,
  LoaderCircleIcon,
  LockIcon,
  MessageSquareIcon,
  RefreshCwIcon,
  WifiOffIcon,
} from 'lucide-react';
import { EmptyState } from '@/components/shared/EmptyState';
import { QueryErrorAlert } from '@/components/shared/QueryErrorAlert';
import { Alert, AlertAction, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { ScrollArea } from '@/components/ui/scroll-area';
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet';
import { Skeleton } from '@/components/ui/skeleton';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { usePlanDocumentEvents } from '../hooks/usePlanDocumentEvents';
import {
  plansKeys,
  useApprovePlanMutation,
  usePlanDocumentQuery,
  usePlanFeedbackQuery,
} from '../hooks/usePlans';
import { PlansApiError } from '../services/plans';
import { DocumentToc } from './DocumentToc';
import { FeedbackComposer, type LocalFeedbackDraft } from './FeedbackComposer';
import { FeedbackPanel } from './FeedbackPanel';
import { FeedbackPopover } from './FeedbackPopover';
import { MarkdownDocument } from './MarkdownDocument';
import { PlanEventsCard } from './PlanEventsCard';
import { PlanGraph } from './PlanGraph';
import { PlanStatusBadge } from './PlanStatusBadge';
import { formatRelativeTime } from './relativeTime';

const FALLBACK_POLL_MS = 5000;
const EXCERPT_MAX_LENGTH = 800;
const EMPTY_SECTIONS: PlanSection[] = [];
const PAGE_HEIGHT_CLASS =
  'flex h-[calc(100svh-6rem)] min-h-0 flex-col gap-4 md:h-[calc(100svh-7rem)]';

let draftSequence = 0;

function createDraftId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  draftSequence += 1;
  return `draft-${Date.now()}-${draftSequence}`;
}

interface PendingSelection {
  sectionId: string;
  sectionHeading: string;
  excerpt: string;
  left: number;
  top: number;
}

function WorkspaceLoadingSkeleton({ title }: { title: string }) {
  return (
    <div className={PAGE_HEIGHT_CLASS}>
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="space-y-2">
          <div className="flex items-center gap-2.5">
            <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
            <Skeleton className="h-6 w-28 rounded-full" />
          </div>
          <Skeleton className="h-4 w-96 max-w-full" />
          <div className="flex items-center gap-2">
            <Skeleton className="h-3 w-16" />
            <Skeleton className="h-3 w-24" />
            <Skeleton className="h-3 w-28" />
          </div>
        </div>
      </div>
      <div className="flex min-h-0 flex-1 gap-4">
        <div className="hidden w-[220px] shrink-0 flex-col gap-2 lg:flex">
          <div className="flex items-center justify-between gap-2">
            <Skeleton className="h-3 w-28" />
            <Skeleton className="h-3 w-14" />
          </div>
          {Array.from({ length: 6 }).map((_, index) => (
            <Skeleton key={index} className="h-8 w-full rounded-md" />
          ))}
        </div>
        <Card className="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
          <CardHeader className="flex shrink-0 flex-row items-center justify-between gap-2 space-y-0 border-b border-border px-5 py-3">
            <Skeleton className="h-4 w-40" />
            <Skeleton className="h-4 w-28" />
          </CardHeader>
          <CardContent className="flex-1 space-y-3 p-7">
            <Skeleton className="h-3 w-56" />
            <Skeleton className="h-5 w-40" />
            <Skeleton className="h-3.5 w-full" />
            <Skeleton className="h-3.5 w-11/12" />
            <Skeleton className="h-5 w-44" />
            <Skeleton className="h-3.5 w-full" />
            <Skeleton className="h-3.5 w-4/5" />
            <Skeleton className="h-32 w-full rounded-lg" />
            <Skeleton className="h-5 w-36" />
            <Skeleton className="h-3.5 w-3/4" />
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

function StateCopy({
  reviewState,
  revision,
  approvedRevision,
}: {
  reviewState: ReviewState;
  revision: number;
  approvedRevision: number | null;
}) {
  if (reviewState === 'approved') {
    return (
      <>
        Plano aprovado na revisão {approvedRevision ?? revision}. O documento está congelado e o
        agente de execução já pode criar as tarefas.
      </>
    );
  }
  if (reviewState === 'in_review') {
    return (
      <>
        Plano submetido pelo agente planejador. O documento fica bloqueado para edição até a
        aprovação ou o envio de feedback.
      </>
    );
  }
  return <>Plano em construção pelo agente planejador. O documento é somente leitura por aqui.</>;
}

export function PlanDocumentWorkspace({ aggregate }: { aggregate: PlanAggregate }) {
  const { plan } = aggregate;
  const planId = plan.id;
  const queryClient = useQueryClient();

  const events = usePlanDocumentEvents(planId);
  const fallbackPolling = events.fallbackPolling;
  const documentQuery = usePlanDocumentQuery(planId, {
    refetchInterval: fallbackPolling ? FALLBACK_POLL_MS : false,
  });
  const feedbackQuery = usePlanFeedbackQuery(planId, {
    refetchInterval: FALLBACK_POLL_MS,
  });
  const approveMutation = useApprovePlanMutation();

  const [feedbackOpen, setFeedbackOpen] = useState(false);
  const [tocOpen, setTocOpen] = useState(false);
  const [drafts, setDrafts] = useState<LocalFeedbackDraft[]>([]);
  const [selection, setSelection] = useState<PendingSelection | null>(null);
  const [activeSectionId, setActiveSectionId] = useState<string | null>(null);
  const [attemptedRevision, setAttemptedRevision] = useState<number | null>(null);
  const contentRef = useRef<HTMLDivElement>(null);
  const scrollAreaRef = useRef<HTMLDivElement>(null);
  const refetchDocument = () => {
    void documentQuery.refetch();
  };

  useEffect(() => {
    setDrafts([]);
    setSelection(null);
    setFeedbackOpen(false);
    setTocOpen(false);
    setActiveSectionId(null);
    setAttemptedRevision(null);
    approveMutation.reset();
  }, [planId]);

  const document = documentQuery.data;
  const sections = document?.sections ?? EMPTY_SECTIONS;
  const documentRevision = document?.revision ?? 0;
  const reviewState = document?.review_state ?? 'planning';
  const isApproved = reviewState === 'approved';
  const isInReview = reviewState === 'in_review';
  const isPlanning = reviewState === 'planning';
  const emptyDocument = !document || document.revision === 0 || sections.length === 0;
  const editableFeedback = !isApproved;
  const feedbackItems = feedbackQuery.data?.items ?? [];
  const openFeedbackCount = feedbackItems.filter((item) => item.status === 'open').length;
  const totalFeedbackCount = feedbackItems.length + drafts.length;
  const showReviewActions = isInReview && plan.status === 'draft';

  useEffect(() => {
    setSelection(null);
  }, [planId, documentRevision, reviewState]);

  useEffect(() => {
    if (sections.length === 0) {
      setActiveSectionId(null);
      return undefined;
    }
    const content = contentRef.current;
    if (!content) return undefined;

    const elements = Array.from(content.querySelectorAll<HTMLElement>('[data-section-id]'));
    if (elements.length === 0) return undefined;

    setActiveSectionId((current) => current ?? sections[0]?.id ?? null);

    if (typeof IntersectionObserver === 'undefined') return undefined;

    const viewport =
      scrollAreaRef.current?.querySelector('[data-slot="scroll-area-viewport"]') ?? null;
    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries
          .filter((entry) => entry.isIntersecting)
          .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
        const first = visible[0];
        if (first) {
          const target = first.target as HTMLElement;
          if (target.dataset.sectionId) setActiveSectionId(target.dataset.sectionId);
        }
      },
      { root: viewport, rootMargin: '-8% 0px -70% 0px', threshold: 0 },
    );
    for (const element of elements) observer.observe(element);
    return () => observer.disconnect();
  }, [sections, documentRevision, planId]);

  const handleNavigateSection = useCallback((sectionId: string) => {
    setTocOpen(false);
    setActiveSectionId(sectionId);
    const content = contentRef.current;
    if (!content) return;
    const target = Array.from(content.querySelectorAll<HTMLElement>('[data-section-id]')).find(
      (element) => element.dataset.sectionId === sectionId,
    );
    target?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }, []);

  const dismissSelection = useCallback(() => {
    setSelection(null);
    window.getSelection()?.removeAllRanges();
  }, []);

  const handleSelectionCapture = useCallback(
    (event: MouseEvent<HTMLDivElement> | KeyboardEvent<HTMLDivElement>) => {
      if (isApproved || emptyDocument) return;
      const content = contentRef.current;
      if (!content) return;
      if (!(event.target instanceof Node) || !content.contains(event.target)) return;

      const browserSelection = window.getSelection();
      if (!browserSelection || browserSelection.isCollapsed || browserSelection.rangeCount === 0) {
        setSelection((current) => (current ? null : current));
        return;
      }

      const range = browserSelection.getRangeAt(0);
      const startContainer = range.startContainer;
      const endContainer = range.endContainer;
      const startElement =
        startContainer instanceof Element ? startContainer : startContainer.parentElement;
      const endElement =
        endContainer instanceof Element ? endContainer : endContainer.parentElement;
      if (
        !startElement ||
        !endElement ||
        !content.contains(startElement) ||
        !content.contains(endElement)
      ) {
        setSelection((current) => (current ? null : current));
        return;
      }

      const startSection = startElement.closest<HTMLElement>('[data-section-id]');
      const endSection = endElement.closest<HTMLElement>('[data-section-id]');
      if (!startSection || startSection !== endSection) {
        setSelection((current) => (current ? null : current));
        return;
      }

      const excerpt = browserSelection
        .toString()
        .replace(/\s+/g, ' ')
        .trim()
        .slice(0, EXCERPT_MAX_LENGTH);
      if (!excerpt) {
        setSelection((current) => (current ? null : current));
        return;
      }

      const rangeRect = range.getBoundingClientRect();
      const contentRect = content.getBoundingClientRect();
      setSelection({
        sectionId: startSection.dataset.sectionId ?? startSection.id,
        sectionHeading: startSection.dataset.sectionHeading ?? '',
        excerpt,
        left: Math.max(0, rangeRect.left - contentRect.left),
        top: Math.max(0, rangeRect.bottom - contentRect.top + 8),
      });
    },
    [emptyDocument, isApproved],
  );

  const handleAddFeedback = (comment: string) => {
    if (!selection) return;
    const trimmedComment = comment.trim();
    if (!trimmedComment) return;

    const draft: LocalFeedbackDraft = {
      id: createDraftId(),
      sectionId: selection.sectionId,
      sectionHeading: selection.sectionHeading,
      excerpt: selection.excerpt,
      comment: trimmedComment,
    };
    setDrafts((current) => [...current, draft]);
    dismissSelection();
  };

  const handleRemoveDraft = (draftId: string) => {
    setDrafts((current) => current.filter((draft) => draft.id !== draftId));
  };

  const handleClearDrafts = () => {
    setDrafts([]);
  };

  const handleApprove = () => {
    if (!document) return;
    setAttemptedRevision(document.revision);
    approveMutation.mutate(
      { planId, revision: document.revision },
      {
        onSuccess: () => {
          setDrafts([]);
          setSelection(null);
        },
      },
    );
  };

  const handleReloadAfterConflict = () => {
    approveMutation.reset();
    setAttemptedRevision(null);
    void documentQuery.refetch();
    void feedbackQuery.refetch();
    void queryClient.invalidateQueries({ queryKey: plansKeys.detail(planId) });
  };

  if (documentQuery.isPending) {
    return <WorkspaceLoadingSkeleton title={plan.title} />;
  }

  if (documentQuery.isError) {
    return (
      <div className={PAGE_HEIGHT_CLASS}>
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="space-y-1">
            <div className="flex items-center gap-2.5">
              <h1 className="text-2xl font-semibold tracking-tight">{plan.title}</h1>
              <PlanStatusBadge status={plan.status} />
            </div>
            <p className="text-sm text-muted-foreground">{plan.description || 'Sem descrição'}</p>
          </div>
        </div>
        <QueryErrorAlert
          title="Não foi possível carregar o documento"
          error={documentQuery.error}
          onRetry={refetchDocument}
          isRetrying={documentQuery.isFetching}
        />
      </div>
    );
  }

  if (!document) {
    return (
      <div className={PAGE_HEIGHT_CLASS}>
        <QueryErrorAlert
          title="Documento indisponível"
          error={null}
          fallbackMessage="O documento deste plano não pôde ser carregado."
          onRetry={refetchDocument}
        />
      </div>
    );
  }

  const approveError = approveMutation.error;
  const conflictError =
    approveError instanceof PlansApiError && approveError.isConflict ? approveError : null;
  const approveDisabledReason = feedbackQuery.isPending
    ? 'Carregando o feedback do plano...'
    : drafts.length > 0
      ? 'Remova ou copie os rascunhos locais antes de aprovar.'
      : openFeedbackCount > 0
        ? 'Atenda os feedbacks abertos antes de aprovar.'
        : emptyDocument
          ? 'O documento ainda não possui seções para aprovar.'
          : null;
  const approveDisabled =
    approveMutation.isPending || approveDisabledReason !== null || !showReviewActions;

  const metaParts: ReactNode[] = [
    <span key="revision">revisão {document.revision}</span>,
    <span key="updated">
      {isApproved ? 'aprovado' : 'atualizado'} {formatRelativeTime(document.updated_at)}
    </span>,
  ];
  if (isApproved) {
    metaParts.push(<span key="human">aprovação humana</span>);
  } else if (document.updated_by) {
    metaParts.push(<span key="actor">{document.updated_by}</span>);
  }
  if (editableFeedback && drafts.length > 0) {
    metaParts.push(
      <span key="drafts">
        {drafts.length} {drafts.length === 1 ? 'rascunho local' : 'rascunhos locais'}
      </span>,
    );
  }

  const documentBody = (
    <div className="flex min-h-0 flex-1 gap-4">
      <aside className="hidden w-[220px] shrink-0 flex-col overflow-y-auto lg:flex">
        <DocumentToc
          sections={sections}
          activeSectionId={activeSectionId}
          onNavigate={handleNavigateSection}
          className="py-1"
        />
      </aside>

      <Card className="flex min-h-0 flex-1 flex-col gap-0 overflow-hidden py-0">
        <CardHeader className="flex shrink-0 flex-row items-center justify-between gap-2 space-y-0 border-b border-border px-5 py-3">
          <div className="flex min-w-0 items-center gap-2">
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              className="lg:hidden"
              aria-label="Abrir índice do documento"
              onClick={() => setTocOpen(true)}
            >
              <ListTreeIcon />
            </Button>
            <FileTextIcon className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
            <CardTitle className="truncate text-sm font-medium">Plano de migração</CardTitle>
          </div>
          <div className="flex items-center gap-2">
            {isApproved ? (
              <Badge variant="secondary" className="h-5 rounded-full text-[11px]">
                aprovado · revisão {document.approved_revision ?? document.revision}
              </Badge>
            ) : (
              <span className="hidden items-center gap-1.5 text-xs text-muted-foreground sm:inline-flex">
                <LockIcon className="size-3" aria-hidden="true" />
                somente leitura
              </span>
            )}
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setFeedbackOpen(true)}
              aria-label="Abrir painel de feedback"
            >
              <MessageSquareIcon />
              Feedback
              {totalFeedbackCount > 0 && (
                <Badge variant="secondary" className="h-4 px-1.5 text-[10px]">
                  {totalFeedbackCount}
                </Badge>
              )}
            </Button>
          </div>
        </CardHeader>

        <div ref={scrollAreaRef} className="min-h-0 flex-1">
          <ScrollArea className="h-full">
            <div
              ref={contentRef}
              className="relative p-7"
              onMouseUp={handleSelectionCapture}
              onKeyUp={handleSelectionCapture}
            >
              {isPlanning && (
                <div className="mb-4 flex items-center gap-2 text-xs text-muted-foreground">
                  <span>Documento de planejamento</span>
                  <span aria-hidden="true">·</span>
                  <span>revisão {document.revision}</span>
                </div>
              )}
              <MarkdownDocument sections={sections} revision={document.revision} />
              {selection && !isApproved && (
                <FeedbackPopover
                  key={`${selection.sectionId}-${selection.excerpt}-${selection.left}-${selection.top}`}
                  sectionHeading={selection.sectionHeading}
                  excerpt={selection.excerpt}
                  anchorLeft={selection.left}
                  anchorTop={selection.top}
                  onAdd={handleAddFeedback}
                  onDismiss={dismissSelection}
                />
              )}
            </div>
          </ScrollArea>
        </div>
      </Card>
    </div>
  );

  return (
    <>
      <div className={PAGE_HEIGHT_CLASS}>
        <div className="flex flex-wrap items-start justify-between gap-4">
          <div className="min-w-0 space-y-1">
            <div className="flex flex-wrap items-center gap-2.5">
              <h1 className="text-2xl font-semibold tracking-tight">{plan.title}</h1>
              <PlanStatusBadge status={plan.status} reviewState={reviewState} />
            </div>
            <p className="max-w-3xl text-sm text-muted-foreground">
              <StateCopy
                reviewState={reviewState}
                revision={document.revision}
                approvedRevision={document.approved_revision}
              />
            </p>
            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
              {metaParts.map((part, index) => (
                <span key={index} className="inline-flex items-center gap-2">
                  {index > 0 && <span aria-hidden="true">·</span>}
                  {part}
                </span>
              ))}
              <span className="inline-flex items-center gap-2">
                <span aria-hidden="true">·</span>
                {events.connected ? (
                  <span className="inline-flex items-center gap-1.5">
                    <span className="size-1.5 rounded-full bg-success" aria-hidden="true" />
                    Atualização em tempo real
                  </span>
                ) : (
                  <span
                    className="inline-flex items-center gap-1.5"
                    title="O documento será atualizado automaticamente a cada 5 segundos."
                  >
                    <WifiOffIcon className="size-3" aria-hidden="true" />
                    Tempo real indisponível · polling de 5s
                  </span>
                )}
              </span>
            </div>
          </div>

          {showReviewActions ? (
            <div className="flex flex-col items-start gap-1.5 sm:items-end">
              <div className="flex flex-wrap items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="lg"
                  onClick={() => setFeedbackOpen(true)}
                >
                  Solicitar ajustes
                </Button>
                <Button
                  type="button"
                  size="lg"
                  onClick={handleApprove}
                  disabled={approveDisabled}
                  title={approveDisabledReason ?? undefined}
                >
                  {approveMutation.isPending ? (
                    <LoaderCircleIcon className="animate-spin" />
                  ) : (
                    <CheckIcon />
                  )}
                  {approveMutation.isPending ? 'Aprovando...' : 'Aprovar plano'}
                </Button>
              </div>
              <p className="text-[11px] text-muted-foreground">
                A aprovação será vinculada à revisão {document.revision}
              </p>
              {approveDisabledReason && !approveMutation.isPending && (
                <p className="text-[11px] text-muted-foreground">{approveDisabledReason}</p>
              )}
            </div>
          ) : isApproved ? (
            <div className="inline-flex h-7 items-center gap-1.5 rounded-lg border border-border px-2.5 text-xs text-muted-foreground">
              <LockIcon className="size-3.5" aria-hidden="true" />
              Documento congelado
            </div>
          ) : null}
        </div>

        {conflictError && (
          <Alert variant="destructive">
            <AlertCircleIcon />
            <AlertTitle>O documento foi alterado</AlertTitle>
            <AlertDescription className="space-y-1">
              <p>
                Você tentou aprovar a revisão {attemptedRevision ?? 'anterior'}, mas a revisão atual
                é {conflictError.currentRevision ?? 'desconhecida'}. Recarregue o plano antes de
                aprovar novamente.
              </p>
              {conflictError.currentRevision !== null && (
                <p className="text-xs font-medium">
                  revisão atual: {conflictError.currentRevision}
                </p>
              )}
            </AlertDescription>
            <AlertAction>
              <Button variant="outline" size="sm" onClick={handleReloadAfterConflict}>
                <RefreshCwIcon />
                Recarregar plano
              </Button>
            </AlertAction>
          </Alert>
        )}

        {approveError && !conflictError && (
          <Alert variant="destructive">
            <AlertCircleIcon />
            <AlertTitle>Não foi possível aprovar o plano</AlertTitle>
            <AlertDescription>
              {approveError.message || 'Tente novamente em instantes.'}
            </AlertDescription>
            <AlertAction>
              <Button
                variant="outline"
                size="sm"
                onClick={handleApprove}
                disabled={approveMutation.isPending}
              >
                <RefreshCwIcon />
                Tentar novamente
              </Button>
            </AlertAction>
          </Alert>
        )}

        {emptyDocument ? (
          <div className="flex min-h-0 flex-1 items-center justify-center">
            <EmptyState
              icon={<FileTextIcon className="size-8" />}
              title="O agente ainda não iniciou o documento"
              description="Quando o agente planejador enviar a primeira seção, o documento aparece aqui automaticamente."
              className="w-full max-w-xl"
            />
          </div>
        ) : isApproved ? (
          <Tabs defaultValue="plan" className="flex min-h-0 flex-1 flex-col gap-2">
            <TabsList
              variant="line"
              className="shrink-0 justify-start gap-1 border-b border-border p-0"
            >
              <TabsTrigger value="plan" className="flex-none px-2.5">
                <FileTextIcon />
                Plano
              </TabsTrigger>
              <TabsTrigger value="tasks" className="flex-none px-2.5">
                <GitBranchIcon />
                Tarefas{aggregate.tasks.length > 0 ? ` · ${aggregate.tasks.length}` : ''}
              </TabsTrigger>
              <TabsTrigger value="events" className="flex-none px-2.5">
                <HistoryIcon />
                Eventos
              </TabsTrigger>
            </TabsList>
            <TabsContent value="plan" className="min-h-0 flex-1">
              {documentBody}
            </TabsContent>
            <TabsContent value="tasks" className="min-h-0 flex-1 overflow-y-auto pr-1">
              <PlanGraph aggregate={aggregate} />
            </TabsContent>
            <TabsContent value="events" className="min-h-0 flex-1 overflow-y-auto pr-1">
              <PlanEventsCard events={aggregate.events} />
            </TabsContent>
          </Tabs>
        ) : (
          documentBody
        )}
      </div>

      <Sheet open={tocOpen} onOpenChange={setTocOpen}>
        <SheetContent side="left" className="flex w-[280px] flex-col gap-0 p-0 sm:max-w-[280px]">
          <SheetHeader className="border-b border-border pr-10">
            <SheetTitle>Índice do documento</SheetTitle>
            <SheetDescription>Navegue pelas seções do documento.</SheetDescription>
          </SheetHeader>
          <div className="min-h-0 flex-1 overflow-y-auto p-4">
            <DocumentToc
              sections={sections}
              activeSectionId={activeSectionId}
              onNavigate={handleNavigateSection}
            />
          </div>
        </SheetContent>
      </Sheet>

      <Sheet open={feedbackOpen} onOpenChange={setFeedbackOpen}>
        <SheetContent side="right" className="flex w-full flex-col gap-0 p-0 sm:max-w-[400px]">
          <SheetHeader className="shrink-0 border-b border-border pr-10">
            <SheetTitle className="flex items-center gap-2">
              <MessageSquareIcon className="size-4" aria-hidden="true" />
              Feedback
              <Badge variant="secondary" className="h-5 rounded-full px-1.5 text-[11px]">
                {totalFeedbackCount}
              </Badge>
            </SheetTitle>
            <SheetDescription>
              {editableFeedback
                ? 'Selecione trechos do documento para montar rascunhos e copie o lote para o clipboard.'
                : 'Feedback enviado durante a revisão. O documento está congelado após a aprovação.'}
            </SheetDescription>
          </SheetHeader>
          <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
            <div className="flex min-h-0 flex-1 flex-col overflow-hidden p-4 pb-3">
              <FeedbackPanel
                items={feedbackItems}
                isPending={feedbackQuery.isPending}
                isError={feedbackQuery.isError}
                error={feedbackQuery.error}
                isFetching={feedbackQuery.isFetching}
                onRetry={() => void feedbackQuery.refetch()}
                editable={editableFeedback}
              />
            </div>
            {editableFeedback && (
              <div className="max-h-[60%] shrink-0 overflow-y-auto border-t border-border p-4">
                <div className="mb-2 flex items-center gap-2">
                  <MessageSquareIcon className="size-4 text-muted-foreground" aria-hidden="true" />
                  <h2 className="text-sm font-medium">Feedback em rascunho</h2>
                  <Badge variant="secondary" className="h-5 rounded-full px-1.5 text-[11px]">
                    {drafts.length}
                  </Badge>
                </div>
                <FeedbackComposer
                  drafts={drafts}
                  revision={document.revision}
                  onRemoveDraft={handleRemoveDraft}
                  onClearDrafts={handleClearDrafts}
                />
              </div>
            )}
          </div>
        </SheetContent>
      </Sheet>
    </>
  );
}
