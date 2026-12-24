# ADR-004 — Fluxo de planejamento com documento markdown versionado

## Contexto

O planejamento de um plano era feito de forma implícita: o agente criava tarefas diretamente
via CLI e o humano só acompanhava a execução. Faltava um artefato de planejamento revisável
pelo humano antes de liberar a criação de tarefas, sem obrigar o agente a reenviar o documento
inteiro a cada ajuste (o que gastaria tokens e perderia a identidade das seções).

A feature precisa cobrir: um documento markdown por plano, editável pelo agente de forma
cirúrgica via CLI, visualizado em tempo real no desktop com Mermaid e índice lateral, com
feedback humano em lote ancorado em trechos e seções, e uma aprovação humana explícita que
habilita a criação de tarefas. O plano continua com o enum de status existente
(`draft | active | completed | cancelled`).

## Decisão

1. **Documento normalizado em seções** (`plan_documents`, `plan_sections`) com IDs opacos e
   estáveis (`sec_...`). O markdown canônico é composto deterministicamente a partir das
   seções; headings ATX fora de blocos de código iniciam seções e o preâmbulo vira uma seção
   `level: 0`. Operações de escrita: `replace` (parse completo), `add`, `set` (corpo e,
   opcionalmente, heading/level), `append` e `remove`. Alterar heading/corpo preserva o ID da
   seção; remover é definitivo. Limites no domínio: 128 KiB por documento, 32 KiB por seção,
   100 seções, UTF-8 válido e sem NUL.
2. **Ciclo de revisão derivado, não persistido como status do plano.** `plan_documents` guarda
   `revision`, `submitted_revision`, `submitted_at`, `approved_revision` e `approved_at`. A
   revisão corrente é o relógio monotônico do documento: toda mutação confirmada incrementa a
   revisão exatamente uma vez, na mesma transação da gravação e do evento de auditoria, e exige
   `if_revision` (optimistic concurrency; divergência retorna `409` com `current_revision`).
   O estado derivado é:
   - `planning`: documento ausente (`revision == 0`) ou `submitted_revision != revision` e sem
     aprovação da revisão atual;
   - `in_review`: `submitted_revision == revision` e ainda sem aprovação;
   - `approved`: `approved_revision == revision` e plano `active` ou `completed`.
     O enum de status do plano permanece `draft|active|completed|cancelled`.
3. **Submissão, feedback e aprovação.** O agente submete a revisão atual via CLI (`submit`),
   que exige documento não vazio, `revision >= 1`, não estar `in_review` e nenhum feedback
   `open`. O envio de feedback humano é um lote atômico de 1 a 50 itens (`plan_feedback`) com
   `batch_id` comum, ancorado em `section_id` (ou geral, quando vazio), `excerpt`, `comment` e
   a `revision` corrente; aceitar o lote em `in_review` limpa `submitted_revision`/`submitted_at`
   e devolve o documento a `planning`. Feedback nasce `open` e só transita uma vez para
   `addressed` via CLI (`resolve`), sem reabertura. A aprovação é **exclusiva do frontend**
   (`POST /api/plans/:planId/document/approve` com `{revision}`): exige plano `draft`,
   `review_state == "in_review"`, documento não vazio e nenhum feedback aberto; na mesma
   transação grava `approved_revision`/`approved_at`, muda o plano `draft -> active` e grava
   `plan.approved`. Não existe comando CLI de aprovação. Após a aprovação o documento é
   congelado (`active`/`completed`/`cancelled`) e não há reabertura na v1.
4. **Gate de criação de tarefas.** `CreateTask` exige plano `active` **e**
   `approved_revision == revision` do documento (senão `409`). O endpoint genérico de transição
   de plano também rejeita `draft -> active`; apenas a rota de aprovação ativa um plano.
5. **Eventos de auditoria sem conteúdo do documento.** Cada mutação grava exatamente um evento
   em `events` (`task_id` nulo): `plan.document_updated {revision, op, section_id?}`,
   `plan.submitted`, `plan.feedback_submitted {batch_id, count, revision}`,
   `plan.feedback_addressed {feedback_id}` e `plan.approved {revision}`. O markdown nunca entra
   no payload do evento.
6. **Tempo real via SSE com fallback de polling.** O backend mantém um hub em memória
   (`internal/infrastructure/events`) por plano, best-effort, no processo único do sidecar.
   Após o commit de cada mutação/aprovação o serviço publica apenas `{revision}` (sem
   conteúdo), e `GET /api/plans/:planId/document/events` transmite `text/event-stream` com
   `id` igual à revisão. Conflitos/erros não publicam. O frontend usa `EventSource` para
   invalidar a query do documento e ativa polling de 5 segundos quando SSE está indisponível
   ou desconectado; ao (re)conectar, busca o snapshot atual.
7. **CLI como cliente fino de edição.** As escritas recebem markdown cru via `--file -`
   (stdin) ou caminho, exigem `--if-revision` em toda mutação e imprimem recibos mínimos
   (`revision`, `section_id` quando houver). `doc outline` imprime metadados compactos;
   `doc show` imprime markdown puro em modo human (ou uma seção com `--section`). O CLI valida
   apenas presença/formato local; estado, revisão, limites e permissões ficam no backend.
   Não há comando de aprovação no CLI.
