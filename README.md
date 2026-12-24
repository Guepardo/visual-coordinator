# Visual Coordinator

Visual Coordinator is a desktop application for coordinating and tracking **execution plans** made of tasks with dependencies (a DAG). Its goal is to provide visual visibility into work executed by people, agents, or automations, while keeping a single model for plans, tasks, dependencies, events, and logs.

## Goal

- Represent plans as task graphs with dependencies.
- Let agents/automations create and update plans, tasks, and a versioned plan markdown document through a stable API/CLI.
- Let humans review the planning document, send batch feedback, and approve the plan before tasks can be created.
- Show current state, document changes in real time, event history, and operational logs for each task in the desktop app.
- Keep business rules (state transitions, dependencies, approval gates, and consistency) in the backend, outside the UI.

## Architecture (high level)

This project is a monorepo with three main parts:

- **`apps/desktop`**: a **Tauri v2** desktop application with a **React + TypeScript** frontend (Vite, Tailwind CSS v4, shadcn/ui, TanStack Query, React Flow, `react-markdown`/`remark-gfm`, lazy Mermaid). It renders the UI and consumes the backend over HTTP/SSE.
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
    DOM[Domain\nplans, tasks, documents, rules]
    REPO[SQLite Adapters\nrepositories]
    DB[(SQLite)]
    HUB[Document Revision Hub\nin-memory SSE]
    API --> APP
    APP --> DOM
    APP --> REPO
    APP --> HUB
    REPO --> DB
  end

  FE -->|GET/POST /api/plans/*\nGET /health| API
  FE -->|SSE /api/plans/:id/document/events| API
  CLI -->|/api/cli/*| API
  TAURI -.->|starts / monitors / stops sidecar| API
  CONTRACTS[packages/contracts\nZod schemas] -.->|contract validation| FE
```

## Components

### Frontend (Tauri + React)

- **Tauri shell (`apps/desktop/src-tauri`)**: packages the desktop app. In desktop mode, it builds and starts the backend as a sidecar (`backend-*`) and stops it on exit.
- **Frontend (`apps/desktop/src`)**: feature-based UI.
  - `app/`: providers, layout (`shadcn/ui` `sidebar-01`), sidebar, and routes (`react-router-dom`).
  - `features/plans/`: pages, components (plan document workspace with TOC/Markdown/Mermaid/feedback, React Flow graph, events), TanStack Query hooks, and HTTP services for the plans domain.
  - `components/ui` and `components/shared`: shadcn/ui primitives and shared components (loading/error/empty states).
  - Planning UI reads the versioned markdown document, derives the review state (`planning`/`in_review`/`approved`), listens to document revision updates via SSE with a 5s polling fallback, and allows human approval only when the plan is in review.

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
  SVC -->|fetch| API[(Backend\n/api + SSE)]
```

### HTTP Backend (Go)

- **`src/main.go`**: application composition, port/database configuration, and HTTP server lifecycle.
- **`internal/domain`**: core entities and rules (plan/task/document/feedback, transitions, invariants, canonical markdown, review-state derivation).
- **`internal/application`**: use cases that orchestrate the domain and depend on interfaces (repository and document broadcaster).
- **`internal/adapters/http`**: HTTP handlers/DTOs (including SSE document events and approval); translates requests/responses without business rules.
- **`internal/adapters/persistence/sqlite`**: repository implementations, transactions, migrations, and SQLite access.
- **`internal/infrastructure/events`**: in-memory per-plan hub that publishes `{revision}` after committed document mutations.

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

### Planning document commands

Used by a planning agent to build and revise the versioned plan markdown document and to
resolve human feedback. The human approval has no CLI command: it is exclusive to the
desktop UI (`POST /api/plans/:planId/document/approve`). Every mutation requires
`--if-revision` and prints a minimal receipt (`revision`, optional `section_id`).

- `vc plan doc outline <plan-id>` — show document revision, review state, and section metadata.
- `vc plan doc show <plan-id> [--section <section-id>]` — print the canonical markdown (or one section).
- `vc plan doc replace <plan-id> --if-revision N --file -|path` — replace the whole document (parses headings into sections).
- `vc plan doc add <plan-id> --if-revision N --heading <text> [--level N] [--after <section-id>] --file -|path` — add a section.
- `vc plan doc set <plan-id> <section-id> --if-revision N [--heading <text>] [--level N] --file -|path` — replace a section body and optionally heading/level.
- `vc plan doc append <plan-id> <section-id> --if-revision N --file -|path` — append markdown to a section body.
- `vc plan doc remove <plan-id> <section-id> --if-revision N` — remove a section.
- `vc plan submit <plan-id> --if-revision N` — submit the current revision for human review.
- `vc plan feedback list <plan-id> [--open]` — list human feedback for the plan.
- `vc plan feedback resolve <feedback-id> [--note "..."]` — mark an open feedback item as addressed.

`--file -` reads raw markdown from stdin; a file path reads it from disk. Document limits
(128 KiB total, 32 KiB per section, 100 sections, UTF-8 without NUL), revision checks,
review-state gates, and permissions are enforced by the backend.

Task creation (`vc task create`) is gated: it only succeeds for an `active` plan whose
document revision is approved.

### Examples

```sh
# Orchestrator: create a plan and define work
vc plan create --title "Release v1" --description "Ship the first release"
vc task create <plan-id> --title "Build backend" --spec "Compile and test the Go backend"
vc task create <plan-id> --title "Run smoke tests" --spec "Validate the desktop flow"
vc task dependency add <smoke-task-id> --depends-on <build-task-id>
vc plan transition <plan-id> --to <status>

# Planning agent: write, submit, and address feedback
vc plan doc replace <plan-id> --if-revision 0 --file plan.md
vc plan doc outline <plan-id>
vc plan submit <plan-id> --if-revision 1
vc plan feedback list <plan-id> --open
vc plan feedback resolve <feedback-id> --note "Adjusted section wording"
vc plan doc set <plan-id> <section-id> --if-revision 2 --file section.md
vc plan submit <plan-id> --if-revision 3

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
- `GET /api/plans/:planId/document` — current plan document snapshot (`revision`, derived `review_state`, canonical `markdown`, `sections`).
- `GET /api/plans/:planId/document/events` — SSE stream publishing `{revision}` after committed document mutations/approval.
- `POST /api/plans/:planId/document/approve` with `{revision}` — human approval bound to the submitted revision; activates the plan atomically.
- `GET /api/plans/:planId/feedback` — list human feedback (`?open=true` filters open items).
- `POST /api/plans/:planId/feedback` — submit an atomic feedback batch `{items:[{section_id, excerpt, comment}]}` (1–50 items).
- `/api/cli/...` — command endpoints used by the CLI/agents (plan/task creation, transitions, dependencies, assignment, result, logs, document replace/sections/submit, feedback resolve).

Errors use the standard envelope `{error:{code,message}}` with codes `not_found`, `invalid_request`, `conflict`, `forbidden`, and `internal_error`; revision conflicts also include `current_revision`.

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
- [`docs/architecture/backend-class-diagrams.md`](docs/architecture/backend-class-diagrams.md) — backend class diagrams (before/after and planning workflow)
- [`docs/architecture/sidecar.md`](docs/architecture/sidecar.md) — Tauri/sidecar integration
- [`docs/decisions/README.md`](docs/decisions/README.md) — architectural decisions (ADRs, including ADR-004 planning workflow)
- [`AGENTS.md`](AGENTS.md) — guidelines for agents/developers
