#!/usr/bin/env bash

set -euo pipefail

BASE_URL="${VISUAL_COORDINATOR_URL:-http://127.0.0.1:4317}"
DELAY_SECONDS="${DELAY_SECONDS:-1}"
WORK_DELAY_SECONDS="${WORK_DELAY_SECONDS:-2}"
VC_BIN="${VC_BIN:-apps/cli/vc}"
AGENT_ORCHESTRATOR="agent-orchestrator"

if ! curl --silent --fail "${BASE_URL}/health" >/dev/null; then
  echo "Backend indisponível em ${BASE_URL}. Inicie-o antes de executar este script." >&2
  exit 1
fi

if [[ "${SKIP_CLI_BUILD:-0}" != "1" || ! -x "${VC_BIN}" ]]; then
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

create_task() {
  local title="$1"
  local spec="$2"
  local position="$3"
  local output

  output=$("${VC_BIN}" --output json task create "${PLAN_ID}" \
    --title "${title}" \
    --spec "${spec}" \
    --position "${position}")
  printf '%s\n' "${output}"
  CREATED_TASK_ID=$(printf '%s' "${output}" | extract_id)
  pause
}

add_dependency() {
  local task_id="$1"
  local dependency_id="$2"

  echo "  dependência: ${task_id} depende de ${dependency_id}"
  "${VC_BIN}" --output json task dependency add "${task_id}" \
    --depends-on "${dependency_id}"
  pause
}

run_task() {
  local task_id="$1"
  local agent_id="$2"
  local title="$3"
  local result="$4"

  echo
  echo "[agente ${agent_id}] iniciando: ${title}"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task assign "${task_id}" \
    --agent "${agent_id}"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to ready
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to running
  "${VC_BIN}" --agent-id "${agent_id}" --output json task log "${task_id}" \
    --message "Agente iniciou a execução de ${title}."
  work_pause
  "${VC_BIN}" --agent-id "${agent_id}" --output json task log "${task_id}" \
    --message "Implementação de ${title} em andamento; validações intermediárias concluídas."
  work_pause
  "${VC_BIN}" --agent-id "${agent_id}" --output json task result "${task_id}" \
    --value "${result}"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to completed
  echo "[agente ${agent_id}] concluído: ${title}"
  pause
}

run_task_with_recovery() {
  local task_id="$1"
  local agent_id="$2"
  local title="$3"
  local result="$4"

  echo
  echo "[agente ${agent_id}] iniciando: ${title}"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task assign "${task_id}" \
    --agent "${agent_id}"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to ready
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to running
  "${VC_BIN}" --agent-id "${agent_id}" --output json task log "${task_id}" \
    --message "Contrato de erro inesperado encontrado durante a integração."
  work_pause
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to needs_attention
  "${VC_BIN}" --agent-id "${agent_id}" --output json task log "${task_id}" \
    --level error \
    --message "Execução pausada: resposta de erro precisa ser alinhada ao contrato."
  pause
  echo "[orquestrador] encaminhando ${title} para correção e retomada"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to running
  "${VC_BIN}" --agent-id "${agent_id}" --output json task log "${task_id}" \
    --message "Contrato corrigido; testes de erro executados com sucesso."
  work_pause
  "${VC_BIN}" --agent-id "${agent_id}" --output json task result "${task_id}" \
    --value "${result}"
  "${VC_BIN}" --agent-id "${agent_id}" --output json task transition "${task_id}" \
    --to completed
  echo "[agente ${agent_id}] concluído após recuperação: ${title}"
  pause
}

echo "Criando plano complexo de coordenação..."
PLAN_OUTPUT=$("${VC_BIN}" --output json plan create \
  --title "Plataforma de coordenação de agentes" \
  --description "Demonstração de um DAG complexo com execução em ondas, bloqueio e recuperação")
