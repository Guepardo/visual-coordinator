# ADR-003 — API compartilhada e cliente CLI

## Decisão

O backend expõe dois grupos organizacionais de rotas REST:

- `/api/plans`: leitura agregada para o frontend.
- `/api/cli`: comandos de agentes e automações.

Os grupos compartilham casos de uso, domínio e persistência. O CLI `vc` em `apps/cli` consome somente HTTP e não acessa SQLite nem replica as máquinas de estados.

O CLI segue Clean Architecture como cliente fino (sem domínio próprio): `src/main.go` faz composição, `internal/application/coordinator` define a porta/casos de uso do CLI, `internal/adapters/cli` faz parsing/dispatch, `internal/adapters/httpapi` implementa o gateway HTTP e `internal/adapters/output` formata saída (`human/json`).

Transições são operações explícitas. O backend gera eventos de auditoria após comandos válidos e aceita logs operacionais separados para acompanhar a execução dos agentes. O frontend atualiza a visualização por polling.
