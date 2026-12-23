#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
export GOCACHE="${GOCACHE:-/tmp/visual-coordinator-go-cache}"
COVERAGE_DIR="${COVERAGE_DIR:-/tmp/visual-coordinator-coverage}"
case "$COVERAGE_DIR" in
	/*) ;;
	*) COVERAGE_DIR="$ROOT_DIR/$COVERAGE_DIR" ;;
esac

mkdir -p "$COVERAGE_DIR"

module_minimum() {
	case "$1" in
		apps/backend) echo "${COVERAGE_MIN_BACKEND:-90.0}" ;;
		apps/cli) echo "${COVERAGE_MIN_CLI:-90.0}" ;;
		*) echo "${COVERAGE_MIN_GO:-90.0}" ;;
	esac
}

measure_module() {
	local module="$1"
	local minimum profile total
	minimum="$(module_minimum "$module")"
	profile="$COVERAGE_DIR/$(basename "$module").cover.out"
	rm -f "$profile"

	echo "==> coverage ($module, minimum ${minimum}%, mode=atomic, count=1)"
	(
		cd "$ROOT_DIR/$module"
		go test -count=1 -covermode=atomic -coverprofile="$profile" ./...
	)
	total="$(
		cd "$ROOT_DIR/$module"
		go tool cover -func="$profile" | awk '$1 == "total:" { gsub("%", "", $3); print $3 }'
	)"
	if [[ -z "$total" ]]; then
		echo "ERROR: could not determine coverage for $module" >&2
		exit 1
	fi
	printf 'coverage %s: %s%% (minimum %s%%)\n' "$module" "$total" "$minimum"
	awk -v got="$total" -v min="$minimum" 'BEGIN { if (got + 0 < min + 0) exit 1 }' || {
		echo "ERROR: coverage for $module ($total%) is below the minimum ($minimum%)" >&2
		exit 1
	}
}

if [[ "$#" -gt 0 ]]; then
	modules=("$@")
else
	modules=(apps/backend apps/cli)
fi

for module in "${modules[@]}"; do
	measure_module "$module"
done