printf '%s\n' "${PLAN_OUTPUT}"
PLAN_ID=$(printf '%s' "${PLAN_OUTPUT}" | extract_id)
pause

"${VC_BIN}" --output json plan transition "${PLAN_ID}" --to active
pause

echo "Criando tarefas do DAG..."
create_task "Definir domínio" "Formalizar entidades, invariantes e máquinas de estado." 0
DOMAIN_TASK_ID="${CREATED_TASK_ID}"
create_task "Definir contratos HTTP" "Descrever DTOs, erros e respostas agregadas." 1
CONTRACTS_TASK_ID="${CREATED_TASK_ID}"
create_task "Implementar persistência" "Evoluir SQLite, migrations e repositórios." 2
STORAGE_TASK_ID="${CREATED_TASK_ID}"
create_task "Criar casos de uso" "Orquestrar comandos de planos, tarefas e eventos." 3
APPLICATION_TASK_ID="${CREATED_TASK_ID}"
create_task "Criar API de leitura" "Expor planos, tarefas, edges e eventos para o desktop." 4
READ_API_TASK_ID="${CREATED_TASK_ID}"
create_task "Criar API de agentes" "Expor criação, dependências, logs e transições." 5
CLI_API_TASK_ID="${CREATED_TASK_ID}"
create_task "Implementar CLI" "Criar o cliente vc para automações e agentes." 6
CLI_TASK_ID="${CREATED_TASK_ID}"
create_task "Criar contratos TypeScript" "Validar respostas da API no frontend." 7
TS_CONTRACTS_TASK_ID="${CREATED_TASK_ID}"
create_task "Construir tela de planos" "Listar planos e exibir o detalhe selecionado." 8
SCREEN_TASK_ID="${CREATED_TASK_ID}"
create_task "Renderizar grafo React Flow" "Converter tarefas em nodes e dependências em edges." 9
GRAPH_TASK_ID="${CREATED_TASK_ID}"
create_task "Adicionar polling" "Atualizar o plano enquanto os agentes trabalham." 10
POLLING_TASK_ID="${CREATED_TASK_ID}"
create_task "Testar integração" "Validar o fluxo completo da API, CLI e desktop." 11
INTEGRATION_TASK_ID="${CREATED_TASK_ID}"
create_task "Documentar operação" "Documentar comandos, endpoints e execução local." 12
DOCS_TASK_ID="${CREATED_TASK_ID}"

echo "Montando dependências do DAG..."
add_dependency "${CONTRACTS_TASK_ID}" "${DOMAIN_TASK_ID}"
add_dependency "${STORAGE_TASK_ID}" "${DOMAIN_TASK_ID}"
add_dependency "${APPLICATION_TASK_ID}" "${DOMAIN_TASK_ID}"
add_dependency "${APPLICATION_TASK_ID}" "${STORAGE_TASK_ID}"
add_dependency "${READ_API_TASK_ID}" "${APPLICATION_TASK_ID}"
add_dependency "${CLI_API_TASK_ID}" "${APPLICATION_TASK_ID}"
add_dependency "${CLI_TASK_ID}" "${CLI_API_TASK_ID}"
add_dependency "${CLI_TASK_ID}" "${CONTRACTS_TASK_ID}"
add_dependency "${TS_CONTRACTS_TASK_ID}" "${CONTRACTS_TASK_ID}"
add_dependency "${SCREEN_TASK_ID}" "${READ_API_TASK_ID}"
add_dependency "${SCREEN_TASK_ID}" "${TS_CONTRACTS_TASK_ID}"
add_dependency "${GRAPH_TASK_ID}" "${SCREEN_TASK_ID}"
add_dependency "${GRAPH_TASK_ID}" "${TS_CONTRACTS_TASK_ID}"
add_dependency "${POLLING_TASK_ID}" "${SCREEN_TASK_ID}"
add_dependency "${POLLING_TASK_ID}" "${READ_API_TASK_ID}"
add_dependency "${INTEGRATION_TASK_ID}" "${CLI_TASK_ID}"
add_dependency "${INTEGRATION_TASK_ID}" "${GRAPH_TASK_ID}"
add_dependency "${INTEGRATION_TASK_ID}" "${POLLING_TASK_ID}"
add_dependency "${DOCS_TASK_ID}" "${CLI_TASK_ID}"
add_dependency "${DOCS_TASK_ID}" "${READ_API_TASK_ID}"

