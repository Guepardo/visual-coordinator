#!/usr/bin/env bash
#
# Simula um agente planejador criando e mantendo o documento markdown de um
# plano: primeira escrita, edições cirúrgicas por seção, submissão para revisão,
# feedback humano em lote, resolução e nova submissão.
#
# A aprovação é ação exclusiva do frontend (não existe comando no CLI); o script
# termina com o plano em revisão e indica a URL para aprovação humana.
#
# Uso:
#   ./scripts/demo-planning-agent.sh
#   DELAY_SECONDS=0 ./scripts/demo-planning-agent.sh
#
# Variáveis:
#   VISUAL_COORDINATOR_URL  URL do backend (padrão http://127.0.0.1:4317)
#   FRONTEND_URL            URL do desktop para o link final (padrão http://localhost:1420)
#   VC_BIN                  caminho da CLI (padrão apps/cli/vc)
#   SKIP_CLI_BUILD=1        não recompila a CLI se o binário existir
#   PLANNER_AGENT           agent-id do agente planejador (padrão agent-planner)

set -euo pipefail

BASE_URL="${VISUAL_COORDINATOR_URL:-http://127.0.0.1:4317}"
FRONTEND_URL="${FRONTEND_URL:-http://localhost:1420}"
DELAY_SECONDS="${DELAY_SECONDS:-1}"
VC_BIN="${VC_BIN:-apps/cli/vc}"
SKIP_CLI_BUILD="${SKIP_CLI_BUILD:-0}"
PLANNER_AGENT="${PLANNER_AGENT:-agent-planner}"
HUMAN_AGENT="${HUMAN_AGENT:-human-reviewer}"

if ! curl --silent --fail "${BASE_URL}/health" >/dev/null; then
  echo "Backend indisponível em ${BASE_URL}. Inicie-o antes de executar este script." >&2
  exit 1
fi

if [[ "${SKIP_CLI_BUILD}" != "1" || ! -x "${VC_BIN}" ]]; then
  echo "Compilando CLI em ${VC_BIN}..."
  bun run --cwd apps/cli build
fi

pause() {
  sleep "${DELAY_SECONDS}"
}

extract_id() {
  sed -n 's/.*"id"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1
}

extract_section_id() {
  sed -n 's/.*"section_id"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1
}

extract_first_section_id() {
  sed -n 's/.*"sections":\[{"id":"\([^"]*\)".*/\1/p' | head -n 1
}

extract_first_feedback_id() {
  sed -n 's/.*"items":\[{"id":"\([^"]*\)".*/\1/p' | head -n 1
}

extract_revision() {
  sed -n 's/.*"revision"[[:space:]]*:[[:space:]]*\([0-9][0-9]*\).*/\1/p' | head -n 1
}

vc() {
  "${VC_BIN}" --server "${BASE_URL}" --agent-id "${PLANNER_AGENT}" "$@"
}

vc_json() {
  vc --output json "$@"
}

echo "=== Criando plano vazio ==="
PLAN_OUTPUT=$(vc_json plan create \
  --title "Migração do serviço de relatórios" \
  --description "Plano mantido por um agente planejador com documento markdown versionado")
printf '%s\n' "${PLAN_OUTPUT}"
PLAN_ID=$(printf '%s' "${PLAN_OUTPUT}" | extract_id)
pause

echo
echo "=== 1. Agente consulta o documento vazio ==="
vc plan doc outline "${PLAN_ID}"
pause

