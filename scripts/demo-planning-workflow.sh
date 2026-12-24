#!/usr/bin/env bash
#
# Demo completa do fluxo de planejamento: o agente cria e mantém o documento
# markdown, o humano envia feedback e aprova pelo endpoint do desktop, as
# tarefas são criadas a partir do plano aprovado e executadas com trilha de
# eventos, logs e acompanhamento de status.
#
# Uso:
#   ./scripts/demo-planning-workflow.sh
#   DELAY_SECONDS=0 WORK_DELAY_SECONDS=0 ./scripts/demo-planning-workflow.sh
#
# Variáveis:
#   VISUAL_COORDINATOR_URL  URL do backend (padrão http://127.0.0.1:4317)
#   FRONTEND_URL            URL do desktop para o link final (padrão http://localhost:1420)
#   VC_BIN                  caminho da CLI (padrão apps/cli/vc)
#   SKIP_CLI_BUILD=1        não recompila a CLI se o binário existir
#   PLANNER_AGENT           agent-id do agente planejador (padrão agent-planner)
#   HUMAN_AGENT             agent-id do revisor humano simulado (padrão human-reviewer)

set -euo pipefail

BASE_URL="${VISUAL_COORDINATOR_URL:-http://127.0.0.1:4317}"
FRONTEND_URL="${FRONTEND_URL:-http://localhost:1420}"
DELAY_SECONDS="${DELAY_SECONDS:-1}"
WORK_DELAY_SECONDS="${WORK_DELAY_SECONDS:-2}"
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

