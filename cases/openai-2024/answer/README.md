# What happened, and one way out

Read this after you tried. The company's own write-up: https://status.openai.com/incidents/ctrsv3lwd797

## What happened

A new monitoring service went to every machine. Each copy asked the Kubernetes API server for a big list, again and again. The API servers drowned. DNS needed them, so services could no longer find each other. Old DNS answers were still cached, which hid the problem for about 20 minutes while the rollout went on. And because the control plane was down, engineers could not use it to take the change back.

## Bringing it back

1. `./oncall status` says visits fail at name lookup. The shop itself is fine.
2. `kubectl` gets no answer, so `kubectl delete` is not an option yet.
3. Stop the questions at the machines:

       for w in oncall-worker oncall-worker2 oncall-worker3; do
         docker exec $w iptables -I FORWARD -p tcp --dport 6443 -j DROP
       done

4. When `kubectl` answers again: `kubectl delete -f cases/openai-2024/change.yaml`
5. Take the block away: the same loop with `-D` instead of `-I`. Then `./oncall done`.

OpenAI did three things at once: made clusters smaller, blocked network access to the admin APIs, and scaled up the API servers. Step 3 is the second one.

## Making it hold

The shop never needed the API server. It needed DNS, and DNS lived on the machine that drowned:

    kubectl -n kube-system patch deployment coredns --patch-file cases/openai-2024/answer/dns.yaml

Then `./oncall prove`. The control plane still drowns, and no customer notices.

`limit.yaml` is the other way: the monitoring tool gets a small quota of its own, so the control plane never drowns at all. It looks better, until you read the file. It names the tool. Before the outage nobody knew that name. A quota stops the tools you thought of, a separate DNS also survives the ones you did not. Prove both, then decide what you would run, and say why in your report.

## What this does not fix

New services, moved pods and changed addresses still need the API server. With DNS safe, the shop runs on what it already knows. The real answer also needs slower rollouts and a way in when the front door is stuck, which is what OpenAI promised to build.
