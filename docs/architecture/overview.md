# Visão geral

O aplicativo é um monorepo Bun com quatro partes independentes:

- `apps/desktop`: shell Tauri v2 e frontend React/TypeScript.
- `apps/backend`: servidor HTTP em Go executado como processo independente.
- `apps/cli`: cliente CLI (`vc`) em Go que consome a API HTTP do backend.
- `packages/contracts`: schemas Zod compartilhados entre consumidores.

O frontend não chama Rust nem acessa dados diretamente. Ele consulta o backend por HTTP REST em `127.0.0.1:4317` e consome SSE em `GET /api/plans/:planId/document/events`. O Tauri é responsável apenas por iniciar, monitorar e encerrar o sidecar.

O backend mantém o modelo de planos e tarefas em SQLite, acessível somente por ele. O schema é versionado por migrations, e as regras de transição, dependência, autorização e planejamento ficam no domínio e nos casos de uso, antes dos adapters HTTP.

Internamente, o backend separa: domínio puro (`internal/domain`), casos de uso e porta de repositório (`internal/application/plan`), adapter HTTP dividido em roteamento/handlers/request-response (`internal/adapters/http`), persistência SQLite separada em conexão/migrações, repositório por agregado e eventos transacionais (`internal/adapters/persistence/sqlite`), hub SSE em memória (`internal/infrastructure/events`) e configuração de inicialização (`internal/infrastructure/config`). Erros da aplicação são tipados (`not_found`, `invalid_request`, `forbidden`, `conflict` e `internal_error`) e traduzidos para status HTTP uma única vez no adapter HTTP; erros internos não expõem detalhes de SQL. Conflitos de revisão do documento adicionam `current_revision` ao envelope de erro existente.

As consultas do desktop usam `/api/plans`; a resposta da listagem inclui os planos e até três resumos das tarefas em execução para a sidebar. Os comandos dos agentes usam `/api/cli/...`; ambos passam pelos mesmos casos de uso e repositórios. O executável `apps/cli` é um cliente HTTP sem regras de negócio, destinado a agentes e automações do mundo real. Ele também segue Clean Architecture (composição em `src/main.go`, casos de uso/porta em `internal/application/coordinator`, adapters de entrada/HTTP/saída em `internal/adapters/*`), sem camada de domínio própria. O detalhe de um plano agrega tarefas, dependências e eventos para a visualização React Flow. O detalhe de uma tarefa é consultado separadamente em `/api/plans/:planId/tasks/:taskId`, agregando a tarefa, seus relacionamentos, eventos de ciclo de vida e logs operacionais. O detalhe do plano agora inclui o documento de planejamento, revisão, feedback e aprovação (ver abaixo). A organização interna do frontend, rotas e padrões de interface está detalhada em [`docs/architecture/frontend.md`](./frontend.md).

## Fluxo de planejamento

Cada plano tem no máximo um documento markdown versionado, normalizado em seções (`plan_sections`) com IDs opacos e estáveis (`sec_...`). O documento canônico é composto a partir das seções (headings ATX fora de blocos de código iniciam seções; o preâmbulo vira seção `level: 0`).

### Ciclo de revisão e estados derivados

O enum de status do plano continua `draft|active|completed|cancelled`. O ciclo de revisão é derivado de `plan_documents` (`revision`, `submitted_revision`, `approved_revision`) combinado com o status do plano:

- `planning`: documento ausente (`revision == 0` ou `GET document` com `sections: []`, `markdown: ""`) ou `submitted_revision != revision` e sem aprovação da revisão atual.
- `in_review`: `submitted_revision == revision` e ainda sem aprovação.
- `approved`: `approved_revision == revision` e plano `active` ou `completed`.

Mutação de documento só é permitida com plano `draft` e `review_state == "planning"`; em `in_review`/aprovado retorna `409`. Toda mutação exige `if_revision` e incrementa a revisão exatamente uma vez na mesma transação da gravação e do evento. Divergência de revisão retorna `409` com `current_revision` no envelope de erro. Limites validados no domínio: 128 KiB por documento, 32 KiB por seção, 100 seções, UTF-8 válido e sem NUL.