echo
echo "=== 2. Primeira escrita: replace completo (if-revision 0) ==="
PLAN_MARKDOWN=$(cat <<'MARKDOWN'
# Contexto

O serviço de relatórios concentra a geração, o agendamento e a entrega dos
relatórios operacionais usados pelos times de produto e suporte. Hoje ele roda
em Node.js, compartilha o mesmo processo HTTP da aplicação principal e depende
de jobs em memória para gerar os arquivos sob demanda.

A migração para Go tem como objetivo reduzir o custo de operação, isolar o
domínio de relatórios do restante da aplicação e permitir que os agentes de
execução trabalhem em partes pequenas e verificáveis. Este documento é mantido
pelo agente planejador e revisado por uma pessoa antes da criação das tarefas.

## Objetivos

- Separar o domínio de relatórios em um serviço com limites explícitos.
- Manter os contratos HTTP atuais durante a transição.
- Tornar o processamento de relatórios observável e reiniciável.
- Permitir entrega incremental com feature flags por cliente.

## Escopo

### Incluído

- [x] Catálogo de modelos de relatório e validação de parâmetros.
- [ ] Geração assíncrona com acompanhamento de status.
- [ ] Persistência de metadados e histórico de execuções.
- [ ] Endpoints de consulta e download de arquivos.
- [ ] Testes de integração com banco real e fila simulada.

### Fora do escopo

- Redesenho visual da tela de relatórios.
- Migração do mecanismo de autenticação.
- Exportação para formatos diferentes de CSV e PDF.

## Arquitetura

A aplicação será organizada em camadas com dependências apontando para o
domínio. Os adapters de entrada e saída traduzem contratos externos, enquanto
os casos de uso coordenam o fluxo sem conhecer HTTP, banco ou sistema de
arquivos diretamente.

| Camada | Responsabilidade | Artefatos principais |
| --- | --- | --- |
| Domínio | Regras de geração e estados do relatório | Entidades, invariantes e erros |
| Aplicação | Orquestração dos casos de uso | Serviços e portas de persistência |
| Adaptadores | HTTP, SQLite, arquivos e fila | Handlers, repositórios e DTOs |
| Infraestrutura | Configuração, logging e wiring | `main`, migrações e ambientes |

### Componentes

```text
CLI -> API HTTP -> Casos de uso -> Repositório SQLite
                         |
                         +-> Armazenamento de arquivos
                         +-> Publicador de eventos
```

## Fluxo de dados

O cliente cria uma solicitação de relatório, o backend valida os parâmetros,
persiste a execução como pendente e publica um evento de atualização. Um worker
consome a execução, gera o arquivo e registra o resultado final.

```mermaid
flowchart LR
  CLI[vc / cliente] --> API[API HTTP]
  API --> APP[Casos de uso]
  APP --> DB[(SQLite)]
  APP --> FILES[Arquivos]
  APP --> HUB[Hub SSE]
  HUB --> UI[Desktop]
  WORKER[Worker] --> APP
```

> O documento é somente leitura no desktop. A edição cirúrgica é feita pelo
> agente planejador via CLI e cada alteração incrementa a revisão.

## Plano de execução

- [ ] Definir contratos HTTP e DTOs de entrada e saída.
- [ ] Modelar o domínio de solicitação e execução de relatório.
- [ ] Implementar persistência SQLite com migração versionada.
- [ ] Expor endpoints de criação, consulta e download.
- [ ] Implementar worker assíncrono com retry e idempotência.
- [ ] Adicionar logs estruturados com `request_id` e `report_id`.
- [ ] Cobrir caminho feliz, falhas de validação e timeout em testes.
- [ ] Validar migração com tráfego simulado e feature flag.

## Critérios de aceite

| Critério | Evidência esperada |
| --- | --- |
| Contrato estável | Testes HTTP cobrindo sucesso, 400, 404 e 409 |
| Persistência atômica | Teste de migração e rollback em transação |
| Geração assíncrona | Teste de integração com worker simulado |
| Observabilidade | Logs com IDs correlacionados e evento de auditoria |

## Decisões em aberto

- Definir se o arquivo final será armazenado em volume local ou object storage.
- Confirmar o tempo máximo de retenção do histórico de execuções.
- Alinhar com suporte o formato de mensagem de erro para o cliente final.
MARKDOWN
)
REPLACE_OUTPUT=$(printf '%s\n' "${PLAN_MARKDOWN}" |
  vc_json plan doc replace "${PLAN_ID}" --if-revision 0 --file -)
printf '%s\n' "${REPLACE_OUTPUT}"
REVISION=$(printf '%s' "${REPLACE_OUTPUT}" | extract_revision)
pause

echo
echo "=== 3. Agente lê o índice e identifica a primeira seção ==="
vc plan doc outline "${PLAN_ID}"
OUTLINE_OUTPUT=$(vc_json plan doc outline "${PLAN_ID}")
FIRST_SECTION_ID=$(printf '%s' "${OUTLINE_OUTPUT}" | extract_first_section_id)
if [[ -z "${FIRST_SECTION_ID}" ]]; then
  echo "Não foi possível obter o ID da primeira seção do documento." >&2
  exit 1
fi
pause

echo
echo "=== 4. Adiciona seção após a primeira (add + --after) ==="
ADD_OUTPUT=$(printf '%s\n' 'Migração gradual com feature flag e rollback por revisão.' |
  vc_json plan doc add "${PLAN_ID}" --if-revision "${REVISION}" \
    --heading "Riscos" --level 2 --after "${FIRST_SECTION_ID}" --file -)
printf '%s\n' "${ADD_OUTPUT}"
REVISION=$(printf '%s' "${ADD_OUTPUT}" | extract_revision)
RISK_SECTION_ID=$(printf '%s' "${ADD_OUTPUT}" | extract_section_id)
pause

echo
echo "=== 5. Refina a seção criada (set) ==="
SET_OUTPUT=$(printf '%s\n' \
  '- Rollback por revisão do documento.' \
  '- Migração gradual com feature flag.' |
  vc_json plan doc set "${PLAN_ID}" "${RISK_SECTION_ID}" \
    --if-revision "${REVISION}" --heading "Riscos e mitigação" --level 2 --file -)
printf '%s\n' "${SET_OUTPUT}"
REVISION=$(printf '%s' "${SET_OUTPUT}" | extract_revision)
pause

echo
echo "=== 6. Acrescenta detalhe à primeira seção (append) ==="
APPEND_OUTPUT=$(printf '%s\n' 'Contrato de erro validado com HTTP 409 em conflitos de revisão.' |
  vc_json plan doc append "${PLAN_ID}" "${FIRST_SECTION_ID}" \
    --if-revision "${REVISION}" --file -)
