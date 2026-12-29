# Design

## OpenAI, December 2024

**Shrink the control plane instead of growing the fleet.** Nobody has thousands of machines at home. The real outage needed a big fleet asking a normal control plane. Here a normal load asks a control plane with 1 CPU and 1.8 GB. If a fast computer still survives, the tool takes away more CPU until it does not, and uses that size again for the proof.

**The change is ordinary.** One DaemonSet that collects all events every 5 seconds. Each of its three pods stands for 300 machines, and the cluster holds 60,000 events, as after a busy day. Events are the one common list that the API server never keeps in memory, so every answer is read from etcd again. An earlier version listed pods. The API server answers those from its cache, and it survived some of the runs.

**DNS stays where kubeadm puts it**, on the control plane machine. That is what turns a control plane problem into a customer problem.

## Reddit, March 2023

**The network is the real thing.** Calico with BGP route reflectors, picked by the label that Reddit's were picked by. Take the label away and the routes are gone within seconds. Nothing is faked to make that happen.

**Only one step of the upgrade is replayed.** `kubeadm upgrade` to 1.24 removes the label from existing machines, and `change.sh` does the same. A real upgrade would add minutes and a large download, and nobody could take it back for the next try.

**Lost packets get lost here.** A machine without a route hands the packet to its default gateway, which would be your home router. Each machine has a dead end for pod addresses instead, so nothing leaves the computer and every lost call times out the same way.

**The policy check fails closed, like Reddit's did.** It allows everything it is asked about. What matters is that it has to be asked, over the network that just broke.

## Grafana, July 2019

**Nobody deletes anything.** The scheduler of Kubernetes pushes the stores out on its own. The change only opens two stores for somebody else.

**A store asks for 60% of a machine,** measured on your computer when the shift starts, so one fits and two do not. It only asks. It uses a few megabytes.

**The second half comes from the first.** Partners keep what they could not send and push with up to 80 batches at once when they are behind, as Prometheus does. The gate unpacks each batch in memory. That is fine on a normal day and too much for 96 MB after an outage.

**The evening before has to be rebuilt for the proof.** A store that was pushed out comes back with a priority, so the same change could never hurt twice. `prove` restarts the stores while no class is the default, and then puts your classes back.

## All


**Users are measured from outside.** One visitor a second, each with a new name lookup and a new connection, who leaves after one second. That limit matters: under pressure DNS gets slow long before it stops, and a visitor who waits three seconds hides half of the outage. Results are read from the machine's disk, not through kubectl, because kubectl is one of the things that stops working.

**Guards are proven, not graded.** `prove` ships the same change again and counts failed visits for two minutes. Any idea that keeps 99% of them working passes.

**One bash script and one small Go program.** Everything you type during the outage is plain Docker, kubectl and Linux.

## Adding a case

A folder in `cases/` with `case.sh` (how to prepare, ship and take back the change), `kind.yaml`, `story.md`, `hints.md` (one `##` per hint), `words.md` and `answer/`. It must break every time before it goes in.
