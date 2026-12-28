## Hint 1
`kubectl get nodes` and `kubectl get pods -A` look perfect. So ask a different question: can the machines still talk to each other's pods?
`kubectl -n shop get pods -o wide` shows where the shop runs. Log in with `node oncall-worker` and try `curl -m 2 http://<IP of a web pod>:8080`, then do the same on the machine where that pod lives.

## Hint 2
A pod answers on its own machine and nowhere else. Every machine needs a signpost (a route) for the pods of every other machine: `ip route` on a machine shows them, and there are none.
Calico puts those signposts up. It hands them around with BGP, the protocol that internet providers use. Who is it supposed to get them from? `kubectl get bgppeers -o yaml`

## Hint 3
`peerSelector` says which machines hand out the routes: the ones with a certain label. `kubectl get nodes --show-labels` shows that no machine has it.
Kubernetes 1.24 renamed that label. The upgrade took the old one away, and the network was built on it.

## Hint 4
You want to change something and `kubectl` waits ten seconds, then says `failed calling webhook "policy.shop.example"`.
The API server has to ask a policy program about every change. That program is a pod on another machine, and the API server cannot reach it either. So nothing can be repaired because everything is broken.
Webhook settings themselves are never sent to a webhook: `kubectl get validatingwebhookconfiguration`

## Hint 5
Switch the check off, repair the network, switch the check on again. In that order.
Then the second half: the next upgrade takes the label away again. Which label could the network use that no upgrade will touch?
