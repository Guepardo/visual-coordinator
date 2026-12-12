# Desenvolvimento

Requisitos: Bun 1.3+, Go 1.25+, Rust/Cargo e dependências de desenvolvimento do Tauri v2 para Linux.

```sh
make setup
make dev
```

`make dev` inicia o backend e o frontend Vite. Para validar o backend isoladamente:

```sh
bun run --cwd apps/backend dev
curl http://127.0.0.1:4317/health
```

Para executar o desktop com o sidecar real:

```sh
bun run --cwd apps/desktop tauri:dev
```

O cliente CLI pode ser compilado e usado contra o backend local:

```sh
bun run --cwd apps/cli build
apps/cli/vc plan create --title "Meu plano" --output json
apps/cli/vc plan list
```

Use `--server`, `--agent-id` e `--output json` para automações. Operações de tarefas usam `X-Agent-Id` para identificar o agente responsável.

Para criar um cenário visual complexo com tarefas, dependências, eventos e uma tarefa em execução:

```sh
DELAY_SECONDS=0.5 ./scripts/demo-complex-plan.sh
```

O build de produção da plataforma atual é feito com:

```sh
make build
```

O comando compila o backend como executável Go, compila o frontend e empacota ambos no aplicativo Tauri. O artefato intermediário do sidecar fica em `apps/desktop/src-tauri/binaries/` e é ignorado pelo Git. Para outra plataforma, gere o sidecar com o triple correspondente e ajuste o target de build do Tauri.
