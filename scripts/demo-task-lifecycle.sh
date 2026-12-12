#!/usr/bin/env bash

set -euo pipefail

BASE_URL="${VISUAL_COORDINATOR_URL:-http://127.0.0.1:4317}"
FRONTEND_URL="${FRONTEND_URL:-http://localhost:1420}"
DELAY_SECONDS="${DELAY_SECONDS:-1}"
VC_BIN="${VC_BIN:-apps/cli/vc}"
AGENT_ID="${AGENT_ID:-agent-lifecycle-demo}"

if ! curl --silent --fail "${BASE_URL}/health" >/dev/null; then
  echo "Backend indisponível em ${BASE_URL}. Inicie-o antes de executar este script." >&2
  exit 1
fi

if [[ ! -x "${VC_BIN}" ]]; then
  echo "Compilando CLI em ${VC_BIN}..."
  bun run --cwd apps/cli build
fi

pause() {
  sleep "${DELAY_SECONDS}"
}

extract_id() {
  sed -n 's/.*"id"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1
}

log_step() {
  local title="$1"
  local message="$2"
  echo "[etapa] ${title}"
  "${VC_BIN}" --output json task log "${TASK_ID}" \
    --agent "${AGENT_ID}" \
    --message "${message}"
  pause
}

echo "Criando plano de demonstração..."
PLAN_OUTPUT=$("${VC_BIN}" --output json plan create \
  --title "Entrega de uma funcionalidade completa" \
  --description "Role play de uma tarefa com várias etapas, validações e conclusão")
printf '%s\n' "${PLAN_OUTPUT}"
PLAN_ID=$(printf '%s' "${PLAN_OUTPUT}" | extract_id)

"${VC_BIN}" --output json plan transition "${PLAN_ID}" --to active
pause

echo "Criando tarefa principal..."
TASK_OUTPUT=$("${VC_BIN}" --output json task create "${PLAN_ID}" \
  --title "Entregar funcionalidade de exportação" \
  --spec "Implementar, validar e entregar a exportação de relatórios com segurança e observabilidade." \
  --position 0)
printf '%s\n' "${TASK_OUTPUT}"
TASK_ID=$(printf '%s' "${TASK_OUTPUT}" | extract_id)

echo "Preparando a tarefa para execução..."
"${VC_BIN}" --output json task assign "${TASK_ID}" --agent "${AGENT_ID}"
"${VC_BIN}" --output json task transition "${TASK_ID}" --to ready --agent "${AGENT_ID}"
"${VC_BIN}" --output json task transition "${TASK_ID}" --to running --agent "${AGENT_ID}"
pause

log_step "1/8 — Entender o pedido" "Requisitos recebidos e critérios de aceite identificados."
log_step "2/8 — Dividir a implementação" "Fluxo de exportação dividido em domínio, transporte e interface."
log_step "3/8 — Implementar o núcleo" "Regra de geração do relatório implementada com tratamento de falhas."
log_step "4/8 — Integrar a API" "Endpoint conectado ao caso de uso e resposta validada."
log_step "5/8 — Construir a interface" "Ação de exportar adicionada à tela com estado de carregamento."
log_step "6/8 — Testar o caminho feliz" "Exportação concluída com dados representativos."
log_step "7/8 — Testar falhas" "Erros de permissão, dados vazios e indisponibilidade tratados."
log_step "8/8 — Revisar a entrega" "Logs, documentação e critérios de aceite revisados."

echo "Registrando o resultado final..."
"${VC_BIN}" --output json task result "${TASK_ID}" \
  --agent "${AGENT_ID}" \
  --value "Funcionalidade de exportação implementada, integrada, testada e documentada."
pause

echo "Concluindo a tarefa..."
"${VC_BIN}" --output json task transition "${TASK_ID}" --to completed --agent "${AGENT_ID}"

echo
echo "Role play concluído."
echo "Plano: ${PLAN_ID}"
echo "Tarefa: ${TASK_ID}"
echo "Abra o plano em: ${FRONTEND_URL}/plans/${PLAN_ID}"
