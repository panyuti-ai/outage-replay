# shellcheck shell=bash disable=SC2154
closed() { [[ $(./oncall status) == *"users    0 of"*"kubectl  answers"* ]]; }
one_store() { [ "$(kubectl -n shop get pods -l app=store --no-headers | grep -c ' 1/1 ')" = 1 ]; }
choked() { kubectl -n shop get pods -l app=gate | grep -qE 'OOMKilled|CrashLoopBackOff'; }
broken() {
  again closed || { echo "the outage is too mild"; exit 1; }
  again one_store
  expect "^2$" "$(kubectl -n shop get pods -l app=store --no-headers | grep -c Pending)"
  expect "Preempted" "$(kubectl -n shop get events)"
}

rescue() {
  docker start oncall-worker4 oncall-worker5
  kubectl -n shop rollout status deploy/store --timeout=3m
  again choked || { echo "the backlog did not hurt"; exit 1; }
  echo "ok: the stores are back and the gate runs out of memory"
  kubectl -n shop set resources deploy/gate --limits=memory=512Mi
  finished
}

guard() {
  kubectl -n shop patch deployment store --patch-file cases/grafana-2019/answer/priority.yaml
  kubectl -n shop rollout status deployment store --timeout=4m
}
