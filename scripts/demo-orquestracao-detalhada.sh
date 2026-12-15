#!/usr/bin/env bash
#
# Demo detalhada do visual coordinator: DAG declarativo, ondas calculadas
# automaticamente, retry autônomo, handoff humano e relatório final.
#
# Uso:
#   ./demo-orquestracao-detalhada.sh
#   PARALLEL=1 ./demo-orquestracao-detalhada.sh
#   DELAY_SECONDS=0 WORK_DELAY_SECONDS=0 ./demo-orquestracao-detalhada.sh
#
# Variáveis:
#   VISUAL_COORDINATOR_URL  URL do backend (padrão http://127.0.0.1:4317)
#   VC_BIN                  caminho da CLI (padrão apps/cli/vc)
#   SKIP_CLI_BUILD=1        não recompila a CLI se o binário existir
#   PARALLEL=1              executa as tarefas de cada onda concorrentemente
#   MAX_ATTEMPTS            tentativas antes do handoff humano (padrão 3)
#   REPORT_DIR              onde salvar o JSON final (padrão ./reports)

set -euo pipefail

BASE_URL="${VISUAL_COORDINATOR_URL:-http://127.0.0.1:4317}"
DELAY_SECONDS="${DELAY_SECONDS:-1}"
WORK_DELAY_SECONDS="${WORK_DELAY_SECONDS:-2}"
VC_BIN="${VC_BIN:-apps/cli/vc}"
PARALLEL="${PARALLEL:-0}"
MAX_ATTEMPTS="${MAX_ATTEMPTS:-3}"
REPORT_DIR="${REPORT_DIR:-reports}"

# ---------------------------------------------------------------------------
# Definição do DAG (fonte única de verdade)
# ---------------------------------------------------------------------------
KEYS=(); AGENTS=(); TITLES=(); SPECS=(); DEPS=(); SCENARIOS=(); IDS=()

# define_task <chave> <agente> <cenário> "<deps>" <título> <objetivo> <entregáveis> <aceite>
# cenário: ok | retry (falha transitória) | handoff (esgota retries, humano intervém)
define_task() {
  KEYS+=("$1")
  AGENTS+=("$2")
  SCENARIOS+=("$3")
  DEPS+=("$4")
  TITLES+=("$5")
  SPECS+=("$(printf '## Objetivo\n%s\n\n## Entregáveis\n%s\n\n## Critérios de aceite\n%s' "$6" "$7" "$8")")
}

# Fundação
define_task domain agent-domain ok "" "Definir domínio" \
  "Formalizar Plan, Task, Dependency e Event." \
  "Entidades, value objects e máquinas de estado." \
  "Transições inválidas são rejeitadas; o DAG não admite ciclos."
define_task adr agent-architect ok "" "Registrar decisões de arquitetura" \
  "Documentar camadas, limites e estratégia de concorrência." \
  "ADRs de clean architecture, SQLite e polling." \
  "Cada ADR traz contexto, decisão, alternativas e consequências."

# Contratos e persistência
define_task errors agent-contracts ok "domain" "Criar catálogo de erros" \
  "Padronizar códigos de erro do domínio e do HTTP." \
  "Tabela de códigos, status HTTP e mensagens." \
  "Todo erro de domínio mapeia para um único código estável."
define_task contracts agent-contracts ok "domain errors" "Definir contratos HTTP" \
  "Descrever DTOs e respostas agregadas." \
  "Schemas de request e response com exemplos." \
  "Payload inválido retorna erro do catálogo, indicando o campo."
define_task schema agent-storage ok "domain adr" "Modelar schema SQLite" \
  "Desenhar tabelas, índices e constraints." \
  "Migrations versionadas com rollback." \
  "Dependência duplicada é impedida pelo banco."
define_task repos agent-storage retry "schema" "Implementar repositórios" \
  "Persistir o domínio atrás de interfaces." \
  "Repositórios e transações." \
  "Escritas compostas são atômicas; contenção de lock tem retry."

# Aplicação
define_task usecases agent-application ok "domain repos" "Criar casos de uso" \
  "Orquestrar comandos de planos e tarefas." \
  "Commands, queries e portas." \
  "Nenhum caso de uso depende de framework HTTP."
