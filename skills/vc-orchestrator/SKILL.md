---
name: vc-orchestrator
description: Use when an agent needs to act as the Visual Coordinator orchestrator. Guides planning, task graph creation, dependency management, and status tracking through the vc CLI while giving the user clear, continuous feedback.
---

# VC Orchestrator

Use this skill when you are acting as the **orchestrator** for Visual Coordinator: defining the plan, modeling tasks/dependencies, tracking execution, and reporting state to the user.

`vc` is a thin client for the backend API. Do not replicate business rules; use the CLI as the source of truth and report what it returns.

## Operating goal

Provide **maximum feedback** to the end user through the tool itself:

- state which command/action is being run and why;
- surface IDs returned by the CLI (`plan.id`, `task.id`) for traceability;
- after every mutation, query state (`plan show` / `plan list`) and summarize the impact;
- on error, show the real CLI/backend message and a concrete next step.

## Setup

Confirm the context before operating:

```sh
vc --help
```

Global flags (also available as environment variables):

- `--server <url>` / `VISUAL_COORDINATOR_URL` (default: `http://127.0.0.1:4317`)
- `--agent-id <id>` / `VISUAL_COORDINATOR_AGENT_ID` (sent as `X-Agent-Id`)
- `--output human|json` (default: `human`)

Rules:

- Use a consistent `--agent-id` for the orchestrator (e.g., `orchestrator`).
- Prefer `--output json` when you need to extract IDs/fields for next steps; use `human` or summarize JSON when reporting to the user.
- Do not invent commands or flags. Use only commands supported by the CLI.

## Orchestrator commands

```sh
# Plans
vc plan create --title <title> [--description <text>]
vc plan list
vc plan show <plan-id>
vc plan transition <plan-id> --to <status>

# Tasks / graph
vc task create <plan-id> --title <title> [--spec <text>] [--position <n>]
vc task dependency add <task-id> --depends-on <task-id>
vc task dependency remove <task-id> --depends-on <task-id>
```

## Recommended workflow

### 1) Create or select a plan

- When creating: capture the plan `id` and confirm with `vc plan show <plan-id>`.
- When reusing: list with `vc plan list` and show options/current state before choosing.

### 2) Model the work (DAG)

- Create small tasks with an actionable `title` and a `spec` that defines completion criteria.
- Set `--position` when visual order matters.
- Declare dependencies explicitly (`task dependency add`).
- After building the graph, run `vc plan show <plan-id>` and report:
  - total number of tasks;
  - critical dependencies;
  - which tasks are ready/blocked (based on the state returned).

### 3) Drive the plan lifecycle

- Use `vc plan transition <plan-id> --to <status>` to move the plan forward when appropriate.
- Valid plan statuses (domain): `draft`, `active`, `completed`, `cancelled`.
- Valid transitions: `draft -> active|cancelled`, `active -> completed|cancelled`.
- Before transitioning, check `plan show`; after transitioning, check again and confirm the new status.

### 4) Track execution and give feedback

At checkpoints (or when the user asks for status):

```sh
vc plan list
vc plan show <plan-id>
```

Report to the user:

- plan status;
- tasks grouped by status (especially `running`, `needs_attention`, `completed`, `pending/ready`);
- running tasks (`plan list` already includes a running-task summary);
- blockers/dependencies preventing progress;
- the latest relevant event visible in the `plan show` output.

## User-facing response pattern

Whenever you take actions through the CLI, respond with:

1. **Action**: what was done.
2. **Evidence**: IDs/state returned by the CLI (plan/task/dependency/status).
3. **Current state**: summary of `plan show` / `plan list` after the mutation.
4. **Next step**: what is needed to complete the plan or unblock execution.

Example summary (after creating tasks):

- Plan `plan_...` "Release v1" (`draft`), 2 tasks created.
- `task_a` "Build backend" (`pending`); `task_b` "Run smoke tests" (`pending`, depends on `task_a`).
- Next step: activate the plan (`plan transition --to active`) and delegate `task_a` to a worker.

## Error handling

- If the CLI returns a backend error (status/error JSON), do not hide it: show the message.
- Do not work around it with local state; adjust the command/order based on the error.
- Common errors: invalid status/transition, missing IDs, invalid dependency, invalid JSON.
- After a failure, run `plan show` to confirm the real state before retrying.

## Boundaries

- The orchestrator does not perform the technical work of a task; it coordinates.
- Do not assume task-detail read commands exist (`task show` is not available in the current CLI); use `plan show` for context.
- Do not mark a task as executed by the worker; execution/result/logging belongs to the worker role.
