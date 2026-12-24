# Arquitetura do Frontend

O frontend (`apps/desktop`) segue uma arquitetura **feature-based** organizada em torno de domínios funcionais, com composição centralizada em `src/app/` e componentes de interface baseados no design padrão do **shadcn/ui** (Tailwind CSS v4).

## Camadas e responsabilidades

- **`src/app/`**: composição da aplicação (`AppProviders`, `AppLayout`, `AppSidebar`, `router`, `NotFoundPage`). Conecta providers globais (`ThemeProvider`, `QueryClientProvider`, `TooltipProvider`, `BrowserRouter`), o layout padrão e as rotas.
- **`src/features/<domínio>/`**: módulos autocontidos por domínio (atualmente `plans`), contendo:
  - `pages/`: telas associadas diretamente às rotas.
  - `components/`: componentes específicos do domínio (como `PlanDocumentWorkspace`, `DocumentToc`, `MarkdownDocument`, `MermaidDiagram`, `FeedbackComposer`, `FeedbackPopover`, `FeedbackPanel`, `PlanGraph`, `PlanEventsCard`, `PlanStatusBadge`, `PlansSidebarGroup`).
  - `hooks/`: hooks TanStack Query para leitura/sincronização remota (`usePlans.ts`, `usePlanDocumentEvents.ts`).
  - `services/`: comunicação HTTP validada via Zod (`@visual-coordinator/contracts`).
  - `index.ts`: API pública da feature consumida por `src/app/`.
- **`src/components/ui/`**: primitives e blocos gerados pelo shadcn/ui (`sidebar`, `skeleton`, `card`, `badge`, `alert`, `breadcrumb`, `button`, `sheet`, `scroll-area`, `popover`, `tabs`, `textarea`, `label`, `separator`, `tooltip`, etc.).
- **`src/components/shared/`**: composições reutilizáveis de UI sem acoplamento a features (`QueryErrorAlert`, `EmptyState`, `ThemeProvider`, `ThemeToggle`).

## Layout padrão (`sidebar-01`)

O shell da aplicação usa o layout `sidebar-01` do shadcn/ui:

- **Sidebar (`AppSidebar`)**:
  - Cabeçalho com identificação do aplicativo e busca local (`SearchForm`) para filtrar planos.
  - Navegação principal (`Todos os planos` -> `/plans`).
  - Lista dinâmica de planos (`PlansSidebarGroup`) vinda do backend, com destaque da rota ativa.
- Seção `Executando agora` na mesma consulta, mostrando até três tarefas com status `running` e o plano relacionado.
- **Content (`SidebarInset`)**:
  - Barra superior fixa com `SidebarTrigger`, separador, `Breadcrumb` contextual derivado da rota atual e seletor de tema (`ThemeToggle`).
  - Área principal renderizando `<Outlet />` com a rota ativa.

## Rotas definidas

As rotas ficam declaradas em `apps/desktop/src/app/router.tsx` usando `react-router-dom`:

- `/`: redireciona para `/plans`.
- `/plans`: visão geral dos planos (`PlansOverviewPage`).
- `/plans/:planId`: detalhe de um plano com `PlanDocumentWorkspace` (documento, revisão, feedback, aprovação; em aprovado, abas `Plano`/`Tarefas`/`Eventos` com grafo React Flow e histórico) (`PlanDetailPage`).
- `/plans/:planId/tasks/:taskId`: detalhe de uma tarefa com descrição, resultado, relacionamentos e thread de logs (`TaskDetailPage`).
- `*`: fallback para rotas inexistentes (`NotFoundPage`).

## Fluxo de planejamento (documento e revisão)

`PlanDetailPage` consulta o agregado do plano (`usePlanQuery`) com estados de loading (`Skeleton`), erro (`QueryErrorAlert` com retry) e vazio (`EmptyState`). Com o agregado carregado, renderiza `PlanDocumentWorkspace`, que concentra a experiência de planejamento:

