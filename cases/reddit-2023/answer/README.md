# What happened, and one way out

Read this after you tried. The company's own write-up: https://www.reddit.com/r/RedditEng/comments/11xx5o0/you_broke_reddit_the_piday_outage/

## What happened

Years earlier, a team set up the pod network so that a few machines hand out the routes to all others (Calico route reflectors). They picked those machines by the label `node-role.kubernetes.io/master`. Nobody wrote it down. Kubernetes 1.24 retired that label, and [the upgrade removed it from existing machines](https://github.com/kubernetes/kubernetes/blob/master/CHANGELOG/CHANGELOG-1.24.md). The selector now matched nothing, every route went away, and pods on different machines could not reach each other.

It looked like something else. Changes to the cluster timed out, because the API server has to ask a policy webhook about each one and could not reach that pod either. Reddit took the webhook away, and the site was still down. Kubernetes has no way to downgrade, so they restored the cluster from a backup, with a procedure that had never been used in production. It took 314 minutes. The label was found afterwards.

## Bringing it back

1. `./oncall status`: visits fail at name lookup. `kubectl` answers and everything is green.
2. A web pod answers on its own machine and from nowhere else. `ip route` on a worker has no line for any other machine's pods.
3. `kubectl get bgppeers -o yaml` wants machines with `node-role.kubernetes.io/master`. `kubectl get nodes --show-labels` has none.
4. Changing anything takes ten seconds and fails, so the check goes first:

       kubectl delete validatingwebhookconfiguration policy
       kubectl label node oncall-control-plane node-role.kubernetes.io/master=

5. Visits work again within seconds. Put the check back: `kubectl apply -f cases/reddit-2023/policy.yaml`. Then `./oncall done`.

## Making it hold

`node-role.kubernetes.io/...` belongs to Kubernetes, and Kubernetes may take it away. Use a label that is yours:

    kubectl label node oncall-control-plane route-reflector=
    kubectl apply -f cases/reddit-2023/answer/network.yaml

Then `./oncall prove`. The label goes away again, and nobody notices.

Pointing the selector at `node-role.kubernetes.io/control-plane` also passes. It is less typing, and it is the same bet on a label that somebody else owns.

Letting every machine tell every other one (`nodeToNodeMeshEnabled: true`) looks like the way to need no label at all, and it fails. Calico leaves a machine that is marked as a route reflector out of that arrangement, and DNS happens to live on it. The workers reach each other again, and customers still cannot look up the shop.

## What this does not fix

- The check still says no when it cannot be reached. That is safe on a normal day and locks you out on a day like this one. Reddit moved most of its webhooks to letting changes through when they get no answer. Would you? Say why in your report.
- One route reflector is one machine that everything depends on. Real clusters run several.
- Nothing here told you that the network depended on a label. A search for `node-role.kubernetes.io/master` in every object before the upgrade would have.