work_pause() {
  sleep "${WORK_DELAY_SECONDS}"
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

extract_first_status() {
  grep -o '"status"[[:space:]]*:[[:space:]]*"[^"]*"' \
    | head -n 1 \
    | sed -n 's/^"status"[[:space:]]*:[[:space:]]*"\([^"]*\)"$/\1/p'
}

vc_as() {
  local agent="$1"
  shift
  "${VC_BIN}" --server "${BASE_URL}" --agent-id "${agent}" "$@"
}

vc_json_as() {
  local agent="$1"
  shift
  vc_as "${agent}" --output json "$@"
}

vc_planner() { vc_as "${PLANNER_AGENT}" "$@"; }
vc_json_planner() { vc_json_as "${PLANNER_AGENT}" "$@"; }

show_events() {
  local limit="${1:-8}"
  echo "Trilha de eventos do plano (últimos ${limit}):"
  vc_json_planner plan show "${PLAN_ID}" \
    | grep -o '"type":"[^"]*"' \
    | sed 's/"type":"//;s/"//' \
    | tail -n "${limit}" \
    | sed 's/^/  - /'
}

task_status() {
  vc_json_planner task show "$1" | extract_first_status
}

print_task_board() {
  echo "Acompanhamento das tarefas:"
  for index in "${!TASK_IDS[@]}"; do
    printf '  - %-38s status=%s\n' "${TASK_TITLES[${index}]}" "$(task_status "${TASK_IDS[${index}]}")"
  done
}

create_task() {
  local title="$1"
  local spec="$2"
  local position="$3"
  local output
  output=$(vc_json_planner task create "${PLAN_ID}" \
    --title "${title}" --spec "${spec}" --position "${position}")
  TASK_ID=$(printf '%s' "${output}" | extract_id)
  if [[ -z "${TASK_ID}" ]]; then
    echo "Não foi possível criar a tarefa '${title}': ${output}" >&2
    exit 1
  fi
  TASK_IDS+=("${TASK_ID}")
  TASK_TITLES+=("${title}")
  printf '  criada: %s (%s)\n' "${title}" "${TASK_ID}"
}

add_dependency() {
  local task_id="$1"
  local dependency_id="$2"
  echo "  dependência: ${task_id} -> ${dependency_id}"
  vc_json_planner task dependency add "${task_id}" --depends-on "${dependency_id}" >/dev/null
}

run_task() {
  local task_id="$1"
  local agent="$2"
  local title="$3"
  local result="$4"
  local scenario="${5:-ok}"

  echo
  echo "[${agent}] iniciando: ${title}"
  vc_json_as "${agent}" task assign "${task_id}" --agent "${agent}" >/dev/null
  vc_json_as "${agent}" task transition "${task_id}" --to ready >/dev/null
  vc_json_as "${agent}" task transition "${task_id}" --to running >/dev/null
  vc_json_as "${agent}" task log "${task_id}" \
    --message "Contexto carregado; dependências verificadas." >/dev/null
  work_pause

  if [[ "${scenario}" == "attention" ]]; then
    vc_json_as "${agent}" task log "${task_id}" --level error \
      --message "Bloqueio transitório: timeout ao aplicar migração em ambiente local." >/dev/null
    vc_json_as "${agent}" task transition "${task_id}" --to needs_attention >/dev/null
    echo "[${agent}] needs_attention: ${title} (aguardando intervenção)"
    pause
    echo "[monitor] retomando ${title} após correção do ambiente"
    vc_json_as "${agent}" task log "${task_id}" \
      --message "Ambiente corrigido; transação reexecutada com sucesso." >/dev/null
    vc_json_as "${agent}" task transition "${task_id}" --to running >/dev/null
    work_pause
  fi

  vc_json_as "${agent}" task log "${task_id}" \
    --message "Implementação concluída; critérios de aceite verificados." >/dev/null
  work_pause
  vc_json_as "${agent}" task result "${task_id}" --value "${result}" >/dev/null
  vc_json_as "${agent}" task transition "${task_id}" --to completed >/dev/null
  echo "[${agent}] concluído: ${title}"
  pause
}

TASK_IDS=()
TASK_TITLES=()

echo "=== Planejamento: criando plano ==="
PLAN_OUTPUT=$(vc_json_planner plan create \
  --title "Migração do serviço de relatórios" \
  --description "Demo completa de planejamento, aprovação, eventos e acompanhamento de tarefas")
printf '%s\n' "${PLAN_OUTPUT}"
PLAN_ID=$(printf '%s' "${PLAN_OUTPUT}" | extract_id)
pause

echo
echo "=== Planejamento: documento inicial ==="
PLAN_MARKDOWN=$(cat <<'MARKDOWN'
# Contexto

O serviço de relatórios concentra a geração, o agendamento e a entrega dos
relatórios operacionais usados pelos times de produto e suporte. Hoje ele roda
em Node.js e compartilha o processo HTTP da aplicação principal.

A migração para Go reduz o custo de operação, isola o domínio de relatórios e
permite que os agentes de execução trabalhem em partes pequenas e verificáveis.

## Objetivos

- Separar o domínio de relatórios em um serviço com limites explícitos.
- Manter os contratos HTTP atuais durante a transição.
- Tornar o processamento observável, reiniciável e idempotente.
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

## Fluxo de dados

O cliente cria uma solicitação, o backend valida os parâmetros, persiste a
execução como pendente e publica um evento de atualização. Um worker consome a
execução, gera o arquivo e registra o resultado final.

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
- [ ] Validar integração ponta a ponta e documentação operacional.
MARKDOWN
)
REPLACE_OUTPUT=$(printf '%s\n' "${PLAN_MARKDOWN}" |
  vc_json_planner plan doc replace "${PLAN_ID}" --if-revision 0 --file -)
printf '%s\n' "${REPLACE_OUTPUT}"
REVISION=$(printf '%s' "${REPLACE_OUTPUT}" | extract_revision)
OUTLINE_OUTPUT=$(vc_json_planner plan doc outline "${PLAN_ID}")
FIRST_SECTION_ID=$(printf '%s' "${OUTLINE_OUTPUT}" | extract_first_section_id)
pause

echo
echo "=== Planejamento: adicionando e refinando seção de riscos ==="
ADD_OUTPUT=$(printf '%s\n' 'Migração gradual com feature flag e rollback por revisão.' |
  vc_json_planner plan doc add "${PLAN_ID}" --if-revision "${REVISION}" \
    --heading "Riscos" --level 2 --after "${FIRST_SECTION_ID}" --file -)
printf '%s\n' "${ADD_OUTPUT}"
REVISION=$(printf '%s' "${ADD_OUTPUT}" | extract_revision)
RISK_SECTION_ID=$(printf '%s' "${ADD_OUTPUT}" | extract_section_id)
SET_OUTPUT=$(printf '%s\n' \
  '- Rollback por revisão do documento.' \
  '- Migração gradual com feature flag.' |
  vc_json_planner plan doc set "${PLAN_ID}" "${RISK_SECTION_ID}" \
    --if-revision "${REVISION}" --heading "Riscos e mitigação" --level 2 --file -)
printf '%s\n' "${SET_OUTPUT}"
REVISION=$(printf '%s' "${SET_OUTPUT}" | extract_revision)
pause

echo
echo "=== Planejamento: submetendo revisão ${REVISION} ==="
SUBMIT_OUTPUT=$(vc_json_planner plan submit "${PLAN_ID}" --if-revision "${REVISION}")
printf '%s\n' "${SUBMIT_OUTPUT}"
REVISION=$(printf '%s' "${SUBMIT_OUTPUT}" | extract_revision)
show_events 6
pause

echo
echo "=== Revisão humana: enviando feedback em lote ==="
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
vc_planner plan feedback list "${PLAN_ID}" --open
show_events 4
pause

echo
echo "=== Agente: ajustando documento e resolvendo feedback ==="
ADDRESS_OUTPUT=$(printf '%s\n' \
  '- Rollback por revisão do documento.' \
  '- Migração gradual com feature flag.' \
  '- Gatilho de rollback: erro de contrato ou latência acima de 2s por 5 minutos.' |
  vc_json_planner plan doc set "${PLAN_ID}" "${RISK_SECTION_ID}" \
    --if-revision "${REVISION}" --heading "Riscos e mitigação" --level 2 --file -)
printf '%s\n' "${ADDRESS_OUTPUT}"
REVISION=$(printf '%s' "${ADDRESS_OUTPUT}" | extract_revision)
RESOLVE_OUTPUT=$(vc_json_planner plan feedback resolve "${FEEDBACK_ID}" \
  --note "Gatilho objetivo de rollback descrito na seção de riscos.")
printf '%s\n' "${RESOLVE_OUTPUT}"
FINAL_SUBMIT_OUTPUT=$(vc_json_planner plan submit "${PLAN_ID}" --if-revision "${REVISION}")
printf '%s\n' "${FINAL_SUBMIT_OUTPUT}"
REVISION=$(printf '%s' "${FINAL_SUBMIT_OUTPUT}" | extract_revision)
show_events 6
pause

echo
echo "=== Aprovação humana pelo endpoint do desktop (revisão ${REVISION}) ==="
APPROVE_OUTPUT=$(curl --silent --show-error --fail \
  -X POST "${BASE_URL}/api/plans/${PLAN_ID}/document/approve" \
  -H "Content-Type: application/json" \
  -H "X-Agent-Id: ${HUMAN_AGENT}" \
  -d "{\"revision\":${REVISION}}")
printf '%s\n' "${APPROVE_OUTPUT}"
vc_planner plan doc outline "${PLAN_ID}"
show_events 5
pause

echo
echo "=== Execução: criando tarefas do plano aprovado ==="
create_task "Definir contratos HTTP e DTOs" \
  "Descrever requests, responses, erros e validação de parâmetros." 0
T1="${TASK_ID}"
create_task "Modelar domínio de relatórios" \
  "Entidades, invariantes e estados da solicitação de relatório." 1
T2="${TASK_ID}"
create_task "Persistir execuções em SQLite" \
  "Tabelas, migração versionada e repositório transacional." 2
T3="${TASK_ID}"
create_task "Expor endpoints de API" \
  "Criação, consulta de status e download de arquivos." 3
T4="${TASK_ID}"
create_task "Implementar worker assíncrono" \
  "Consumo da fila com retry, idempotência e logs estruturados." 4
T5="${TASK_ID}"
create_task "Validar integração e documentação" \
  "Fluxo ponta a ponta, cenários de erro e guia operacional." 5
T6="${TASK_ID}"

echo
echo "=== Execução: ligando dependências ==="
add_dependency "${T3}" "${T1}"
add_dependency "${T3}" "${T2}"
add_dependency "${T4}" "${T3}"
add_dependency "${T5}" "${T3}"
add_dependency "${T6}" "${T4}"
add_dependency "${T6}" "${T5}"
pause
print_task_board
show_events 8
pause

echo
echo "=== Execução: onda 1 (contratos e domínio) ==="
run_task "${T1}" "agent-contracts" "Definir contratos HTTP e DTOs" \
  "Contratos HTTP e DTOs validados com casos de sucesso e erro."
run_task "${T2}" "agent-domain" "Modelar domínio de relatórios" \
  "Entidades e invariantes do domínio de relatórios implementadas."
print_task_board
show_events 6
pause

echo
echo "=== Execução: onda 2 (persistência com recuperação) ==="
run_task "${T3}" "agent-storage" "Persistir execuções em SQLite" \
  "Migração e repositório SQLite validados com teste de rollback." "attention"
print_task_board
show_events 6
pause

echo
echo "=== Execução: onda 3 (API e worker) ==="
run_task "${T4}" "agent-api" "Expor endpoints de API" \
  "Endpoints de criação, consulta e download cobertos por testes."
run_task "${T5}" "agent-worker" "Implementar worker assíncrono" \
  "Worker com retry, idempotência e logs correlacionados validado."
print_task_board
show_events 6
pause

echo
echo "=== Execução: onda 4 (integração e documentação) ==="
run_task "${T6}" "agent-qa" "Validar integração e documentação" \
  "Fluxo ponta a ponta validado e documentação operacional publicada."
print_task_board
show_events 8
pause

echo
echo "=== Acompanhamento final: detalhe da tarefa com recuperação (task show) ==="
vc_json_planner task show "${T3}"

FINAL_PLAN=$(vc_json_planner plan show "${PLAN_ID}")
FINAL_STATUS=$(printf '%s' "${FINAL_PLAN}" | extract_first_status)

echo
echo "=== Resumo da demo ==="
echo "Plano: ${PLAN_ID}"
echo "Status do plano: ${FINAL_STATUS}"
echo "Documento aprovado: revisão ${REVISION}"
echo "Tarefas executadas: ${#TASK_IDS[@]}"
echo "Frontend: ${FRONTEND_URL}/plans/${PLAN_ID}"
