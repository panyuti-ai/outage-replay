# What happened, and one way out

Read this after you tried. The company's own write-up: https://grafana.com/blog/how-a-production-outage-was-caused-using-kubernetes-pod-priorities/

## What happened

Grafana's ingesters, the programs that take in customer data, are large, and there was rarely a free place for one more. So on Thursday the team gave the cluster four priority classes. The idea was good: during an upgrade an ingester may push a small program aside. `medium` became the default for everything that does not say otherwise. The ingesters that were already running kept no priority at all, because a pod gets its number once, when it is created. Their config was going to say `high` later.

On Friday someone opened a new cluster for a big customer, without a class, so it got `medium`. There was no room, and `medium` beats no priority at all. The new ingesters pushed production ingesters out. Each one that was pushed out came back as a new pod, now with `medium` as well, and pushed out the next one. In the end all of them were gone.

More machines fixed that. Then the proxies in front ran out of memory, with more than ten times the usual traffic. Grafana believes that customers' servers were retrying too hard. In all it took 26 minutes, and no data was lost.

## Bringing it back

1. `./oncall status`: visits fail with no answer, `kubectl` works. `kubectl get pods -A | grep store`: one of ours runs, two are `Pending`, and both of the new customer's run.
2. `kubectl -n shop get events | grep -i preempt` says `Preempted`. All three of ours were pushed out, also the one that runs again.
3. Make room. Like Grafana:

       docker start oncall-worker4 oncall-worker5

   Or let the new customer wait: `kubectl -n big-customer scale deploy store --replicas=0`.
4. The stores are back and the shop closes again: `gate` is `OOMKilled`. The partners send everything they kept. Give it room for that:

       kubectl -n shop set resources deploy/gate --limits=memory=1Gi

   512Mi was too little on a fast computer: one of the two gates kept dying until the backlog was gone. More gates also work: `kubectl -n shop scale deploy gate --replicas=6`.
5. `./oncall done`.

## Making it hold

Say who matters. That is what the class was made for:

    kubectl -n shop patch deployment store --patch-file cases/grafana-2019/answer/priority.yaml
    kubectl -n shop rollout status deployment store

The new stores push the old ones out one at a time, and customers do not notice. They can also push out a store of the big customer, for about a minute. Do the same with `-n big-customer` afterwards, and nobody can push the other. Then `./oncall prove`: the big customer's stores wait, ours stay.

The other end works too: `medium` should not be the default as long as anything important runs without a class.

    kubectl patch priorityclass medium -p '{"globalDefault":false}'

A third way is to let `medium` wait for room instead of pushing (`preemptionPolicy: Never`). It holds too. That field cannot be edited, so the class has to be deleted and made again.

What they cost: naming the stores protects the stores and nothing else. Taking the default away protects everything that is already running, and the priorities then do nothing until people write them down. With `Never`, a program with `medium` can no longer push a `low` one aside either.

Grafana names the first two in its report, and says that it is fixed.

A PodDisruptionBudget looks like the right tool, and it fails. It protects against planned moves such as `kubectl drain`. The scheduler tries to respect it when it pushes pods out, and goes ahead when there is no other way.

## What this does not fix

- The big customer still has no place. Somebody has to buy machines before opening stores, and nothing here says so before it is too late.
- The gate still falls over the next time a backlog comes in, unless you left it more memory. Which other outage could cause one?
- Everything without a class now loses against everything with one. The next team that forgets its class is in the same spot.