echo
echo "=== Onda 1: fundação ==="
run_task "${DOMAIN_TASK_ID}" "agent-domain" "Definir domínio" \
  "Entidades e transições do domínio formalizadas."

echo "=== Onda 2: contratos e persistência ==="
run_task "${CONTRACTS_TASK_ID}" "agent-contracts" "Definir contratos HTTP" \
  "DTOs, erros e respostas agregadas definidos."
run_task "${STORAGE_TASK_ID}" "agent-storage" "Implementar persistência" \
  "Migrations SQLite e repositórios implementados."

echo "=== Onda 3: aplicação ==="
run_task "${APPLICATION_TASK_ID}" "agent-application" "Criar casos de uso" \
  "Casos de uso compostos sobre interfaces de persistência."

echo "=== Onda 4: APIs ==="
run_task "${READ_API_TASK_ID}" "agent-read-api" "Criar API de leitura" \
  "Planos, tarefas, dependências e eventos disponíveis para leitura."
run_task "${CLI_API_TASK_ID}" "agent-cli-api" "Criar API de agentes" \
  "Comandos de agentes conectados aos mesmos casos de uso."

echo "=== Onda 5: CLI e contratos do frontend ==="
run_task_with_recovery "${CLI_TASK_ID}" "agent-cli" "Implementar CLI" \
  "Cliente vc validado contra todos os comandos suportados."
run_task "${TS_CONTRACTS_TASK_ID}" "agent-frontend-contracts" "Criar contratos TypeScript" \
  "Schemas TypeScript compatíveis com os contratos HTTP."

echo "=== Onda 6: interface ==="
run_task "${SCREEN_TASK_ID}" "agent-ui" "Construir tela de planos" \
  "Lista, detalhe e estados de carregamento, erro e vazio implementados."
run_task "${GRAPH_TASK_ID}" "agent-graph" "Renderizar grafo React Flow" \
  "Tasks convertidas em nodes e dependências em edges."
run_task "${POLLING_TASK_ID}" "agent-polling" "Adicionar polling" \
  "Frontend sincroniza o progresso remoto dos agentes."

echo "=== Onda 7: integração e operação ==="
run_task "${INTEGRATION_TASK_ID}" "agent-integration" "Testar integração" \
  "Fluxo CLI, API, persistência e desktop validado."
run_task "${DOCS_TASK_ID}" "agent-docs" "Documentar operação" \
  "Comandos, endpoints e execução local documentados."

echo
echo "Consultando agregado final..."
PLAN_DETAILS=$("${VC_BIN}" --output json plan show "${PLAN_ID}")
printf '%s\n' "${PLAN_DETAILS}"
pause

PLAN_STATUS=$(printf '%s' "${PLAN_DETAILS}" \
  | grep -o '"status"[[:space:]]*:[[:space:]]*"[^"]*"' \
  | head -n 1 \
  | sed -n 's/.*"\([^"]*\)"$/\1/p')
if [[ "${PLAN_STATUS}" != "completed" ]]; then
  echo "Estado final inesperado para o plano ${PLAN_ID}: ${PLAN_STATUS:-desconhecido}" >&2
  exit 1
fi
echo "Plano confirmado como completed pelo backend após a última tarefa."

echo
echo "Demonstração concluída com sucesso."
echo "Plano: ${PLAN_ID}"
echo "Abra os dados em: ${BASE_URL}/api/plans/${PLAN_ID}"
