# Sidecar

Durante o desenvolvimento, o backend pode ser executado diretamente com `bun run --cwd apps/backend dev` (que delega para `go run`). No aplicativo Tauri, `go build` gera o executável `apps/desktop/src-tauri/binaries/backend-x86_64-unknown-linux-gnu`.

O nome sem o triple (`binaries/backend`) é declarado em `tauri.conf.json`; o Tauri resolve o arquivo conforme o target da plataforma. O build atual é direcionado ao Linux x86_64, a plataforma de desenvolvimento desta etapa.

No `setup` do Tauri, `tauri-plugin-shell` inicia o sidecar com `--port 4317`. O identificador do processo fica em estado gerenciado. No evento `ExitRequested`, o processo é terminado antes do aplicativo sair. O backend não conhece nem importa Tauri.

O endpoint `GET /health` responde `{ "status": "ok" }`. O frontend consulta esse endpoint ao abrir e a cada três segundos, mostrando conectado, verificando ou desconectado.

O CLI (`apps/cli`) é um processo separado (não sidecar do Tauri). Ele apenas consome a API HTTP local do backend e pode ser usado durante o desenvolvimento com `bun run --cwd apps/cli build` / execução do binário `vc`.
