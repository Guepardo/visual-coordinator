# Visão geral

O aplicativo é um monorepo Bun com quatro partes independentes:

- `apps/desktop`: shell Tauri v2 e frontend React/TypeScript.
- `apps/backend`: servidor HTTP em Go executado como processo independente.
- `apps/cli`: cliente CLI (`vc`) em Go que consome a API HTTP do backend.
- `packages/contracts`: schemas Zod compartilhados entre consumidores.

O frontend não chama Rust nem acessa dados diretamente. Ele consulta o backend por HTTP REST em `127.0.0.1:4317`. O Tauri é responsável apenas por iniciar, monitorar e encerrar o sidecar.

O backend mantém o modelo de planos e tarefas em SQLite, acessível somente por ele. O schema é versionado por migrations, e as regras de transição, dependência e autorização ficam no domínio e nos casos de uso, antes dos adapters HTTP.

Internamente, o backend separa: domínio puro (`internal/domain`), casos de uso e porta de repositório (`internal/application/plan`), adapter HTTP dividido em roteamento/handlers/request-response (`internal/adapters/http`), persistência SQLite separada em conexão/migrações, repositório por agregado e eventos transacionais (`internal/adapters/persistence/sqlite`), além de configuração de inicialização (`internal/infrastructure/config`). Erros da aplicação são tipados (`not_found`, `invalid_request`, `forbidden`, `conflict` e `internal_error`) e traduzidos para status HTTP uma única vez no adapter HTTP; erros internos não expõem detalhes de SQL.

As consultas do desktop usam `/api/plans`; a resposta da listagem inclui os planos e até três resumos das tarefas em execução para a sidebar. Os comandos dos agentes usam `/api/cli/...`; ambos passam pelos mesmos casos de uso e repositórios. O executável `apps/cli` é um cliente HTTP sem regras de negócio, destinado a agentes e automações do mundo real. Ele também segue Clean Architecture (composição em `src/main.go`, casos de uso/porta em `internal/application/coordinator`, adapters de entrada/HTTP/saída em `internal/adapters/*`), sem camada de domínio própria. O detalhe de um plano agrega tarefas, dependências e eventos para a visualização React Flow. O detalhe de uma tarefa é consultado separadamente em `/api/plans/:planId/tasks/:taskId`, agregando a tarefa, seus relacionamentos, eventos de ciclo de vida e logs operacionais.

A organização interna do frontend, rotas e padrões de interface está detalhada em [`docs/architecture/frontend.md`](./frontend.md).
