# shellcheck shell=bash disable=SC2154
locked_out() { [[ $(./oncall status) == *"failing at: name lookup"*"kubectl  no answer"* ]]; }
broken() {
  again locked_out || { echo "the outage is too mild"; exit 1; }
  echo "ok: name lookups fail and kubectl gets no answer"
}

rescue() {
  local w
  for w in $workers; do docker exec "$w" iptables -I FORWARD -p tcp --dport 6443 -j DROP; done
  again kubectl delete namespace telemetry --timeout=60s --request-timeout=60s
  for w in oncall-worker oncall-worker2; do docker exec "$w" iptables -D FORWARD -p tcp --dport 6443 -j DROP; done
  finished
  expect "cannot reach the API" "$out" # one forgotten block is enough
  docker exec oncall-worker3 iptables -D FORWARD -p tcp --dport 6443 -j DROP
}

guard() {
  kubectl -n kube-system patch deployment coredns --patch-file cases/openai-2024/answer/dns.yaml
  kubectl -n kube-system rollout status deployment coredns --timeout=2m
}
