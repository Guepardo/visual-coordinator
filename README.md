# Visual Coordinator

Visual Coordinator é um aplicativo desktop para coordenar e acompanhar **planos de execução** compostos por tarefas com dependências (DAG). O objetivo é dar visibilidade visual ao progresso de trabalhos executados por pessoas, agentes ou automações, mantendo um modelo único de plano, tarefas, dependências, eventos e logs.

## Objetivo

- Representar planos como grafos de tarefas com dependências.
- Permitir que agentes/automações criem e atualizem planos e tarefas por uma API/CLI estável.
- Exibir no desktop o estado atual, o histórico de eventos e os logs operacionais de cada tarefa.
- Manter as regras de negócio (transições, dependências e consistência) no backend, fora da interface.

## Arquitetura (alto nível)

O projeto é um monorepo com três partes principais:

- **`apps/desktop`**: aplicação desktop em **Tauri v2** com frontend **React + TypeScript** (Vite, Tailwind CSS v4, shadcn/ui, TanStack Query, React Flow). Renderiza a interface e consome o backend por HTTP.
- **`apps/backend`**: servidor **HTTP em Go** (processo independente) responsável pelas regras de negócio, persistência em **SQLite** e exposição da API REST.
- **`apps/cli`**: cliente **CLI em Go** que chama a API HTTP para uso por agentes e automações (sem regras de negócio locais).
- **`packages/contracts`**: schemas/tipos compartilhados (Zod) para validar contratos consumidos pelo frontend.

O frontend **não** acessa banco de dados e **não** chama Rust diretamente para dados de negócio. O Tauri atua como shell desktop e gerencia o ciclo de vida do backend como sidecar.

## Diagrama de componentes

```mermaid
flowchart TB
  U[Usuário] -->|interage| D
  AG[Agente / Automação] -->|executa comandos| CLI[CLI Go\napps/cli]

  subgraph D[Aplicativo Desktop - Tauri v2]
    FE[Frontend React + TypeScript\napps/desktop/src]
    TAURI[Shell Tauri / Rust\napps/desktop/src-tauri]
  end

  subgraph B[Backend HTTP - Go\napps/backend]
    API[API REST\n127.0.0.1:4317]
    APP[Application\ncasos de uso]
    DOM[Domain\nplanos, tarefas, regras]
    REPO[Adapters SQLite\nrepositórios]
    DB[(SQLite)]
    API --> APP
    APP --> DOM
    APP --> REPO
    REPO --> DB
  end

  FE -->|GET/POST /api/plans/*\nGET /health| API
  CLI -->|/api/cli/*| API
  TAURI -.->|inicia / monitora / encerra sidecar| API
  CONTRACTS[packages/contracts\nschemas Zod] -.->|validação de contrato| FE
```

## Componentes

### Frontend (Tauri + React)

- **Shell Tauri (`apps/desktop/src-tauri`)**: empacota o app desktop. No modo desktop, compila e inicia o backend como sidecar (`backend-*`) e o encerra ao sair.
- **Frontend (`apps/desktop/src`)**: interface feature-based.
  - `app/`: providers, layout (`sidebar-01` do shadcn/ui), sidebar e rotas (`react-router-dom`).
  - `features/plans/`: páginas, componentes (grafo React Flow), hooks TanStack Query e serviços HTTP do domínio de planos.
  - `components/ui` e `components/shared`: primitives shadcn/ui e componentes compartilhados (loading/erro/vazio).

```mermaid
flowchart LR
  subgraph FE[Frontend apps/desktop/src]
    APP[app/\nproviders + layout + router]
    PAGES[features/plans/pages]
    COMP[features/plans/components\nReact Flow / UI do domínio]
    HOOKS[features/plans/hooks\nTanStack Query]
    SVC[features/plans/services\nHTTP + validação]
    UI[components/ui + shared\nshadcn/ui]
  end

  APP --> PAGES
  PAGES --> COMP
  PAGES --> HOOKS
  HOOKS --> SVC
  COMP --> UI
  PAGES --> UI
  SVC -->|fetch| API[(Backend /api)]
```

### Backend HTTP (Go)

- **`cmd`/`src/main.go`**: composição da aplicação, configuração de porta/banco e lifecycle do servidor HTTP.
- **`internal/domain`**: entidades e regras centrais (plan/task, transições, invariantes).
- **`internal/application`**: casos de uso que orquestram o domínio e dependem de interfaces.
- **`internal/adapters/http`**: handlers/DTOs HTTP; traduz requisições/respostas sem conter regra de negócio.
- **`internal/adapters/persistence/sqlite`**: implementação dos repositórios e acesso SQLite.

```mermaid
flowchart LR
  C[Cliente HTTP\nFrontend ou CLI] --> H[Adapters HTTP]
  subgraph BE[Backend Go]
    H --> A[Application\ncasos de uso]
    A --> D[Domain\nregras e invariantes]
    A --> P[Portas / interfaces]
    S[Adapter SQLite] -. implementa .-> P
    S --> DB[(SQLite)]
    M[main / infraestrutura] --> H
    M --> A
    M --> S
  end
```

### CLI

O `apps/cli` expõe comandos para agentes/automações interagirem com o mesmo backend HTTP (`/api/cli/...`). Ele não replica regras de domínio; apenas envia comandos e apresenta respostas.

## API (visão geral)

- `GET /health` — status do backend.
- `GET /api/plans` — lista planos (inclui resumo de tarefas em execução).
- `GET /api/plans/:planId` — detalhe agregado do plano (tarefas, dependências, eventos).
- `GET /api/plans/:planId/tasks/:taskId` — detalhe da tarefa (relacionamentos, eventos, logs).
- `/api/cli/...` — comandos para clientes de automação/agentes.

## Desenvolvimento

Pré-requisitos: Bun, Go e dependências do Tauri para rodar o app desktop.

```sh
# instalar dependências
make setup

# rodar backend + frontend web (Vite)
make dev

# rodar app desktop (Tauri + sidecar)
make dev-tauri

# checagens (lint, typecheck, testes, format)
make check
```

Variáveis úteis (ver `.env.example`): `PORT` (padrão `4317`) e `DATABASE_PATH`.

## Documentação

- [`docs/architecture/overview.md`](docs/architecture/overview.md) — visão geral da arquitetura
- [`docs/architecture/frontend.md`](docs/architecture/frontend.md) — arquitetura do frontend
- [`docs/architecture/sidecar.md`](docs/architecture/sidecar.md) — integração Tauri/sidecar
- [`docs/decisions/`](docs/decisions/) — decisões arquiteturais (ADRs)
- [`AGENTS.md`](AGENTS.md) — diretrizes para agentes/desenvolvedores
