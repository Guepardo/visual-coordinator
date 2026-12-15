# Visual Coordinator

Visual Coordinator is a desktop application for coordinating and tracking **execution plans** made of tasks with dependencies (a DAG). Its goal is to provide visual visibility into work executed by people, agents, or automations, while keeping a single model for plans, tasks, dependencies, events, and logs.

## Goal

- Represent plans as task graphs with dependencies.
- Let agents/automations create and update plans and tasks through a stable API/CLI.
- Show current state, event history, and operational logs for each task in the desktop app.
- Keep business rules (state transitions, dependencies, and consistency) in the backend, outside the UI.

## Architecture (high level)

This project is a monorepo with three main parts:

- **`apps/desktop`**: a **Tauri v2** desktop application with a **React + TypeScript** frontend (Vite, Tailwind CSS v4, shadcn/ui, TanStack Query, React Flow). It renders the UI and consumes the backend over HTTP.
- **`apps/backend`**: an independent **Go HTTP** server responsible for business rules, **SQLite** persistence, and the REST API.
- **`apps/cli`**: a **Go CLI** client that calls the HTTP API for agents and automations (no local business rules).
- **`packages/contracts`**: shared schemas/types (Zod) used to validate contracts consumed by the frontend.

The frontend does **not** access the database and does **not** call Rust directly for business data. Tauri acts as the desktop shell and manages the backend sidecar lifecycle.

## Component diagram

```mermaid
flowchart TB
  U[User] -->|interacts| D
  AG[Agent / Automation] -->|runs commands| CLI[Go CLI\napps/cli]

  subgraph D[Desktop App - Tauri v2]
    FE[React + TypeScript Frontend\napps/desktop/src]
    TAURI[Tauri / Rust Shell\napps/desktop/src-tauri]
  end

  subgraph B[HTTP Backend - Go\napps/backend]
    API[REST API\n127.0.0.1:4317]
    APP[Application\nuse cases]
    DOM[Domain\nplans, tasks, rules]
    REPO[SQLite Adapters\nrepositories]
    DB[(SQLite)]
    API --> APP
    APP --> DOM
    APP --> REPO
    REPO --> DB
  end

  FE -->|GET/POST /api/plans/*\nGET /health| API
  CLI -->|/api/cli/*| API
  TAURI -.->|starts / monitors / stops sidecar| API
  CONTRACTS[packages/contracts\nZod schemas] -.->|contract validation| FE
```

## Components

### Frontend (Tauri + React)

- **Tauri shell (`apps/desktop/src-tauri`)**: packages the desktop app. In desktop mode, it builds and starts the backend as a sidecar (`backend-*`) and stops it on exit.
- **Frontend (`apps/desktop/src`)**: feature-based UI.
  - `app/`: providers, layout (`shadcn/ui` `sidebar-01`), sidebar, and routes (`react-router-dom`).
  - `features/plans/`: pages, components (React Flow graph), TanStack Query hooks, and HTTP services for the plans domain.
  - `components/ui` and `components/shared`: shadcn/ui primitives and shared components (loading/error/empty states).

```mermaid
flowchart LR
  subgraph FE[Frontend apps/desktop/src]
    APP[app/\nproviders + layout + router]
    PAGES[features/plans/pages]
    COMP[features/plans/components\nReact Flow / domain UI]
    HOOKS[features/plans/hooks\nTanStack Query]
    SVC[features/plans/services\nHTTP + validation]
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

### HTTP Backend (Go)

- **`src/main.go`**: application composition, port/database configuration, and HTTP server lifecycle.
- **`internal/domain`**: core entities and rules (plan/task, transitions, invariants).
- **`internal/application`**: use cases that orchestrate the domain and depend on interfaces.
- **`internal/adapters/http`**: HTTP handlers/DTOs; translates requests/responses without business rules.
- **`internal/adapters/persistence/sqlite`**: repository implementations and SQLite access.

```mermaid
flowchart LR
  C[HTTP Client\nFrontend or CLI] --> H[HTTP Adapters]
  subgraph BE[Go Backend]
    H --> A[Application\nuse cases]
    A --> D[Domain\nrules and invariants]
    A --> P[Ports / interfaces]
    S[SQLite Adapter] -. implements .-> P
    S --> DB[(SQLite)]
    M[main / infrastructure] --> H
    M --> A
    M --> S
  end
```

### CLI

`apps/cli` (`vc`) is an HTTP client for agents and automations. It talks to the same backend (`/api/cli/...` and `/api/plans/...`) and does not duplicate domain rules.

## CLI

The CLI binary is `vc` (source: `apps/cli`, build: `bun run --cwd apps/cli build`).

### Configuration

Global flags (also available as environment variables):

- `--server <url>` / `VISUAL_COORDINATOR_URL` — backend URL (default: `http://127.0.0.1:4317`).
- `--agent-id <id>` / `VISUAL_COORDINATOR_AGENT_ID` — agent identity sent as `X-Agent-Id`.
- `--output human|json` — output format (default: `human`).

