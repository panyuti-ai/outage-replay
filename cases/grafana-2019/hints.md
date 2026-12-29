## Hint 1
Customers do reach the shop, and it says no. An order needs 2 of our 3 stores. How many are there?
`kubectl get pods -A -o wide | grep store` shows ours and the new customer's.

## Hint 2
`Pending` means that no machine has room. A store asks for 60% of a machine, so each machine fits one.
Ours were running this morning. `kubectl -n shop get events --sort-by=.lastTimestamp | grep -i preempt` shows how they lost their place.

## Hint 3
Kubernetes may stop a running pod to make room for a more important one. It compares one number:
`kubectl get pods -A -o custom-columns=NAME:.metadata.name,NAMESPACE:.metadata.namespace,PRIORITY:.spec.priority | grep store`
Nobody wrote a number into any store. `kubectl get priorityclass` shows where it comes from, and since when. A pod gets its number once, on the day it starts.

## Hint 4
Five stores want a place and three machines are on. Either the new customer waits (`kubectl -n big-customer scale deploy store --replicas=0`) or there are more machines (`docker start oncall-worker4 oncall-worker5`).
Grafana bought machines. Both work, and only one of them keeps the new customer.

## Hint 5
All three stores are back and the shop is still closed? Then look at the program in front of them: `kubectl -n shop get pods` and `kubectl -n shop describe pod -l app=gate`.
The partners kept every order that failed, and now they send all of it at once (`kubectl -n shop logs deploy/partners --tail=3`). The gate holds each batch in memory while it works on it. How much memory may it use?

## Hint 6
For the second half, ask who should win when there is only one place left: our stores, or whatever arrives without a number?
There is more than one place to change. Find one, then run `./oncall prove`. It rebuilds the evening before, switches the spare machines off again, and opens the big customer's stores once more.
