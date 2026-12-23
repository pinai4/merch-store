# Local Kind cluster

A Kubernetes cluster in Docker that serves the same public URLs as the [compose stack](../compose/README.md) ([§11 Environments and deployment](../../docs/architecture/README.md#11-environments-and-deployment), ADR [0021](../../docs/architecture/adr/0021-cluster-deployment.md)).

## Prerequisites

The tools installed on the host are listed in [`docs/process/dependencies.md`](../../docs/process/dependencies.md#installed-by-hand). `task tools` checks them and installs kind, kubectl, Helm and kubeconform into `.bin/` at the versions pinned in [`.tool-versions`](../../.tool-versions).

## Tasks

From the repository root:

| Task | What it does |
|---|---|
| `task kind:up` | Creates the cluster and returns when its node is Ready. Does nothing when the cluster is running; starts it, with its data, when its node is stopped, for example after a restart of Docker. Fails with a message when host port 8080 is taken. If the setup fails halfway, the unfinished cluster is deleted. |
| `task kind:down` | Deletes the cluster **and all its data**. |

## What the cluster has

- One node; its image is pinned in [`cluster.yaml`](cluster.yaml).
- The namespace `merch-store` for all components.
- Host port 8080, on `127.0.0.1` only, mapped to the `NodePort` 30080, which is the port of the Envoy Service.
- A CoreDNS rewrite of `merch.localhost`, `api.merch.localhost` and `auth.merch.localhost` to `envoy.merch-store.svc.cluster.local`, so pods use the same URLs as the browser. [`up.sh`](up.sh) adds it when it creates the cluster.

A change to `cluster.yaml` or to the rewrite reaches an existing cluster only by recreating it: `task kind:down`, then `task kind:up`.

## Switching between compose and Kind

Both need host port 8080, so only one of them runs at a time.

```sh
task compose:down && task kind:up     # the data of compose is kept
task kind:down && task compose:up     # the data of the Kind cluster is lost
```

## kubectl

The credentials of the cluster are in the gitignored `deploy/kind/.kubeconfig`; `~/.kube/config` is neither read nor changed. From the repository root:

```sh
export KUBECONFIG="$PWD/deploy/kind/.kubeconfig"
.bin/kubectl get pods --all-namespaces
```

If the file is lost while the cluster exists, write it again:

```sh
.bin/kind export kubeconfig --name merch-store --kubeconfig deploy/kind/.kubeconfig
```
