---
name: vc-distributed-planner
description: Use when an agent needs to design a distributed Visual Coordinator execution plan. Produces a task dependency matrix, task specs, and worker assignment plan, then instructs the vc-orchestrator to create tasks in VC and hand task IDs to workers.
---

# VC Distributed Planner

Use this skill when you need to turn a goal into a **distributed execution plan** for Visual Coordinator: decompose work, define dependencies, and prepare a handoff that the orchestrator can materialize with the `vc` CLI.

`vc` is the source of truth for created plans/tasks. This role designs the plan; the **orchestrator** creates it in VC and reports real IDs.

## Operating goal

Produce a plan that can be executed in parallel safely, with clear ownership and traceable handoff:

- decompose the goal into small, independent tasks where possible;
- make dependencies explicit with a dependency matrix (a DAG);
- define actionable specs and completion criteria for each task;
- assign each task to a worker role/agent;
- instruct the orchestrator which `vc` commands to run and what IDs to capture;
- ensure every worker receives the real task ID, title/spec, and completion criteria after creation.

## Inputs

Collect before planning:

- goal and expected outcome;
- constraints (deadline, stack, environment, forbidden actions);
- available workers/agents (`--agent-id` values) and their capabilities;
- what can run in parallel vs. what must be serialized.

If critical information is missing, state assumptions explicitly or ask for clarification.

## Planning workflow

### 1) Decompose the work

Create tasks that are:

- **small and verifiable**: one clear outcome per task;
- **actionable**: title starts with a verb;
- **auditable**: spec includes context, expected deliverable, and completion criteria;
- **parallel-friendly**: minimize unnecessary dependencies.

For each task, define:

- `slot`: stable local key (`T1`, `T2`, ...) used before real VC IDs exist;
- `title`;
- `spec` (what to do, inputs, expected output, validation);
- `owner` (worker agent id/role);
- `depends_on` (slot list).

### 2) Build the dependency matrix

Represent dependencies as a DAG. Use a table:

| Slot | Title           | Owner           | Depends on | Deliverable / completion criteria |
| ---- | --------------- | --------------- | ---------- | --------------------------------- |
| T1   | Build backend   | worker-backend  | -          | Backend compiles; tests pass      |
| T2   | Build frontend  | worker-frontend | -          | UI builds; typecheck passes       |
| T3   | Run smoke tests | worker-qa       | T1, T2     | Smoke flow passes end-to-end      |

Rules:

- No cycles.
- Depend only on real prerequisites (data, artifact, contract, environment).
- Prefer wide graphs (parallel) over long chains when safe.
- Keep a critical path visible.

### 3) Prepare the orchestrator handoff

Give the orchestrator an execution-ready package. Include:

- suggested plan title/description;
- ordered task creation list (dependencies should be creatable before edges are added);
- dependency edges (`task` depends on `depends_on`);
- worker assignment for each slot.

Map the matrix to `vc` commands the orchestrator should run:

```sh
# Plan
vc --agent-id orchestrator plan create --title "<title>" --description "<description>"

# Tasks (capture each returned task id)
vc --agent-id orchestrator task create <plan-id> --title "<title>" --spec "<spec>" [--position <n>]

# Dependencies (after both task IDs are known)
vc --agent-id orchestrator task dependency add <task-id> --depends-on <dependency-task-id>

# Confirm
vc --agent-id orchestrator plan show <plan-id>
```

Do not invent IDs. Real task IDs are returned by `vc task create` and must be captured by the orchestrator.

### 4) ID and assignment handoff to workers

After the orchestrator creates tasks, require an ID mapping table:

| Slot | VC task ID | Title           | Owner          | Depends on (IDs)   |
| ---- | ---------- | --------------- | -------------- | ------------------ |
| T1   | task_...   | Build backend   | worker-backend | -                  |
| T3   | task_...   | Run smoke tests | worker-qa      | task_..., task_... |

Then instruct the orchestrator to communicate each worker assignment with:

- worker agent id;
- plan ID and task ID;
- task title/spec and completion criteria;
- dependency status/blockers (if any);
- the instruction to execute using the `vc-worker` skill (task commands only).

Example worker handoff message:

```text
Worker: worker-backend
Task: task_... (T1) "Build backend"
Plan: plan_...
Spec: <spec>
Done when: <completion criteria>
Report progress via vc task assign/transition/log/result.
```

## User-facing response pattern

When producing a distributed plan, report:

1. **Goal**: what is being planned.
2. **Dependency matrix**: slots, owners, dependencies, completion criteria.
3. **Orchestrator instructions**: exact `vc` command sequence and which IDs to capture.
4. **Worker handoff**: assignment template / filled ID mapping to send to workers.
5. **Risks/assumptions**: critical path, missing info, or blockers.

## Validation checklist

Before handing off, verify:

- every task has an owner, spec, and completion criteria;
- dependency matrix has no cycles and no missing references;
- tasks are small enough to give frequent feedback;
- parallel tasks do not share hidden dependencies;
- the orchestrator has enough information to run `vc` commands without guessing.

## Boundaries

- The planner designs the distributed plan and dependency matrix; it does not execute worker tasks.
- The planner does not invent VC IDs; real IDs come from orchestrator-created CLI responses.
- The planner instructs the orchestrator to create tasks/dependencies in VC; it does not bypass the orchestrator/worker role split.
- Do not instruct workers to use plan-level commands; workers use only task commands (`vc-worker`).
