# shellcheck shell=bash
# What only this case needs. Read by ../../oncall.
MEMORY=(--memory 1800m --memory-swap 1800m)

# A real fleet grows until its control plane is too small. Here the control plane shrinks instead.
shrink() { docker update --cpus "$1" "${MEMORY[@]}" "$CP" >/dev/null; echo "$1" >"$STATE/cpus"; }

prepare() {
  docker update "${MEMORY[@]}" "$CP" >/dev/null
  say "3/4 Opening the shop, with the events of a busy day" "3/4 開店，並留下忙了一天的 60000 筆事件紀錄"
  kubectl apply -f "$DIR/shop.yaml" >/dev/null
  quiet kubectl -n batch wait --for=condition=complete job/fill --timeout=5m
  quiet kubectl -n shop rollout status deploy/user --timeout=2m
  shrink 1
}

ship() { kubectl apply -f "$DIR/change.yaml" >/dev/null; }
shipped() { local n; for n in $(workers); do [ -z "$(docker exec "$n" crictl ps -q --label io.kubernetes.pod.namespace=telemetry)" ] || return 0; done; return 1; }

block() { local n; for n in $(workers); do docker exec "$n" iptables -I FORWARD -p tcp --dport 6443 -m comment --comment oncall -j DROP; done; }
unblock() { local n; for n in $(workers); do while quiet docker exec "$n" iptables -D FORWARD -p tcp --dport 6443 -m comment --comment oncall -j DROP; do :; done; done; }

# Takes the change back even while the API server is drowning, and lifts the block only once it is really gone.
rollback() {
  local n; block
  docker update --cpus "$(docker info --format '{{.NCPU}}')" "$CP" >/dev/null
  # Without this, kubelet waits up to five minutes before it restarts what kept crashing.
  quiet timeout 30 docker exec "$CP" systemctl restart kubelet || true
  for n in $(seq 1 150); do
    if api 5 && quiet timeout 30 kubectl delete -f "$DIR/change.yaml" --ignore-not-found --wait=false; then
      quiet timeout 10 kubectl -n telemetry delete pod --all --wait=false || true
      if ! shipped; then unblock; return; fi
    fi
    sleep 2
  done
  die "The change could not be taken back. ./oncall stop starts over." "改動收不回來，用 ./oncall stop 重來"
}

arm() { shrink "$(cat "$STATE/cpus")"; }
harder() { case $1 in 20) shrink 0.7 ;; 40) shrink 0.4 ;; esac; }
# The pager waits until kubectl is out as well.
paging() { ! api 5 || [ "$1" -gt 15 ]; }
restored() { :; }
