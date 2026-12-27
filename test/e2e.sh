#!/usr/bin/env bash
# Plays a whole shift without a person: outage, rescue, relapse, guard. Takes about ten minutes.
set -euo pipefail
cd "$(dirname "$0")/.."
export ONCALL_LANG=en KUBECONFIG=$PWD/.oncall/kubeconfig
workers="oncall-worker oncall-worker2 oncall-worker3"
expect() { grep -q "$1" <<<"$2" || { echo "wanted '$1', got: $2"; exit 1; }; echo "ok: $1"; }
again() { for _ in $(seq 1 40); do "$@" && return; sleep 5; done; return 1; }

./oncall start
locked_out() { [[ $(./oncall status) == *"failing at: name lookup"*"kubectl  no answer"* ]]; }
again locked_out || { echo "the outage is too mild"; exit 1; }
echo "ok: name lookups fail and kubectl gets no answer"
expect "Not yet" "$(./oncall "done" 2>&1 || true)"
sleep "${WAIT:-0}" # WAIT=600 tests a slow rescue

for w in $workers; do docker exec "$w" iptables -I FORWARD -p tcp --dport 6443 -j DROP; done
again kubectl delete namespace telemetry --timeout=60s --request-timeout=60s
for w in oncall-worker oncall-worker2; do docker exec "$w" iptables -D FORWARD -p tcp --dport 6443 -j DROP; done
until out=$(./oncall "done" 2>&1); [[ $out != *"visits failed"* && $out != *"no answer"* && $out != *"catching up"* ]]; do sleep 5; done
expect "cannot reach the API" "$out" # one forgotten block is enough
docker exec oncall-worker3 iptables -D FORWARD -p tcp --dport 6443 -j DROP
expect "Stable" "$(./oncall "done")"

expect "It broke again" "$(./oncall prove)"
kubectl -n kube-system patch deployment coredns --patch-file cases/openai-2024/answer/dns.yaml
kubectl -n kube-system rollout status deployment coredns --timeout=2m
expect "It held" "$(./oncall prove)"
cat reports/*.md
[ -n "${KEEP:-}" ] || ./oncall stop
