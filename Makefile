.PHONY: setup dev lint format typecheck test build check

setup:
	bun install

dev:
	bun run dev

lint:
	bun run lint

format:
	bun run format

typecheck:
	bun run typecheck

test:
	bun run test

build:
	bun run build

check:
	bun run check
