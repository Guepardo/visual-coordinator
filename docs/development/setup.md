# Desenvolvimento

Requisitos: Bun 1.3+, Go 1.25+, Rust/Cargo e dependências de desenvolvimento do Tauri v2 para Linux.

```sh
make setup
make dev
```

`make dev` inicia o backend e o frontend Vite no mesmo processo de desenvolvimento e encerra ambos ao usar Ctrl+C. Para executar o aplicativo desktop Tauri completo, incluindo o sidecar real:

```sh
make dev-tauri
```

Para validar o backend isoladamente:

```sh
bun run --cwd apps/backend dev
curl http://127.0.0.1:4317/health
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

Para simular o ciclo completo de uma única tarefa, com várias etapas, logs, resultado e conclusão:

```sh
DELAY_SECONDS=0.5 ./scripts/demo-task-lifecycle.sh
```

Para simular um agente planejador criando e mantendo o documento markdown do plano (edições por seção, submissão, feedback em lote e nova submissão):

```sh
DELAY_SECONDS=0.5 ./scripts/demo-planning-agent.sh
```

O script deixa o plano em revisão; a aprovação continua sendo exclusiva do desktop.

Para simular o ciclo completo com aprovação humana, criação de tarefas, execução em ondas, recuperação de bloqueio e trilha de eventos/acompanhamento:

```sh
DELAY_SECONDS=0.5 WORK_DELAY_SECONDS=1 ./scripts/demo-planning-workflow.sh
```

O build de produção da plataforma atual é feito com:

```sh
make build
```

O comando compila o backend como executável Go, compila o frontend e empacota ambos no aplicativo Tauri. O artefato intermediário do sidecar fica em `apps/desktop/src-tauri/binaries/` e é ignorado pelo Git. Para outra plataforma, gere o sidecar com o triple correspondente e ajuste o target de build do Tauri.
