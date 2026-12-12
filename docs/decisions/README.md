# Decisões arquiteturais

## ADR-001 — Sidecar compilado pelo Go

O backend é compilado com `go build` e declarado como `externalBin` do Tauri. Assim, o aplicativo distribuído não depende de Go instalado na máquina do usuário, enquanto o backend continua executável de forma independente durante o desenvolvimento. Bun permanece como gerenciador do monorepo e executor dos comandos.

## ADR-002 — HTTP local

O frontend usa HTTP REST local para falar com o backend. Essa separação mantém o backend independente do Tauri e deixa o contrato explícito e testável.
