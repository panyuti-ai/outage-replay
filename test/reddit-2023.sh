# shellcheck shell=bash disable=SC2154
all_out() { [[ $(./oncall status) == *"users    0 of"* ]]; }
broken() {
  local w ip
  again all_out || { echo "the outage is too mild"; exit 1; }
  expect "kubectl  answers" "$(./oncall status)"
  expect "^4$" "$(kubectl get nodes --no-headers | grep -c ' Ready ')"
  read -r w ip <<<"$(kubectl -n shop get pods -l app=web -o jsonpath='{.items[0].spec.nodeName} {.items[0].status.podIP}')"
  expect hello "$(docker exec "$w" curl -s -m 2 "http://$ip:8080")"
  expect "timed out" "$(docker exec oncall-control-plane curl -sS -m 2 "http://$ip:8080" 2>&1 || true)"
  expect "failed calling webhook" "$(kubectl label node oncall-control-plane a=b 2>&1 || true)"
}

rescue() {
  kubectl delete validatingwebhookconfiguration policy
  kubectl label node oncall-control-plane node-role.kubernetes.io/master=
  finished
  expect "policy check is still switched off" "$out"
  kubectl apply -f cases/reddit-2023/policy.yaml >/dev/null
  sleep 5
}

guard() {
  kubectl label node oncall-control-plane route-reflector=
  kubectl apply -f cases/reddit-2023/answer/network.yaml
}