define_task events agent-events ok "repos" "Registrar trilha de eventos" \
  "Gravar toda mudança de estado." \
  "Event log append-only com ator e timestamp." \
  "O histórico permite explicar o estado atual de cada tarefa."
define_task retry agent-application ok "usecases" "Definir política de retry" \
  "Configurar tentativas, backoff e handoff humano." \
  "Política por tipo de falha." \
  "Retries esgotados levam a needs_attention."

# APIs e clientes
define_task read_api agent-read-api ok "usecases events contracts" "Criar API de leitura" \
  "Expor planos, tarefas, edges e eventos." \
  "Endpoints agregados." \
  "Uma chamada traz o plano completo, sem consultas N+1."
define_task agent_api agent-cli-api ok "usecases retry contracts" "Criar API de agentes" \
  "Expor criação, dependências, logs e transições." \
  "Endpoints de comando." \
  "Transição inválida devolve conflito com o estado atual."
define_task cli agent-cli handoff "agent_api contracts" "Implementar CLI" \
  "Criar o cliente vc para automações e agentes." \
  "Comandos plan e task com saída JSON." \
  "Código de saída diferente de zero em qualquer erro da API."
define_task ts_contracts agent-frontend ok "contracts" "Criar contratos TypeScript" \
  "Validar respostas da API no frontend." \
  "Schemas e tipos derivados." \
  "Resposta fora do contrato gera erro legível na tela."

# Interface
define_task screen agent-ui ok "read_api ts_contracts" "Construir tela de planos" \
  "Listar planos e exibir o selecionado." \
  "Lista e detalhe." \
  "Estados de carregamento, erro e vazio cobertos."
define_task graph agent-graph ok "screen ts_contracts" "Renderizar grafo React Flow" \
  "Converter tarefas em nodes e dependências em edges." \
  "Layout em camadas e cores por status." \
  "Atualizações preservam zoom e posição."
define_task inspector agent-ui ok "graph events" "Criar inspetor de tarefa" \
  "Mostrar spec, logs e resultado do node clicado." \
  "Painel lateral." \
  "Logs de erro ficam destacados e em ordem cronológica."
define_task polling agent-polling retry "screen read_api" "Adicionar polling" \
  "Atualizar o plano enquanto os agentes trabalham." \
  "Polling com cancelamento e backoff." \
  "Polling para quando o plano é concluído."

# Qualidade e operação
define_task observability agent-ops ok "agent_api events" "Adicionar observabilidade" \
  "Correlacionar requisições, agentes e tarefas." \
  "Logs estruturados e métricas de duração e retry." \
  "Todo log carrega plan_id, task_id e agent_id."
define_task integration agent-qa handoff "cli graph polling inspector" "Testar integração" \
  "Validar CLI, API, persistência e desktop." \
  "Suíte ponta a ponta com caminho feliz e falhas." \
  "Cenário de recuperação passa sem intervenção no banco."
define_task docs agent-docs ok "cli read_api observability" "Documentar operação" \
  "Explicar execução local e resposta a incidentes." \
  "Guia de comandos, endpoints e runbook." \
  "Alguém novo roda a demo seguindo apenas o guia."