### Orchestrator commands

Used to define the plan structure, dependencies, and high-level lifecycle:

- `vc plan create --title <title> [--description <text>]` — create a new plan.
- `vc task create <plan-id> --title <title> [--spec <text>] [--position <n>]` — add a task to a plan.
- `vc task dependency add <task-id> --depends-on <task-id>` — declare that a task depends on another task.
- `vc task dependency remove <task-id> --depends-on <task-id>` — remove a task dependency.
- `vc plan transition <plan-id> --to <status>` — transition the plan state.
- `vc plan list` — list plans (includes running task summaries).
- `vc plan show <plan-id>` — inspect the aggregated plan (tasks, dependencies, events).

### Worker commands

Used by an execution agent to claim work, report progress, and publish results:

- `vc task show <task-id>` — read task details (spec, status, assignment, logs, events) before or during execution.
- `vc task assign <task-id> [--agent <id>]` — assign the task to an agent (uses `--agent-id` when omitted).
- `vc task transition <task-id> --to <status> [--agent <id>]` — update task execution status (for example, moving it through the execution lifecycle).
- `vc task result <task-id> --value <text> [--agent <id>]` — publish the task result/output.
- `vc task log <task-id> --message <text> [--level <level>] [--agent <id>]` — append an operational log entry for the task.

### Examples

```sh
# Orchestrator: create a plan and define work
vc plan create --title "Release v1" --description "Ship the first release"
vc task create <plan-id> --title "Build backend" --spec "Compile and test the Go backend"
vc task create <plan-id> --title "Run smoke tests" --spec "Validate the desktop flow"
vc task dependency add <smoke-task-id> --depends-on <build-task-id>
vc plan transition <plan-id> --to <status>

# Worker: execute an assigned task
export VISUAL_COORDINATOR_AGENT_ID=worker-1
vc task show <task-id>
vc task assign <task-id>
vc task transition <task-id> --to <status>
vc task log <task-id> --message "Build started" --level info
vc task result <task-id> --value "Build completed successfully"
vc task transition <task-id> --to <status>
```

## Agent support skills

This repository includes support skills in [`skills/`](skills/) for agent workflows that use the `vc` CLI:

- [`vc-distributed-planner`](skills/vc-distributed-planner/SKILL.md): turns a goal into a distributed execution plan (task DAG/dependency matrix), defines worker ownership, and prepares an orchestrator handoff with ID capture.
- [`vc-orchestrator`](skills/vc-orchestrator/SKILL.md): materializes the plan in Visual Coordinator using `vc` (`plan`/`task`/dependency commands), confirms state after mutations, and hands real task IDs to workers.
- [`vc-worker`](skills/vc-worker/SKILL.md): executes an assigned task using task-centric commands only (`vc task show`, `assign`, `transition`, `log`, `result`) and reports progress/blockers with CLI evidence.

### Install with `npx skills`

```sh
# List skills available in this repository
npx skills add Guepardo/visual-coordinator --list

# Install all VC support skills
npx skills add Guepardo/visual-coordinator --skill vc-distributed-planner --skill vc-orchestrator --skill vc-worker

# Install only one skill
npx skills add Guepardo/visual-coordinator --skill vc-worker
```

Use `-g` for a global (user-level) install, `-a <agent>` to target a specific agent, and `-y` to skip prompts.

Recommended flow:

1. Load `vc-distributed-planner` to produce the dependency matrix and worker assignment plan.
2. Load `vc-orchestrator` to create the plan/tasks/dependencies with `vc`, capture returned IDs, and dispatch assignments.
3. Load `vc-worker` for each worker with its assigned task ID; the worker reads task context with `vc task show` and reports execution through task commands.

## API (overview)

- `GET /health` — backend status.
- `GET /api/plans` — list plans (includes a summary of running tasks).
- `GET /api/plans/:planId` — aggregated plan detail (tasks, dependencies, events).
- `GET /api/plans/:planId/tasks/:taskId` — task detail (relationships, events, logs).
- `/api/cli/...` — command endpoints used by the CLI/agents (plan/task creation, transitions, dependencies, assignment, result, logs).

## Development

Prerequisites: Bun, Go, and Tauri dependencies to run the desktop app.

```sh
# install dependencies
make setup

# run backend + web frontend (Vite)
make dev

# run desktop app (Tauri + sidecar)
make dev-tauri

# checks (lint, typecheck, tests, format)
make check
```

Useful environment variables (see `.env.example`): `PORT` (default `4317`) and `DATABASE_PATH`.

## Documentation

- [`docs/architecture/overview.md`](docs/architecture/overview.md) — architecture overview
- [`docs/architecture/frontend.md`](docs/architecture/frontend.md) — frontend architecture
- [`docs/architecture/sidecar.md`](docs/architecture/sidecar.md) — Tauri/sidecar integration
- [`docs/decisions/`](docs/decisions/) — architectural decisions (ADRs)
- [`AGENTS.md`](AGENTS.md) — guidelines for agents/developers
