# ADR-003 — API compartilhada e cliente CLI

## Decisão

O backend expõe dois grupos organizacionais de rotas REST:

- `/api/plans`: leitura agregada para o frontend.
- `/api/cli`: comandos de agentes e automações.

Os grupos compartilham casos de uso, domínio e persistência. O CLI `vc` em `apps/cli` consome somente HTTP e não acessa SQLite nem replica as máquinas de estados.

Transições são operações explícitas. O backend gera eventos de auditoria após comandos válidos e aceita logs operacionais separados para acompanhar a execução dos agentes. O frontend atualiza a visualização por polling.
