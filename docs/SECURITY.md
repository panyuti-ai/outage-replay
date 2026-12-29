# Security

- Everything runs in four Docker containers made by kind, six in the Grafana case. Like every kind node they are privileged, so run this on your own computer and not on a shared server.
- Your own kubeconfig is never read or changed. The tool keeps its own in `.oncall/`.
- What you type inside `./oncall shell` is written to `reports/`. Do not type passwords there. Reports are ignored by git.
- It never changes system settings. If it prints a `sudo sysctl` command, running it is up to you.
- Nothing is sent anywhere. The images come from Docker Hub: `golang`, `kindest/node` and, for the Reddit case, `calico/node` and `calico/cni`. That case also downloads Calico's install file from GitHub and checks it against a fixed checksum.
- `./oncall stop` removes the cluster and `.oncall/`.