- **Cabeçalho do plano**: título, `PlanStatusBadge` com estado de revisão (`Em planejamento`, `Em revisão`, `Aprovado`) derivado de `review_state` + status do plano, descrição, revisão, `updated_at` relativo e indicador de conexão SSE/fallback de polling.
- **Estado de revisão (`review_state`)**:
  - `planning`: documento somente leitura, em construção pelo agente; sem ações de aprovação; seleção de trecho permite compor feedback (rascunhos locais).
  - `in_review`: documento bloqueado para edição do agente; exibe ações humanas **Solicitar ajustes** (abre painel de feedback) e **Aprovar plano** (vinculada à `revision` exibida). A aprovação é desabilitada se houver rascunhos locais, feedback `open`, documento vazio ou feedback ainda carregando.
  - `approved`: documento congelado (badge "aprovado · revisão N", selo "Documento congelado"); sem ações de escrita/aprovação; abas `Plano`, `Tarefas` (grafo React Flow) e `Eventos` (`PlanEventsCard` com rótulos legíveis para os novos eventos `plan.document_updated`, `plan.submitted`, `plan.feedback_submitted`, `plan.feedback_addressed` e `plan.approved`).
- **Conflito `409`**: a mutation de aprovação captura `PlansApiError` com `isConflict`/`currentRevision`, exibe alerta com a revisão tentada e a revisão atual, e oferece **Recarregar plano** (refaz documento, feedback, agregado e reset da mutation). `PlansApiError` também invalida a query do documento em caso de conflito.
- **Estados obrigatórios**: `WorkspaceLoadingSkeleton` com `Skeleton` para o carregamento do documento; `QueryErrorAlert` com retry para erro do documento; `EmptyState` para documento ausente/vazio; `FeedbackPanel` implementa loading (`Skeleton`), erro (`QueryErrorAlert` com retry), vazio (`EmptyState`) e filtro vazio; `DocumentToc` mostra mensagem quando não há seções com título.

### Layout, scroll e índice

- Layout em duas colunas no desktop: `DocumentToc` fixo/independente à esquerda (`220px`, `hidden lg:flex`) e card "Plano de migração" à direita; em telas menores o índice abre em `Sheet` lateral (`lg:hidden`).
- O corpo do documento (`MarkdownDocument`) fica dentro de `ScrollArea` com scroll próprio e independente. O TOC, a sidebar global e o painel de feedback (`Sheet` à direita, com área interna rolável) permanecem fixos/independentes: rolar o documento não desloca os demais painéis e vice-versa. A página usa altura calculada (`h-[calc(100svh-6rem)]`/`md:h-[calc(100svh-7rem)]`) sem scroll no shell inteiro.
- `DocumentToc` deriva as entradas de `sections` (apenas `level > 0` com heading não vazio), indenta por nível e usa `href="#<section.id>"`/`data-section-id` como âncoras. A navegação faz scroll suave até a seção (`scrollIntoView`) e o destaque da seção ativa é calculado por `IntersectionObserver` sobre o viewport do `ScrollArea` (com fallback para a primeira seção quando `IntersectionObserver` não existe).

### Renderização markdown e Mermaid

- `MarkdownDocument` renderiza uma `<section>` por seção do documento com `id`/`data-section-id`/`data-section-heading` e heading semântico derivado de `level`; o corpo usa `react-markdown` + `remark-gfm` com `skipHtml` (sem HTML cru) e mapeamento de elementos (títulos, parágrafos, listas/task lists, tabelas, blockquote, código, links, imagens) para classes/tokens Tailwind/shadcn.
- Blocos de código `language-mermaid` são interceptados em `pre`/`code` e delegados ao `MermaidDiagram`.
- `MermaidDiagram` carrega `mermaid` sob demanda via `import('mermaid')` (chunk separado), inicializa uma única vez com `securityLevel: 'strict'`, tema `default`/`dark` conforme `resolvedTheme` e IDs únicos sanitizados por bloco/revisão; renderiza com `Skeleton` local durante o carregamento e, em erro de parse/renderização, mostra aviso acessível + bloco com o código-fonte Mermaid. O SVG é renderizado no contêiner somente após `mermaid.render` com `securityLevel: 'strict'`. Re-renderiza quando fonte, tema ou revisão mudam.
- `PlanEventsCard` traduz os novos eventos de planejamento para rótulos em português, preservando tipos desconhecidos.

