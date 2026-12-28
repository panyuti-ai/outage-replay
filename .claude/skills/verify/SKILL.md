---
name: verify
description: Checks outage-replay end to end. Use after any change to oncall, cmd/ or cases/, before saying it works.
---

1. `gofmt -l cmd && go vet ./... && go test ./...` prints no file names and no failures.
2. `bash -n oncall && shellcheck oncall test/*.sh cases/*/*.sh` is clean.
3. `test/e2e.sh <case>` ends with a report, for every folder in `cases/`. It plays outage, rescue, relapse and guard on a real cluster, about ten minutes each.
4. Read that report: users went down, came back, "try 1" has failed visits and "try 2" has none.
5. `docker ps -a | grep oncall` is empty afterwards.

If the outage does not happen in step 3, that is a bug in the case, not bad luck.