8. **Histórico e persistência.** A v1 mantém apenas a revisão atual e os eventos de auditoria;
   não há snapshots de conteúdo. A migration `003_planning_workflow.sql` apenas adiciona
   `plan_documents`, `plan_sections` e `plan_feedback` (com `CHECK` de `level` 0–6 e
   `status IN ('open','addressed')`), sem alterar o schema de `plans`, `tasks` ou `events`.
9. **Frontend de revisão.** Documento somente leitura na UI (edição exclusiva do agente via
   CLI); índice lateral derivado de `sections` com âncoras por `section.id` e destaque por
   `IntersectionObserver`; renderização com `react-markdown` + `remark-gfm` sem HTML cru;
   Mermaid em componente lazy com `securityLevel: 'strict'` e fallback para o código em erro;
   seleção de trecho abre popover de comentário e cria rascunhos locais; ações humanas de
   aprovar e solicitar ajustes aparecem apenas em `in_review`, com conflito `409` exibindo a
   revisão atual e recarregando o plano.

## Alternativas descartadas

- **Blob único de markdown com substituição integral.** Simples de persistir, mas obriga o
  agente a reenviar o documento inteiro a cada ajuste (alto custo de tokens), torna frágil a
  âncora de feedback por trecho/seção e não oferece IDs estáveis nem concorrência otimista
  granular. Foi descartada em favor das seções normalizadas e operações cirúrgicas.
- **Adicionar `in_review` (ou `approved`) ao enum/CHECK de status do plano.** Exigiria
  recriar a tabela `plans`/CHECK constraint (rebuild em SQLite) e misturaria o ciclo de
  revisão do documento com o ciclo de execução do plano; um plano aprovado e ainda em
  execução não é um status distinto de `active`. O ciclo derivado de `submitted_revision` e
  `approved_revision` mantém o schema de `plans` intacto e evita estados duplicados.
- **Patches por linha (diff unificado / edição de linhas).** Ajustes por linha são sensíveis a
  deslocamentos, exigem algoritmo de aplicação de patch e tornam a auditoria e a validação de
  limites mais complexas. Seções normalizadas com IDs opacos oferecem edição cirúrgica com
  operações explícitas (`add`/`set`/`append`/`remove`) e validação de integridade mais simples.
- **WebSocket ou polling como mecanismo principal de tempo real.** WebSocket adiciona
  complexidade de protocolo para um único payload `{revision}`; polling puro a 5 s é simples
  mas tem latência e carga desnecessária. SSE unidirecional + hub em memória resolve o caso
  com baixo custo, mantendo o polling como fallback.

## Consequências e impacto

- **Schema:** migration 003 adiciona três tabelas novas e índices; `plans`/`tasks`/`events`
  permanecem iguais. `plan_sections.position` é único por plano e reindexado em transação nas
  operações de inserção/remoção.
- **Backend:** novas regras puras de domínio (`DeriveReviewState`, `EnsureDocumentEditable`,
  `EnsureCanSubmit`, `EnsureCanApprove`, `EnsureCanCreateTasks`, `TransitionFeedback`),
  novos casos de uso no `planapp.Service`, métodos no repositório SQLite, novos handlers HTTP
  (`/api/plans/:planId/document`, `.../document/events`, `.../document/approve`,
  `.../feedback` e `/api/cli/...`), erros de conflito de revisão com `current_revision` no
  envelope existente e o hub `internal/infrastructure/events` injetado no serviço/apresentação.
  Os handlers continuam finos e o domínio permanece independente de HTTP/SQLite.
- **Contratos:** `packages/contracts` ganha schemas Zod para documento, seções, feedback,
  recibo, evento de revisão e estado de revisão; o frontend valida todas as respostas.
- **CLI:** novos comandos `vc plan doc outline|show|replace|set|append|add|remove`,
  `vc plan submit` e `vc plan feedback list|resolve`, mantendo o cliente HTTP fino, sem
  regras de negócio e sem aprovação.
- **Frontend:** `PlanDetailPage` passa a compor o `PlanDocumentWorkspace` (TOC, markdown,
  Mermaid, painel/compositor/popover de feedback, abas no estado aprovado) e o hook
  `usePlanDocumentEvents` com fallback de polling. Dependências novas: `react-markdown`,
  `remark-gfm`, `mermaid`; primitives shadcn adicionados: `popover`, `scroll-area`, `tabs`,
  `textarea`.
- **Divergência registrada (T10):** na versão atual da UI, o botão "Enviar feedback (N)"
  copia o lote formatado para o clipboard do usuário (`navigator.clipboard.writeText`) e não
  chama `POST /api/plans/:planId/feedback`; os rascunhos ficam locais até essa cópia, conforme
  decisão explícita de T10. O endpoint, o contrato, o serviço e a mutation
  `useSendFeedbackMutation` permanecem implementados no backend/frontend e cobertos por
  testes de backend, contratos e serviço (`plans.test.ts`, executado via `bun test`) para
  evolução futura; o `make check` não executa testes do pacote desktop.
- **Operação:** o hub SSE é em memória e best-effort (processo único do sidecar). Em caso de
  queda/reconexão, o cliente busca o snapshot atual; notificações podem ser descartadas para
  assinantes lentos sem bloquear o publisher. Não há histórico de conteúdo por revisão na v1.
- **Testes:** domínio/aplicação/HTTP/SQLite/hub no backend, CLI com `httptest`/stdin,
  contratos Zod; o desktop não possui runner de testes configurado no `make check`
  (validação por lint/typecheck), lacuna registrada no relatório final.