Operações de escrita: `replace` (parse completo, substitui tudo), `add` (cria seção, opcional `after`), `set` (substitui corpo e opcionalmente heading/level), `append` (acrescenta ao corpo) e `remove` (exclui; definitivo). Alterar heading/corpo preserva o ID da seção.

### Submissão, feedback e aprovação

- `submit` (CLI): exige documento existente/não vazio, `revision >= 1`, não estar `in_review` e nenhum feedback `open`; define `submitted_revision = revision`, `submitted_at` e grava `plan.submitted`.
- Feedback humano: lote atômico de 1 a 50 itens com `batch_id` comum, `revision` atual, `section_id` (ou geral quando vazio), `section_heading` snapshot e `excerpt`/`comment`. Aceito com plano `draft` (inclusive `in_review`); quando `in_review`, limpa `submitted_revision`/`submitted_at` e volta a `planning`. Rejeitado em `active`/`completed`/`cancelled`. Itens nascem `open` e só transitam uma vez para `addressed` via CLI (`resolve`), com `addressed_at`, `addressed_by` e evento `plan.feedback_addressed`; sem reabertura na v1.
- Aprovação: exclusiva do frontend em `POST /api/plans/:planId/document/approve` com `{revision}`. Exige plano `draft`, `submitted_revision == revision` (`in_review`), documento não vazio e nenhum feedback `open`. Atomicamente grava `approved_revision`/`approved_at`, muda o plano `draft -> active` e grava `plan.approved`. Não existe comando CLI de aprovação. Após aprovação o documento é congelado (`active`/`completed`/`cancelled`) e não há reabertura na v1.
- Gate de criação de tarefas: `CreateTask` só é permitido com plano `active` e `approved_revision == revision`; caso contrário retorna `409`. O endpoint genérico de transição também rejeita `draft -> active`; apenas a rota de aprovação ativa um plano.

### Persistência (migration 003)

A migration `003_planning_workflow.sql` apenas adiciona tabelas novas; `plans`, `tasks`, `events` e demais tabelas existentes não mudam de schema:

- `plan_documents`: `plan_id` PK/FK `plans(id) ON DELETE CASCADE`, `revision`, `submitted_revision`, `submitted_at`, `approved_revision`, `approved_at`, `updated_by`, `created_at`, `updated_at`.
- `plan_sections`: `id` PK, `plan_id` FK, `position` (único por plano, reindexado em transação), `level` CHECK 0–6 (0 = preâmbulo), `heading`, `body_markdown`, timestamps; índice `(plan_id, position)`.
- `plan_feedback`: `id` PK, `plan_id` FK, `batch_id`, `revision`, `section_id` FK opcional `ON DELETE SET NULL`, `section_heading`, `excerpt`, `comment`, `status` CHECK `open|addressed`, `resolution_note`, `addressed_by`, `created_at`, `addressed_at`; índices `(plan_id, status, created_at)` e `(batch_id)`.

Eventos de auditoria novos em `events` (`task_id` nulo, sem conteúdo do documento): `plan.document_updated {revision, op, section_id?}`, `plan.submitted`, `plan.feedback_submitted {batch_id, count, revision}`, `plan.feedback_addressed {feedback_id}`, `plan.approved {revision}`. Histórico: apenas revisão atual + eventos de auditoria (sem snapshots de conteúdo na v1).

### Tempo real (SSE)

`GET /api/plans/:planId/document/events` responde `text/event-stream` e transmite eventos com `{revision}` (`id` = revisão) somente após o commit de mutações/aprovação. O hub em memória (`internal/infrastructure/events.Hub`) é por plano, best-effort, no processo único do sidecar; assinantes lentos podem perder notificações sem bloquear o publisher. Erros/conflitos não publicam. Ao conectar/reconectar, o cliente busca o snapshot atual via `GET document`. O frontend usa SSE para invalidar a query do documento e ativa fallback de polling de 5 s quando indisponível.

### API HTTP

Leitura/pessoas (desktop):