TOTAL=${#KEYS[@]}

# ---------------------------------------------------------------------------
# Utilitários
# ---------------------------------------------------------------------------
say() { printf '[%s] %s\n' "$(date +%H:%M:%S)" "$*"; }
die() { echo "ERRO: $*" >&2; exit 1; }
pause() { sleep "${DELAY_SECONDS}"; }
work_pause() { sleep "${WORK_DELAY_SECONDS}"; }
extract_id() { sed -n 's/.*"id"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1; }

index_of() {
  local i
  for ((i = 0; i < TOTAL; i++)); do
    [[ "${KEYS[i]}" == "$1" ]] && { echo "$i"; return 0; }
  done
  die "dependência desconhecida: $1"
}

# Agrupa as tarefas em ondas (ordenação topológica) e detecta ciclos.
WAVES=()
compute_waves() {
  local done_set=" " placed=0 i dep ready wave
  while ((placed < TOTAL)); do
    wave=""
    for ((i = 0; i < TOTAL; i++)); do
      [[ "${done_set}" == *" ${KEYS[i]} "* ]] && continue
      ready=1
      for dep in ${DEPS[i]}; do
        index_of "${dep}" >/dev/null
        [[ "${done_set}" == *" ${dep} "* ]] || ready=0
      done
      ((ready)) && wave="${wave} ${i}"
    done
    [[ -n "${wave}" ]] || die "o DAG contém um ciclo"
    for i in ${wave}; do
      done_set="${done_set}${KEYS[i]} "
      placed=$((placed + 1))
    done
    WAVES+=("${wave}")
  done
}

# ---------------------------------------------------------------------------
# Ciclo de vida de uma tarefa
# ---------------------------------------------------------------------------
vc_as() {
  local agent="$1"
  shift
  "${VC_BIN}" --agent-id "${agent}" --output json "$@" >/dev/null
}

log_task() {
  if [[ -n "${4:-}" ]]; then
    vc_as "$1" task log "$2" --level "$4" --message "$3"
  else
    vc_as "$1" task log "$2" --message "$3"
  fi
}

transition() { vc_as "$1" task transition "$2" --to "$3"; }

run_task() {
  local i="$1"
  local id="${IDS[i]}" agent="${AGENTS[i]}" title="${TITLES[i]}" scenario="${SCENARIOS[i]}"
  local attempts=1 handoff=false started=${SECONDS} attempt

  say "[${agent}] iniciando: ${title}"
  vc_as "${agent}" task assign "${id}" --agent "${agent}"
  transition "${agent}" "${id}" ready
  transition "${agent}" "${id}" running
  log_task "${agent}" "${id}" "Contexto carregado. Dependências: ${DEPS[i]:-nenhuma}."
  log_task "${agent}" "${id}" "Plano de execução: analisar, implementar, validar."
  work_pause

  case "${scenario}" in
    retry)
      log_task "${agent}" "${id}" "Tentativa 1/${MAX_ATTEMPTS} falhou: timeout transitório." error
      say "[${agent}] retry autônomo: ${title}"
      work_pause
      log_task "${agent}" "${id}" "Tentativa 2/${MAX_ATTEMPTS} após backoff de 2s."
      attempts=2
      ;;
    handoff)
      for ((attempt = 1; attempt <= MAX_ATTEMPTS; attempt++)); do
        log_task "${agent}" "${id}" \
          "Tentativa ${attempt}/${MAX_ATTEMPTS} falhou: resposta fora do contrato de erro." error
        work_pause
      done
      transition "${agent}" "${id}" needs_attention
      log_task "${agent}" "${id}" "Retries esgotados. Aguardando decisão humana." error
      say "[${agent}] needs_attention: ${title}"
      pause
      pause
      log_task "${agent}" "${id}" "Intervenção humana (simulada): contrato de erro alinhado."
      transition "${agent}" "${id}" running
      attempts=$((MAX_ATTEMPTS + 1))
      handoff=true
      say "[${agent}] retomado após handoff: ${title}"
      ;;
  esac

  log_task "${agent}" "${id}" "Implementação concluída; validando critérios de aceite."
  work_pause
  log_task "${agent}" "${id}" "Critérios de aceite verificados."

  vc_as "${agent}" task result "${id}" --value "$(printf \
    '{"summary":"%s concluída","agent":"%s","attempts":%d,"humanHandoff":%s,"durationSeconds":%d,"simulated":true}' \
    "${title}" "${agent}" "${attempts}" "${handoff}" "$((SECONDS - started))")"
  transition "${agent}" "${id}" completed
  say "[${agent}] concluído: ${title} (tentativas: ${attempts})"
  pause
}

run_wave() {
  local number="$1" i pid failed=0
  local pids=()
  echo
  echo "=== Onda ${number}/${#WAVES[@]} ==="
  for i in $2; do
    if [[ "${PARALLEL}" == "1" ]]; then
      run_task "$i" &
      pids+=("$!")
    else
      run_task "$i"
    fi
  done
  if [[ "${PARALLEL}" == "1" ]]; then
    for pid in "${pids[@]}"; do
      wait "${pid}" || failed=1
    done
    ((failed == 0)) || die "falha em uma ou mais tarefas da onda ${number}"
  fi
}

