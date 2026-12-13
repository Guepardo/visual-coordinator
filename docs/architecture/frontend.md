# Arquitetura do Frontend

O frontend (`apps/desktop`) segue uma arquitetura **feature-based** organizada em torno de domínios funcionais, com composição centralizada em `src/app/` e componentes de interface baseados no design padrão do **shadcn/ui** (Tailwind CSS v4).

## Camadas e responsabilidades

- **`src/app/`**: composição da aplicação (`AppProviders`, `AppLayout`, `AppSidebar`, `router`, `NotFoundPage`). Conecta providers globais (`ThemeProvider`, `QueryClientProvider`, `TooltipProvider`, `BrowserRouter`), o layout padrão e as rotas.
- **`src/features/<domínio>/`**: módulos autocontidos por domínio (atualmente `plans`), contendo:
  - `pages/`: telas associadas diretamente às rotas.
  - `components/`: componentes específicos do domínio (como `PlanGraph`, `PlanEventsCard`, `PlansSidebarGroup`).
  - `hooks/`: hooks TanStack Query para leitura/sincronização remota.
  - `services/`: comunicação HTTP validada via Zod (`@visual-coordinator/contracts`).
  - `index.ts`: API pública da feature consumida por `src/app/`.
- **`src/components/ui/`**: primitives e blocos gerados pelo shadcn/ui (`sidebar`, `skeleton`, `card`, `badge`, `alert`, `breadcrumb`, etc.).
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
- `/plans/:planId`: detalhe de um plano com cabeçalho, grafo React Flow de tarefas/dependências e histórico de eventos (`PlanDetailPage`).
- `/plans/:planId/tasks/:taskId`: detalhe de uma tarefa com descrição, resultado, relacionamentos e thread de logs (`TaskDetailPage`).
- `*`: fallback para rotas inexistentes (`NotFoundPage`).

## Estados obrigatórios para componentes de rede

Todo componente ou página dependente de chamadas HTTP deve implementar explicitamente três estados além do sucesso:

1. **Carregando**: placeholders usando `Skeleton` (ou `SidebarMenuSkeleton`) do shadcn/ui.
2. **Falhou**: feedback visual com `QueryErrorAlert` (baseado em `Alert` do shadcn/ui) e botão para nova tentativa (`refetch`).
3. **Empty**: mensagem clara (`EmptyState` ou texto contextual na sidebar/cards) quando não houver dados ou resultados.
