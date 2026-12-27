## Hint 1
Run ./oncall status a few times. Where do visits fail: finding the shop's address, or reaching the shop?
Then try kubectl get pods. Two things are broken, and one of them causes the other.

## Hint 2
kubectl talks to the API server, and it is too busy to answer. Someone is asking it too much.
kubectl cannot help you here, but the machines still can: node oncall-worker, then crictl ps.

## Hint 3
You have to stop the questions without using kubectl. All of them go to port 6443 on the control plane.
On each worker, iptables can drop what pods send there (the FORWARD chain).

## Hint 4
Once the pods are blocked, kubectl comes back. That can take under a minute, or three to five after a long
outage, and it may drop out once more: Kubernetes waits longer each time before it restarts something that keeps crashing.
Then delete what was shipped today.
Last, remove every block you added, or healthy programs stay cut off.

## Hint 5
To stop it from happening again, ask why customers noticed at all. The shop never needed the API server.
Something the shop does need was living on the same machine: kubectl -n kube-system get pods -o wide
