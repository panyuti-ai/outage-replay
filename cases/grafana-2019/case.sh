# shellcheck shell=bash
# What only this case needs. Read by ../../oncall.
SPARE=("$CLUSTER-worker4" "$CLUSTER-worker5")

# A store asks for 60% of a machine, whatever size your computer is.
sized() { sed "s/STORE_MEMORY/$(cat "$STATE/memory")/" "$DIR/$1"; }

switch_off() {
  local n
  for n in "${SPARE[@]}"; do
    docker update --restart=no "$n" >/dev/null # or it comes back with Docker
    docker stop "$n" >/dev/null
    quiet kubectl delete node "$n" --ignore-not-found
    quiet kubectl delete pod -A --field-selector "spec.nodeName=$n" --force --grace-period=0
  done
}

prepare() {
  say "3/4 Opening the shop, and switching two spare machines off" "3/4 開店，再把兩台備用機器關掉"
  kubectl get node "$CLUSTER-worker" -o jsonpath='{.status.allocatable.memory}' | awk '{print int($1*0.6/1024) "Mi"}' >"$STATE/memory"
  switch_off
  sized shop.yaml | kubectl apply -f - >/dev/null
  settled
  kubectl apply -f "$DIR/classes.yaml" >/dev/null # the stores were already running
}

settled() { local d; for d in store gate partners user; do quiet kubectl -n shop rollout status "deploy/$d" --timeout=3m; done; }

ship() { sized change.yaml | quiet kubectl apply -f -; }
shipped() { kubectl -n big-customer get pods -o name | grep -q .; }

rollback() {
  quiet kubectl -n big-customer delete deploy store --ignore-not-found
  quiet kubectl -n big-customer delete pod --all --grace-period=1
  quiet kubectl -n shop rollout status deploy/store --timeout=3m || true
  # Nobody has to wait for the backlog of a rehearsal.
  quiet kubectl -n shop delete pod -l 'app in (partners, gate)' --grace-period=1
  settled || true
}

# Rebuilds the evening before: no spare machines, and stores that started before there were priorities.
arm() {
  local c pod
  say "Turning back to the evening before the change" "把時間倒回改動的前一晚"
  switch_off
  [ -f "$STATE/defaults" ] || kubectl get priorityclass -o jsonpath='{range .items[?(@.globalDefault==true)]}{.metadata.name}{"\n"}{end}' >"$STATE/defaults"
  while read -r c; do quiet kubectl patch priorityclass "$c" -p '{"globalDefault":false}'; done <"$STATE/defaults"
  for pod in $(kubectl -n shop get pods -l app=store -o name); do
    quiet kubectl -n shop delete "$pod" --grace-period=1 --ignore-not-found
    quiet kubectl -n shop rollout status deploy/store --timeout=1m || true
  done
  while read -r c; do quiet kubectl patch priorityclass "$c" -p '{"globalDefault":true}'; done <"$STATE/defaults"
  rm "$STATE/defaults"
}

harder() { :; }
paging() { :; }
restored() {
  local n; n=$(kubectl -n shop logs deploy/partners --tail=1 2>/dev/null | awk '{print $NF}')
  [ "${n:-9999}" -lt 50 ] ||
    die "Not yet: the partners still have orders waiting (${n:-nobody is sending})." "還沒好：合作店家還有訂單送不進來（${n:-沒有人在送}）"
}