- `GET /api/plans/:planId/document` → `plan_id`, `revision`, `review_state`, `submitted_revision`, `approved_revision`, `updated_at`, `updated_by`, `markdown`, `sections[{id, position, level, heading, body_markdown}]`. Plano inexistente retorna `404`; plano sem documento retorna `200` com `revision: 0`, `review_state: "planning"`, `sections: []`, `markdown: ""`.
- `GET /api/plans/:planId/document/events` → SSE `text/event-stream` com `{revision}`.
- `POST /api/plans/:planId/document/approve` `{revision}` → recibo da aprovação (e ativação do plano).
- `GET /api/plans/:planId/feedback` (opcional `?open=true`) → `{items: [...]}`.
- `POST /api/plans/:planId/feedback` `{items:[{section_id, excerpt, comment}]}` → lote (`201`).

Comandos CLI (`/api/cli`):

- `PUT /api/cli/plans/:planId/document` `{if_revision, markdown}` → recibo.
- `POST /api/cli/plans/:planId/document/sections` `{if_revision, heading, level, body_markdown, after_section_id?}` → recibo.
- `PATCH /api/cli/plans/:planId/document/sections/:sectionId` `{if_revision, heading?, level?, body_markdown?, append_markdown?}` → recibo.
- `DELETE /api/cli/plans/:planId/document/sections/:sectionId?if_revision=N` → recibo.
- `POST /api/cli/plans/:planId/submit` `{if_revision}` → recibo.
- `POST /api/cli/feedback/:feedbackId/resolve` `{note}` → feedback atualizado.

Erros usam o envelope existente com códigos `not_found`, `invalid_request`, `conflict`, `forbidden` e `internal_error`; conflitos de revisão incluem `current_revision`.

### CLI

Novos comandos no `vc` (detalhados no `README.md`):

```text
vc plan doc outline <plan-id>
vc plan doc show <plan-id> [--section <section-id>]
vc plan doc replace <plan-id> --if-revision N --file -|path
vc plan doc set <plan-id> <section-id> --if-revision N [--heading ...] [--level N] --file -|path
vc plan doc append <plan-id> <section-id> --if-revision N --file -|path
vc plan doc add <plan-id> --if-revision N --heading <text> [--level N] [--after <section-id>] --file -|path
vc plan doc remove <plan-id> <section-id> --if-revision N
vc plan submit <plan-id> --if-revision N
vc plan feedback list <plan-id> [--open]
vc plan feedback resolve <feedback-id> [--note "..."]
```

A escrita recebe markdown cru via `--file -` (stdin) ou caminho; toda mutação exige `--if-revision`; mutações imprimem apenas o recibo (`revision`, `section_id` quando houver). `show` imprime markdown puro em modo human; `outline` imprime metadados compactos; `feedback list/resolve` formatam os itens do feedback. O CLI valida apenas presença/formato local; estado, revisão, limites e permissões ficam no backend, e não há comando de aprovação. A futura skill `vc-planning` (fora desta entrega) ensinará o ciclo `outline -> doc -> submit -> feedback -> resolve -> submit` sem aprovar.

## Frontend (visão de planejamento)

`PlanDetailPage` compõe o `PlanDocumentWorkspace`: indicação de estado (`planning`/`in_review`/`approved` derivado de `review_state` e status do plano), revisão/`updated_at`, índice lateral (`DocumentToc`), documento somente leitura (`MarkdownDocument` com `react-markdown` + `remark-gfm`, sem HTML cru), diagramas Mermaid carregados sob demanda com `securityLevel: 'strict'` e fallback para o código em erro, seleção de trecho que abre `FeedbackPopover` para criar rascunhos locais, painel de feedback (`FeedbackPanel`) e ações humanas de aprovar/solicitar ajustes apenas em `in_review` com conflito `409` exibindo a revisão atual e recarregando. Na revisão atual, o botão de envio do `FeedbackComposer` copia o lote formatado para o clipboard do usuário e não chama o backend (decisão registrada em T10/ADR-004), embora o endpoint e a mutation existam. Em `approved`, o workspace exibe abas `Plano`/`Tarefas`/`Eventos` com grafo e histórico. Serviços e hooks em `features/plans` (`usePlanDocumentQuery`, `usePlanFeedbackQuery`, `usePlanDocumentEvents`, `useApprovePlanMutation`, `useSendFeedbackMutation`) e contratos em `packages/contracts`. Detalhes em [`docs/architecture/frontend.md`](./frontend.md).