printf '%s\n' "${APPEND_OUTPUT}"
REVISION=$(printf '%s' "${APPEND_OUTPUT}" | extract_revision)
pause

echo
echo "=== 7. Cria e remove uma seção temporária (add + remove) ==="
TEMP_OUTPUT=$(printf '%s\n' 'Seção temporária criada durante a iteração do agente.' |
  vc_json plan doc add "${PLAN_ID}" --if-revision "${REVISION}" \
    --heading "Rascunho" --level 2 --file -)
printf '%s\n' "${TEMP_OUTPUT}"
REVISION=$(printf '%s' "${TEMP_OUTPUT}" | extract_revision)
TEMP_SECTION_ID=$(printf '%s' "${TEMP_OUTPUT}" | extract_section_id)
REMOVE_OUTPUT=$(vc_json plan doc remove "${PLAN_ID}" "${TEMP_SECTION_ID}" --if-revision "${REVISION}")
printf '%s\n' "${REMOVE_OUTPUT}"
REVISION=$(printf '%s' "${REMOVE_OUTPUT}" | extract_revision)
pause

echo
echo "=== 8. Agente revisa uma seção específica (show --section) ==="
vc plan doc show "${PLAN_ID}" --section "${RISK_SECTION_ID}"
pause

echo
echo "=== 9. Agente submete a revisão ${REVISION} para revisão humana ==="
SUBMIT_OUTPUT=$(vc_json plan submit "${PLAN_ID}" --if-revision "${REVISION}")
printf '%s\n' "${SUBMIT_OUTPUT}"
REVISION=$(printf '%s' "${SUBMIT_OUTPUT}" | extract_revision)
vc plan doc outline "${PLAN_ID}"
pause

echo
echo "=== 10. Humano envia feedback em lote pelo endpoint do desktop ==="
FEEDBACK_PAYLOAD=$(
  printf '{"items":[{"section_id":"%s","excerpt":"Rollback por revisão do documento.","comment":"Detalhar o gatilho objetivo de rollback."}]}' \
    "${RISK_SECTION_ID}"
)
FEEDBACK_OUTPUT=$(curl --silent --show-error --fail \
  -X POST "${BASE_URL}/api/plans/${PLAN_ID}/feedback" \
  -H "Content-Type: application/json" \
  -H "X-Agent-Id: ${HUMAN_AGENT}" \
  -d "${FEEDBACK_PAYLOAD}")
printf '%s\n' "${FEEDBACK_OUTPUT}"
FEEDBACK_ID=$(printf '%s' "${FEEDBACK_OUTPUT}" | extract_first_feedback_id)
if [[ -z "${FEEDBACK_ID}" ]]; then
  echo "Não foi possível obter o ID do feedback criado." >&2
  exit 1
fi
pause

echo
echo "=== 11. Agente consulta feedback aberto e retoma o planejamento ==="
vc plan feedback list "${PLAN_ID}" --open
pause

echo
echo "=== 12. Agente ajusta a seção para atender ao feedback (set) ==="
ADDRESS_OUTPUT=$(printf '%s\n' \
  '- Rollback por revisão do documento.' \
  '- Migração gradual com feature flag.' \
  '- Gatilho de rollback: erro de contrato ou latência acima de 2s por 5 minutos.' |
  vc_json plan doc set "${PLAN_ID}" "${RISK_SECTION_ID}" \
    --if-revision "${REVISION}" --heading "Riscos e mitigação" --level 2 --file -)
printf '%s\n' "${ADDRESS_OUTPUT}"
REVISION=$(printf '%s' "${ADDRESS_OUTPUT}" | extract_revision)
pause

echo
echo "=== 13. Agente marca o feedback como atendido ==="
RESOLVE_OUTPUT=$(vc_json plan feedback resolve "${FEEDBACK_ID}" \
  --note "Gatilho objetivo de rollback descrito na seção de riscos.")
printf '%s\n' "${RESOLVE_OUTPUT}"
vc plan feedback list "${PLAN_ID}" --open
pause

echo
echo "=== 14. Segunda submissão para revisão humana ==="
FINAL_SUBMIT_OUTPUT=$(vc_json plan submit "${PLAN_ID}" --if-revision "${REVISION}")
printf '%s\n' "${FINAL_SUBMIT_OUTPUT}"
REVISION=$(printf '%s' "${FINAL_SUBMIT_OUTPUT}" | extract_revision)
pause

echo
echo "=== Documento final (outline) ==="
vc plan doc outline "${PLAN_ID}"

echo
echo "=== Markdown final (show) ==="
vc plan doc show "${PLAN_ID}"

echo
echo "Iteração do agente planejador concluída."
echo "Plano: ${PLAN_ID} (revisão ${REVISION}, em revisão)"
echo "A aprovação é exclusiva do desktop: ${FRONTEND_URL}/plans/${PLAN_ID}"
