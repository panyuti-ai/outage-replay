# Design

**Shrink the control plane instead of growing the fleet.** Nobody has thousands of machines at home. The real outage needed a big fleet asking a normal control plane. Here a normal load asks a control plane with 1 CPU and 1.8 GB. If a fast computer still survives, the tool takes away more CPU until it does not, and uses that size again for the proof.

**The change is ordinary.** One DaemonSet that collects all events every 5 seconds. Each of its three pods stands for 300 machines, and the cluster holds 60,000 events, as after a busy day. Events are the one common list that the API server never keeps in memory, so every answer is read from etcd again. An earlier version listed pods. The API server answers those from its cache, and it survived some of the runs.

**Users are measured from outside.** One visitor a second, each with a new name lookup and a new connection, who leaves after one second. That limit matters: under pressure DNS gets slow long before it stops, and a visitor who waits three seconds hides half of the outage. Results are read from the machine's disk, not through kubectl, because kubectl is one of the things that stops working.

**DNS stays where kubeadm puts it**, on the control plane machine. That is what turns a control plane problem into a customer problem.

**Guards are proven, not graded.** `prove` ships the same file again and counts failed visits for two minutes. Any idea that keeps 99% of them working passes.

**One bash script and one small Go program.** Everything you type during the outage is plain Docker, kubectl and Linux.

## Adding a case

A folder in `cases/` with `shop.yaml`, `change.yaml`, `story.md`, `hints.md` (one `##` per hint), `words.md` and `answer/`. It must break every time before it goes in.
