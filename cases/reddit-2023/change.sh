#!/usr/bin/env bash
# The step of "kubeadm upgrade" to Kubernetes 1.24 that mattered: the old label goes away.
kubectl label node -l node-role.kubernetes.io/control-plane node-role.kubernetes.io/master-
