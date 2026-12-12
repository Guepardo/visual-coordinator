#!/usr/bin/env bash

set -euo pipefail

BASE_URL="${VISUAL_COORDINATOR_URL:-http://127.0.0.1:4317}"
DELAY_SECONDS="${DELAY_SECONDS:-1}"
VC_BIN="${VC_BIN:-apps/cli/vc}"
SKIP_CLI_BUILD="${SKIP_CLI_BUILD:-0}"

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

create_plan() {
  local output
  output=$("${VC_BIN}" --output json plan create \
    --title "Plataforma de coordenação de agentes" \
    --description "Demonstração de um DAG complexo com backend, contratos, frontend e operação")
  printf '%s\n' "${output}"
  PLAN_ID=$(printf '%s' "${output}" | extract_id)
  pause
}

create_task() {
  local title="$1"
  local spec="$2"
  local output
  output=$("${VC_BIN}" --output json task create "${PLAN_ID}" --title "${title}" --spec "${spec}" --position "${TASK_POSITION}")
  printf '%s\n' "${output}"
  CREATED_TASK_ID=$(printf '%s' "${output}" | extract_id)
  pause
}

add_dependency() {
  "${VC_BIN}" --output json task dependency add "$1" --depends-on "$2"
  pause
}

transition_task() {
  "${VC_BIN}" --output json task transition "$1" --to "$2" --agent agent-demo
  pause
}

TASK_POSITION=0
echo "Criando plano..."
create_plan
echo "Plano criado: ${PLAN_ID}"

"${VC_BIN}" --output json plan transition "${PLAN_ID}" --to active
pause

echo "Criando tarefas do grafo..."
TASK_POSITION=0; create_task "Definir domínio" "Formalizar entidades, invariantes e máquinas de estado."; DOMAIN_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=1; create_task "Definir contratos HTTP" "Descrever DTOs, erros e respostas agregadas."; CONTRACTS_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=2; create_task "Implementar persistência" "Evoluir SQLite, migrations e repositórios."; STORAGE_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=3; create_task "Criar casos de uso" "Orquestrar comandos de planos, tarefas e eventos."; APPLICATION_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=4; create_task "Criar API de leitura" "Expor planos, tarefas, edges e eventos para o desktop."; READ_API_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=5; create_task "Criar API de agentes" "Expor criação, dependências, logs e transições."; CLI_API_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=6; create_task "Implementar CLI" "Criar o cliente vc para automações e agentes."; CLI_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=7; create_task "Criar contratos TypeScript" "Validar respostas da API no frontend."; TS_CONTRACTS_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=8; create_task "Construir tela de planos" "Listar planos e exibir o detalhe selecionado."; SCREEN_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=9; create_task "Renderizar grafo React Flow" "Converter tarefas em nodes e dependências em edges."; GRAPH_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=10; create_task "Adicionar polling" "Atualizar o plano enquanto os agentes trabalham."; POLLING_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=11; create_task "Testar integração" "Validar o fluxo completo da API, CLI e desktop."; INTEGRATION_TASK_ID="${CREATED_TASK_ID}"
TASK_POSITION=12; create_task "Documentar operação" "Documentar comandos, endpoints e execução local."; DOCS_TASK_ID="${CREATED_TASK_ID}"

echo "Criando dependências do DAG..."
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

echo "Demonstrando uma tarefa pronta e em execução..."
transition_task "${DOMAIN_TASK_ID}" ready
"${VC_BIN}" --output json task assign "${DOMAIN_TASK_ID}" --agent agent-demo
pause
transition_task "${DOMAIN_TASK_ID}" running
"${VC_BIN}" --output json task log "${DOMAIN_TASK_ID}" --agent agent-demo --message "Agente iniciou a análise do domínio"
"${VC_BIN}" --output json task result "${DOMAIN_TASK_ID}" --agent agent-demo --value "Entidades e transições revisadas"
transition_task "${DOMAIN_TASK_ID}" completed

echo "\nPlano disponível no frontend: ${BASE_URL}"
echo "ID do plano: ${PLAN_ID}"
echo "Para abrir os dados: ${VC_BIN} plan show ${PLAN_ID}"
