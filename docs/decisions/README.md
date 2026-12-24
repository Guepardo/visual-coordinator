# Decisões arquiteturais

Índice das ADRs:

- [ADR-001 — Sidecar compilado pelo Go](#adr-001--sidecar-compilado-pelo-go)
- [ADR-002 — HTTP local](#adr-002--http-local)
- [ADR-003 — API compartilhada e cliente CLI](#adr-003--api-compartilhada-e-cliente-cli)
- [ADR-004 — Fluxo de planejamento com documento markdown versionado](ADR-004-planning-workflow.md)

## ADR-001 — Sidecar compilado pelo Go

O backend é compilado com `go build` e declarado como `externalBin` do Tauri. Assim, o aplicativo distribuído não depende de Go instalado na máquina do usuário, enquanto o backend continua executável de forma independente durante o desenvolvimento. Bun permanece como gerenciador do monorepo e executor dos comandos.

## ADR-002 — HTTP local

O frontend usa HTTP REST local para falar com o backend. Essa separação mantém o backend independente do Tauri e deixa o contrato explícito e testável.

## ADR-003 — API compartilhada e cliente CLI

O backend expõe dois grupos organizacionais de rotas REST (`/api/plans` para leitura agregada do frontend e `/api/cli` para comandos de agentes), compartilhando casos de uso, domínio e persistência. O CLI `vc` é um cliente HTTP fino. Detalhes em [ADR-003-api-and-cli.md](ADR-003-api-and-cli.md).

## ADR-004 — Fluxo de planejamento com documento markdown versionado

Um documento markdown por plano, normalizado em seções com IDs estáveis (`sec_...`), editado cirurgicamente pelo agente via CLI com concorrência otimista (`if_revision`), revisado por feedback humano em lote e aprovado exclusivamente pelo frontend. O ciclo de revisão (`planning`/`in_review`/`approved`) é derivado das revisões persistidas, o documento é congelado após aprovação e a criação de tarefas exige plano ativo com documento aprovado na revisão atual. Tempo real por SSE (`{revision}`) com fallback de polling de 5 s. Detalhes em [ADR-004-planning-workflow.md](ADR-004-planning-workflow.md).