## Feedback em lote (seleção, rascunhos e clipboard)

- **Seleção de trecho**: o corpo do documento captura `mouseup`/`keyup`. Quando há seleção não colapsada dentro de uma mesma seção, normaliza o texto (espaços colapsados, limite de 800 caracteres), identifica `section.id`/heading pelo ancestral `[data-section-id]` e abre `FeedbackPopover` posicionado próximo ao trecho (coordenadas relativas ao conteúdo). Seleção fora de uma seção, entre seções ou vazia descarta o popover. Em documento aprovado ou vazio a captura é ignorada.
- **`FeedbackPopover`**: popover shadcn com trecho citado, `Textarea` de comentário (foco automático), ações Cancelar/Adicionar feedback e atalho `Ctrl/Cmd+Enter`; adicionar cria um rascunho local e limpa a seleção.
- **Rascunhos locais**: `PlanDocumentWorkspace` mantém `drafts` em estado local (`useState`) com `sectionId`, `sectionHeading`, `excerpt` e `comment`; o painel lateral (`Sheet` "Feedback") mostra o `FeedbackPanel` com os feedbacks persistidos (`GET /api/plans/:planId/feedback`, atualizado por polling de 5 s e filtros Abertos/Atendidos, estado `open`/`addressed`, trecho, comentário, nota de resolução e timestamps) e o `FeedbackComposer` com a lista de rascunhos (remover/limpar).
- **Envio via clipboard (comportamento atual, decisão T10)**: o botão "Enviar feedback (N)" do `FeedbackComposer` não chama o backend nesta versão. Ele monta um texto legível com todos os rascunhos (`formatFeedbackBatchForClipboard`: cabeçalho por revisão, seção/nome, âncora `sectionId`, trecho e comentário), copia via `navigator.clipboard.writeText` e, em sucesso, limpa os rascunhos e mostra confirmação; indisponibilidade/erro de clipboard mostram mensagem clara. O contrato `feedbackBatchSchema`, o serviço `sendFeedbackBatch` e a mutation `useSendFeedbackMutation` (com invalidação de documento/feedback/agregado/lista e tratamento de `409`) permanecem implementados e cobertos pelo teste de serviço/contratos para evolução futura.
- **Feedback em lote no backend**: o endpoint `POST /api/plans/:planId/feedback` aceita 1–50 itens (`section_id` opcional, `excerpt`, `comment`), cria o lote atômico com `batch_id`/revisão atuais e devolve `{batch_id, revision, items}`. O frontend valida a resposta com `planFeedbackListSchema` estendido (`feedbackBatchReceiptSchema`).

## Tempo real (SSE) e fallback de polling

- `usePlanDocumentEvents(planId, options)` abre `EventSource` em `GET /api/plans/:planId/document/events` quando `EventSource` está disponível e `enabled` é verdadeiro.
- Mensagens são validadas com `documentRevisionEventSchema` (`{revision}`); revisões não crescentes ou já presentes na query do documento são ignoradas. Ao receber uma revisão mais nova, invalida a query `plansKeys.document(planId)` para buscar o snapshot atual e dispara `onRevision` opcional.
- Enquanto a conexão está ativa, `fallbackPolling` é falso e `usePlanDocumentQuery` roda com `refetchInterval: false`. Sem `EventSource` ou com SSE desconectado/erro, `fallbackPolling` fica verdadeiro e a query do documento usa polling de 5 s (`FALLBACK_POLL_MS = 5000`). A query de feedback usa polling de 5 s como fallback contínuo. A interface mostra "Atualização em tempo real" ou "Tempo real indisponível · polling de 5s".
- O `EventSource` é fechado e tem handlers limpos no unmount/troca de plano; o estado do stream é isolado por `planId`.

