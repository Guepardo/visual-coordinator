SHELL := /bin/bash

.PHONY: setup dev dev-tauri lint format typecheck test coverage build check

setup:
	bun install

dev:
	@set -euo pipefail; \
	backend_pid=; \
	cleanup() { status=$$?; trap - EXIT INT TERM; if [[ -n "$$backend_pid" ]]; then kill "$$backend_pid" 2>/dev/null || true; wait "$$backend_pid" 2>/dev/null || true; fi; exit "$$status"; }; \
	trap cleanup EXIT INT TERM; \
	bun run --cwd apps/backend dev & backend_pid=$$!; \
	echo "Backend iniciado (PID $$backend_pid). Frontend disponível em http://localhost:1420"; \
	bun run --cwd apps/desktop dev

dev-tauri:
	bun run --cwd apps/desktop tauri:dev

lint:
	bun run lint

format:
	bun run format

typecheck:
	bun run typecheck

test:
	bun run test

coverage:
	bash scripts/go-coverage.sh

build:
	bun run build

# check: validates the monorepo by module and prints which module is being checked.
check:
	@echo "==> [backend] checking module apps/backend (Go): lint, typecheck, test"
	bun run --cwd apps/backend lint
	bun run --cwd apps/backend typecheck
	bun run --cwd apps/backend test
	@echo "==> [cli] checking module apps/cli (Go): lint, typecheck, test"
	bun run --cwd apps/cli lint
	bun run --cwd apps/cli typecheck
	bun run --cwd apps/cli test
	@echo "==> [go] checking deterministic coverage thresholds"
	bash scripts/go-coverage.sh
	@echo "==> [desktop] checking module apps/desktop (React/TS): lint, typecheck"
	bun run --cwd apps/desktop lint
	bun run --cwd apps/desktop typecheck
	@echo "==> [contracts] checking module packages/contracts (Zod/TS): test"
	bun run --cwd packages/contracts test
	@echo "==> [repo] checking formatting (Prettier)"
	bun run format:check