# ---------------------------------------------------------------------------
# Execução
# ---------------------------------------------------------------------------
PLAN_ID=""
on_exit() {
  local code=$?
  if ((code != 0)) && [[ -n "${PLAN_ID}" ]]; then
    echo "Interrompido (código ${code}). Inspecione: ${BASE_URL}/api/plans/${PLAN_ID}" >&2
  fi
}
trap on_exit EXIT

compute_waves

curl --silent --fail --max-time 5 "${BASE_URL}/health" >/dev/null \
  || die "backend indisponível em ${BASE_URL}. Inicie-o antes de executar."

if [[ "${SKIP_CLI_BUILD:-0}" != "1" || ! -x "${VC_BIN}" ]]; then
  say "Compilando CLI em ${VC_BIN}..."
  bun run --cwd apps/cli build
fi

say "Criando plano com ${TOTAL} tarefas em ${#WAVES[@]} ondas..."
PLAN_OUTPUT=$("${VC_BIN}" --output json plan create \
  --title "Plataforma de coordenação de agentes (demo detalhada)" \
  --description "DAG de ${TOTAL} tarefas com retry autônomo, handoff humano, eventos e observabilidade")
PLAN_ID=$(printf '%s' "${PLAN_OUTPUT}" | extract_id)
[[ -n "${PLAN_ID}" ]] || die "não foi possível obter o id do plano: ${PLAN_OUTPUT}"
"${VC_BIN}" --output json plan transition "${PLAN_ID}" --to active >/dev/null

for ((i = 0; i < TOTAL; i++)); do
  output=$("${VC_BIN}" --output json task create "${PLAN_ID}" \
    --title "${TITLES[i]}" --spec "${SPECS[i]}" --position "${i}")
  id=$(printf '%s' "${output}" | extract_id)
  [[ -n "${id}" ]] || die "não foi possível obter o id da tarefa: ${output}"
  IDS+=("${id}")
  say "tarefa criada: ${TITLES[i]} (${id})"
done

say "Ligando dependências..."
EDGES=0
for ((i = 0; i < TOTAL; i++)); do
  for dep in ${DEPS[i]}; do
    j=$(index_of "${dep}")
    "${VC_BIN}" --output json task dependency add "${IDS[i]}" --depends-on "${IDS[j]}" >/dev/null
    EDGES=$((EDGES + 1))
  done
done
say "${EDGES} dependências criadas."
pause

for ((w = 0; w < ${#WAVES[@]}; w++)); do
  run_wave "$((w + 1))" "${WAVES[w]}"
done

PLAN_DETAILS=$("${VC_BIN}" --output json plan show "${PLAN_ID}")
mkdir -p "${REPORT_DIR}"
REPORT_FILE="${REPORT_DIR}/plan-${PLAN_ID}.json"
printf '%s\n' "${PLAN_DETAILS}" >"${REPORT_FILE}"

PLAN_STATUS=$(printf '%s' "${PLAN_DETAILS}" \
  | grep -o '"status"[[:space:]]*:[[:space:]]*"[^"]*"' \
  | head -n 1 \
  | sed -n 's/.*"\([^"]*\)"$/\1/p')
[[ "${PLAN_STATUS}" == "completed" ]] \
  || die "estado final inesperado: ${PLAN_STATUS:-desconhecido} (veja ${REPORT_FILE})"

retries=0
handoffs=0
for scenario in "${SCENARIOS[@]}"; do
  case "${scenario}" in
    retry) retries=$((retries + 1)) ;;
    handoff) handoffs=$((handoffs + 1)) ;;
  esac
done

echo
echo "=============== Resumo ==============="
echo "Plano:            ${PLAN_ID}"
echo "Status:           ${PLAN_STATUS}"
echo "Tarefas:          ${TOTAL}"
echo "Dependências:     ${EDGES}"
echo "Ondas:            ${#WAVES[@]}"
echo "Retry autônomo:   ${retries}"
echo "Handoff humano:   ${handoffs} (simulado)"
echo "Tempo total:      ${SECONDS}s"
echo "Relatório:        ${REPORT_FILE}"
echo "API:              ${BASE_URL}/api/plans/${PLAN_ID}"
