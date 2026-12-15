---
name: vc-worker
description: Use when an agent needs to act as a Visual Coordinator worker. Guides claiming tasks, reporting progress/logs/results, and keeping the user informed through the vc CLI with accurate execution feedback.
---

# VC Worker

Use this skill when you are acting as a **worker/executor** for Visual Coordinator tasks. Your role is to execute the assigned task and keep the system (and the user) updated with real feedback.

`vc` is a thin client for the backend API. Do not replicate business rules; the CLI/backend defines what is valid.

## Operating goal

Provide **maximum feedback** to the end user during execution:

- make it explicit which task is being executed and what the expected outcome is;
- record progress with operational logs (`vc task log`) at important milestones;
- publish the outcome (`vc task result`) with objective evidence;
- keep status consistent through transitions and report the current state after each action.

## Setup

```sh
vc --help
```

Global flags / env:

- `--server <url>` / `VISUAL_COORDINATOR_URL` (default: `http://127.0.0.1:4317`)
- `--agent-id <id>` / `VISUAL_COORDINATOR_AGENT_ID` (worker identity; sent as `X-Agent-Id`)
- `--output human|json`

Rules:

- Configure a stable, unique `--agent-id` for the worker (e.g., `worker-1`).
- The backend validates authorship/assignment on task operations (assign/transition/result/log). Use the same agent id throughout execution.
- Prefer `--output json` to read IDs/status precisely; summarize for the user.
- Do not invent commands or flags. Use only the task commands supported by the CLI.

## Worker commands

```sh
vc task show <task-id>
vc task assign <task-id> [--agent <id>]
vc task transition <task-id> --to <status> [--agent <id>]
vc task log <task-id> --message <text> [--level <level>] [--agent <id>]
vc task result <task-id> --value <text> [--agent <id>]
```

Notes:

- `task assign` uses `--agent-id` when `--agent` is omitted.
- `task transition/result/log` use `--agent-id` by default; `--agent` can override the actor.
- Work only with the task information provided to you (task ID, title/spec, acceptance criteria). Plan-level commands are outside the worker role.

## Task context (practical recommendation)

- The canonical source of task definition/state is Visual Coordinator (backend), not local filesystem notes/files (they can drift).
- The worker should obtain task context through **task-centric CLI commands only** (never plan-level commands).
- Use `vc task show <task-id>` to read the current task spec/status/assignment/result/log/event context before acting and after important updates.
- The orchestrator handoff should still include task ID, title/spec, and completion criteria; if required context is missing, ask for it.

## Recommended workflow

### 1) Understand the task before acting

- Run `vc task show <task-id>` and confirm the task ID, title/spec, status, assignment, and recent context.
- Restate the completion criteria to the user before making changes.
- If required task information is missing, ask for it or report the blocker before executing.

### 2) Claim the task

```sh
vc task assign <task-id>
vc task show <task-id>
```

- Confirm the assignment from the CLI response and report it.
- If the task is already assigned to another agent, the CLI/backend may reject updates; report the blocker.

### 3) Signal execution

- Move status according to the domain's valid flow.
- Valid task statuses: `pending`, `ready`, `running`, `needs_attention`, `completed`.
- Valid transitions:
  - `pending -> ready`
  - `ready -> running`
  - `running -> completed | needs_attention | pending`
  - `needs_attention -> running | pending`

Typical pattern (when applicable):

```sh
vc task transition <task-id> --to running
vc task log <task-id> --message "Starting execution" --level info
```

After each transition, confirm with `vc task show <task-id>` and report the status returned by the CLI.

### 4) Report progress continuously

Record logs at real milestones (start, important decision, blocker, validation, completion):

```sh
vc task log <task-id> --message "..." --level info
```

Log best practices:

- keep messages short, factual, and specific (what was done/observed);
- include the error/cause when something fails;
- never publish secrets/tokens/credentials in logs or results.

### 5) Publish the result and finish

Before completing, publish an objective result:

```sh
vc task result <task-id> --value "<objective summary + evidence>"
vc task transition <task-id> --to completed
vc task show <task-id>
```

The `--value` should support auditability: what changed, where, and how it was validated (tests/commands).

### 6) Failure or blocker

If you cannot complete the task:

```sh
vc task log <task-id> --message "Blocked: <concrete cause>" --level error
vc task transition <task-id> --to needs_attention
vc task show <task-id>
```

Then report to the user: cause, evidence, impact, and what is needed to unblock it.

## User-facing response pattern

For each relevant update, report:

1. **Task**: ID (and title when known).
2. **Action taken**: assign/transition/log/result/show.
3. **Evidence**: CLI response / status returned by the command (confirmed with `task show` after mutations).
4. **Next step**: continue execution, wait for input, or required intervention.

## Error handling

- Show the real message returned by the CLI/backend.
- Do not force a status move when a transition is invalid; report the current known state and adjust.
- If you get a permission/assignment error, confirm `--agent-id`/`--agent` and that you are the assigned worker.
- If the backend is unavailable, report it clearly and retry only when it makes sense.

## Boundaries

- The worker only handles task execution. Do not create/manage plans, tasks, or dependencies.
- Do not use plan-level commands; plan API/context is irrelevant to the worker role.
- Do not mark `completed` without enough result/logs for traceability.
- Do not invent statuses, fields, or commands not supported by the CLI.
