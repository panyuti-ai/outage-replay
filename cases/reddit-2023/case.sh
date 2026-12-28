# shellcheck shell=bash
# What only this case needs. Read by ../../oncall.
CALICO=v3.31.0 CALICO_SHA256=1990b1cec14002790718bb960b1b8445eb7b896cd16c32e952309f35a9026981

prepare() {
  local n image file=$STATE/calico.yaml
  say "3/4 Connecting the machines with Calico, then opening the shop" "3/4 用 Calico 把機器連起來，再開店"
  curl -fsSL -o "$file" "https://raw.githubusercontent.com/projectcalico/calico/$CALICO/manifests/calico.yaml"
  echo "$CALICO_SHA256  $file" | sha256sum -c --quiet >&2
  # No tunnels between machines, and no extra controller to download.
  sed -i 's#quay.io/#docker.io/#; /CALICO_IPV4POOL_IPIP/{n;s/Always/Never/}' "$file"
  awk 'BEGIN{RS="\n---\n"; ORS=RS} !/\nkind: (Deployment|PodDisruptionBudget)\n/' "$file" >"$file.new" && mv "$file.new" "$file"
  for image in node cni; do
    quiet docker image inspect "calico/$image:$CALICO" || docker pull -q "calico/$image:$CALICO" >/dev/null
    load "calico/$image:$CALICO"
  done
  # Packets that no longer find a machine get lost right here, not in your home network.
  for n in $(nodes); do
    docker exec "$n" sh -ec 'ip link add lost type bridge; ip link set lost arp off up; ip route add default dev lost table 100
      ip rule add pref 100 lookup main suppress_prefixlength 0; ip rule add pref 101 to 10.244.0.0/16 lookup 100'
  done
  kubectl create -f "$file" >/dev/null
  quiet kubectl wait --for=condition=Established crd/bgppeers.crd.projectcalico.org crd/bgpconfigurations.crd.projectcalico.org --timeout=1m
  # Clusters from before Kubernetes 1.24 carry this second label.
  kubectl label node "$CP" node-role.kubernetes.io/master= >/dev/null
  kubectl annotate node "$CP" projectcalico.org/RouteReflectorClusterID=244.0.0.1 >/dev/null
  kubectl apply -f "$DIR/network.yaml" >/dev/null
  quiet kubectl -n kube-system rollout status ds/calico-node --timeout=3m
  quiet kubectl -n kube-system rollout status deploy/coredns --timeout=3m
  kubectl apply -f "$DIR/shop.yaml" >/dev/null
  quiet kubectl -n shop rollout status deploy/web --timeout=2m
  quiet kubectl -n shop rollout status deploy/user --timeout=2m
  guard
}

# Puts the policy check in place and waits until it answers.
guard() {
  local n
  kubectl apply -f "$DIR/policy.yaml" >/dev/null
  for n in $(seq 1 60); do
    [ "$n" -gt 3 ] && quiet kubectl -n shop create configmap probe --dry-run=server && return
    sleep 2
  done
  die "The policy check gets no answer. If you changed the network, look there first." "安檢程式沒有回應。你如果改過網路設定，先看那裡"
}

ship() { quiet bash "$DIR/change.sh"; }
shipped() { ! kubectl get node "$CP" --show-labels | grep -q 'node-role.kubernetes.io/master='; }
rollback() {
  quiet kubectl delete validatingwebhookconfiguration policy --ignore-not-found
  kubectl label node "$CP" node-role.kubernetes.io/master= --overwrite >/dev/null
  sleep 10
  guard
}

arm() { :; }
harder() { :; }
paging() { :; }
restored() {
  [ -n "$(kubectl get validatingwebhookconfiguration policy -o jsonpath='{.webhooks[0].clientConfig.caBundle}' 2>/dev/null)" ] ||
    die "Not yet: the policy check is still switched off. kubectl apply -f $DIR/policy.yaml puts it back." \
      "還沒好：安檢還關著。kubectl apply -f $DIR/policy.yaml 可以把它裝回去"
}
