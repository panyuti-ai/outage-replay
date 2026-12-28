#!/usr/bin/env bash
# Plays a whole shift without a person: outage, rescue, relapse, guard. Takes about ten minutes.
set -euo pipefail
cd "$(dirname "$0")/.."
CASE=${1:-openai-2024}
export ONCALL_LANG=en KUBECONFIG=$PWD/.oncall/kubeconfig
workers="oncall-worker oncall-worker2 oncall-worker3" out=""
export workers out
expect() { grep -q "$1" <<<"$2" || { echo "wanted '$1', got: $2"; exit 1; }; echo "ok: $1"; }
again() { for _ in $(seq 1 40); do "$@" && return; sleep 5; done; return 1; }
finished() { until out=$(./oncall "done" 2>&1); [[ $out != *"visits failed"* && $out != *"no answer"* && $out != *"catching up"* ]]; do sleep 5; done; }
# shellcheck source=/dev/null
. "test/$CASE.sh"

./oncall start "$CASE"
broken
expect "Not yet" "$(./oncall "done" 2>&1 || true)"
sleep "${WAIT:-0}" # WAIT=600 tests a slow rescue
rescue
expect "Stable" "$(./oncall "done")"

expect "It broke again" "$(./oncall prove)"
guard
expect "It held" "$(./oncall prove)"
cat reports/"$CASE"*.md
[ -n "${KEEP:-}" ] || ./oncall stop
