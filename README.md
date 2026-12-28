# outage-replay

[繁體中文](README.zh-TW.md)

Real Kubernetes outages, replayed on your own computer, with you on call.

    ./oncall start

Four small machines come up, a shop opens, someone ships a change, and the shop goes down the way it went down for a real company. `kubectl` may not answer either. You bring the shop back, then you change something so it cannot happen again, and the tool ships the same change a second time to see if you were right.

| Case | What happened | Play it |
| --- | --- | --- |
| [OpenAI, December 11, 2024](https://status.openai.com/incidents/ctrsv3lwd797) | A monitoring tool drowned the control plane, and DNS went down with it | `./oncall start` |
| [Reddit, March 14, 2023](https://www.reddit.com/r/RedditEng/comments/11xx5o0/you_broke_reddit_the_piday_outage/) | An upgrade went fine, and every page stopped loading | `./oncall start reddit-2023` |

## Try it

You need Linux or WSL with 4 CPUs, 4 GB of free memory and about 4 GB of disk, and Docker, [kind](https://kind.sigs.k8s.io) and kubectl.

    git clone https://github.com/panyuti-ai/outage-replay && cd outage-replay
    ./oncall start     # or another case. A few minutes, then your pager goes off
    ./oncall status    # what customers see
    ./oncall shell     # work on it, your commands go into the report
    ./oncall hint      # one step closer, and it is counted
    ./oncall done      # checks that the shop is really back
    ./oncall prove     # ships the same change again
    ./oncall stop      # removes everything

If step 2 of the start fails, your system probably allows too few file watchers. `sudo sysctl fs.inotify.max_user_instances=512` raises [the limit](https://kind.sigs.k8s.io/docs/user/known-issues/) until the next restart.

Every shift leaves a report in `reports/`: how long customers were down, what you typed and when, and whether your fix held.

## Does it hold?

<details><summary>Spoiler: OpenAI, what held in the test runs</summary>

![Customer visits, second by second, for the same change shipped three times](docs/replay.svg)

The same change, shipped again and watched for two minutes, on a machine with 4 CPUs:

| What was changed first | Failed visits out of 120 | `kubectl` got no answer |
| --- | --- | --- |
| nothing | 95, 98, 76, 101, 62 | most of the time |
| DNS moved off the control plane machine | 0, 0, 0, 0 | most of the time |
| a small quota for the monitoring tool | 0, 0 | never |

A second computer, running WSL, gave the same picture with DNS moved: 0 of 120 visits failed, while `kubectl` got no answer 11 of 14 times.

The middle row is the interesting one. The control plane is just as dead, and no customer notices. Why that can still be the better choice is in [the answer](cases/openai-2024/answer/README.md).

</details>

<details><summary>Spoiler: Reddit, what held in the test runs</summary>

The same change, shipped again and watched for two minutes:

| What was changed first | Failed visits out of 120 | `kubectl` got no answer |
| --- | --- | --- |
| nothing | 119 | never |
| every machine tells every other machine | 119 | never |
| the network picks its machines by the new official label | 0 | never |
| the network picks them by a label of your own | 0 | never |

A second computer, running WSL, gave the same result with its own label: 0 of 120 visits failed, and `kubectl` always answered.

`kubectl` answered the whole time and showed nothing wrong, and that is what makes this one hard. Why the second row fails, and which of the last two also survives the next rename, is in [the answer](cases/reddit-2023/answer/README.md).

</details>

## What is different from the real one

OpenAI:

- The real fleet was huge and the control plane was normal. Here the load is normal and the control plane is tiny: one CPU, 1.8 GB. The chain of events is the same, the size is not.
- One cluster with one API server. OpenAI runs hundreds of clusters, and this hit most of the large ones.
- The shop looks up its address on every visit, so there is no 20-minute grace period from cached DNS.
- Taking the change back means one command. In the real one, engineers were locked out of those clusters and worked on three ways in at once.

Reddit:

- Only the one step of the upgrade that broke things is replayed, on a current Kubernetes version. The other steps are left out.
- There is one of everything that Reddit had several of, and the policy check says yes to every question. Reddit used Open Policy Agent.
- Reddit did not find the cause in time and restored the whole cluster from a backup, 314 minutes in all. Here you can find it.

## Also worth a look

- [sevzero](https://github.com/runbook-cloud/sevzero) has far more scenarios (176 on December 27, 2026) and also has one based on this outage. That one is about request throttling on a single node, by its own description, and the task tells you what to fix. Take it for breadth.
- [Kubelings](https://labs.iximiuz.com/courses/kubelings-dbd840c8/module-09/incident-reddit-piday) explains the Reddit outage well and asks questions about it, without a cluster.
- [SREGym](https://arxiv.org/abs/2605.07161) turns public postmortems into tests for AI agents.

[What this is for](docs/PRODUCT.md) · [How it works](docs/DESIGN.md) · [What it does to your computer](docs/SECURITY.md)