## Hooks, serviços e contratos

- `services/plans.ts`: cliente HTTP local (`127.0.0.1:4317`) com validação Zod das respostas e envelope de erro `PlansApiError` (`status`, `code`, `currentRevision`, `current_revision`, `isConflict`). Expõe `listPlans`, `getPlan`, `getTaskDetail`, `getPlanDocument`, `getPlanFeedback`, `approvePlan`, `sendFeedbackBatch` e `planDocumentEventsUrl`.
- `hooks/usePlans.ts`: `plansKeys` (`list`, `detail`, `task`, `document`, `feedback`), queries `usePlansQuery`, `usePlanQuery`, `useTaskQuery`, `usePlanDocumentQuery`, `usePlanFeedbackQuery` com `refetchInterval` configurável (padrão 5 s), e mutations `useApprovePlanMutation`/`useSendFeedbackMutation` que invalidam documento, feedback, agregado do plano e lista; conflito `409` invalida também o documento.
- `hooks/usePlanDocumentEvents.ts`: retorna `{ connected, supported, fallbackPolling, lastRevision }`.
- Contratos Zod em `packages/contracts/src/index.ts`: `reviewStateSchema`, `feedbackStatusSchema`, `planSectionSchema`, `planDocumentSchema`, `planFeedbackSchema`, `planFeedbackListSchema`, `feedbackInputSchema`, `feedbackBatchSchema`, `documentReceiptSchema`, `documentRevisionEventSchema` e tipos inferidos.
- Componentes auxiliares: `relativeTime.ts` (formatação relativa/data) e `taskTiming.ts`.

## Dependências e primitives adicionados

- `apps/desktop/package.json`: `react-markdown` (^10.1.0), `remark-gfm` (^4.0.1) e `mermaid` (^13.0.0), compatíveis com React 19.
- Primitives shadcn adicionados em `src/components/ui/`: `popover.tsx`, `scroll-area.tsx`, `tabs.tsx`, `textarea.tsx` (além de `label`/`button`/`badge`/`sheet` já existentes/gerados).

## Testes do desktop (lacuna conhecida)

O `make check` valida o desktop apenas com `eslint` e `tsc --noEmit` (`apps/desktop/package.json` não define script `test` nem dependência de runner). Existe o teste de serviço `src/features/plans/services/plans.test.ts` em `bun:test` (8 testes, cobertura de `getPlanDocument`, `getPlanFeedback`, `approvePlan`, `sendFeedbackBatch`, URL de SSE e envelope de erro/conflito), executável manualmente com `bun test apps/desktop/src/features/plans/services/plans.test.ts`, mas não há testes de componentes/UI (seleção, popover, clipboard, scroll, SSE/fallback e estados visuais). Esses comportamentos foram validados via `lint`/`typecheck`, execução do teste de serviço e revisão guiada pelo protótipo OpenPencil, conforme a lacuna registrada nas tarefas T08/T10/T09.

## Estados obrigatórios para componentes de rede

Todo componente ou página dependente de chamadas HTTP deve implementar explicitamente três estados além do sucesso:

1. **Carregando**: placeholders usando `Skeleton` (ou `SidebarMenuSkeleton`) do shadcn/ui.
2. **Falhou**: feedback visual com `QueryErrorAlert` (baseado em `Alert` do shadcn/ui) e botão para nova tentativa (`refetch`).
3. **Empty**: mensagem clara (`EmptyState` ou texto contextual na sidebar/cards) quando não houver dados ou resultados.
