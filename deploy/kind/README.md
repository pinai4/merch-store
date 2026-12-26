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

## Secrets

[`secrets.yaml`](secrets.yaml) holds the dev Secrets of the cluster. The values are public and for local use only. The charts refer to the Secrets by name, so apply the file before installing a chart.

## Postgres

One instance with a database and a role per service and for Keycloak, from the chart [`deploy/helm/postgres`](../helm/postgres). To install it, from the repository root with `KUBECONFIG` set as in [kubectl](#kubectl):

```sh
.bin/kubectl apply -f deploy/kind/secrets.yaml
.bin/helm upgrade --install postgres deploy/helm/postgres --namespace merch-store \
  --values deploy/helm/values/postgres/kind.yaml --wait --timeout 5m
```

The data is in a volume of the cluster: it survives the deletion of the pod and an upgrade of the release, and is lost with `task kind:down`.

The init script in [`deploy/postgres/init/`](../postgres/init/), the same as in compose, runs only on the empty volume. After a change to it, for example the database of a new service, or to a password in `secrets.yaml`, recreate the cluster: `task kind:down`, then `task kind:up`. If the script fails before it has created every database, the pod does not become Ready, and a restart does not run the script again: fix the cause and recreate the cluster.

## Keycloak

One instance in the production mode, from the chart [`deploy/helm/keycloak`](../helm/keycloak). It keeps its data in the `keycloak` database, so install [Postgres](#postgres) first; then, with the same `KUBECONFIG`:

```sh
.bin/helm upgrade --install keycloak deploy/helm/keycloak --namespace merch-store \
  --values deploy/helm/values/keycloak/kind.yaml --wait --timeout 5m
```

On the first start it imports the realm and the dev users of [`deploy/keycloak/`](../keycloak/), the same as in compose; they are described in the [compose README](../compose/README.md#keycloak). The administrator of the admin console is in `secrets.yaml`. Users and signing keys are in the database, so they survive the deletion of the pod.

The import skips a realm that already exists. After a change to the realm, recreate the cluster: `task kind:down`, then `task kind:up`.

## Envoy

The gateway and the only entry point of the cluster, from the chart [`deploy/helm/envoy`](../helm/envoy). With the same `KUBECONFIG`:

```sh
.bin/helm upgrade --install envoy deploy/helm/envoy --namespace merch-store \
  --values deploy/helm/values/envoy/kind.yaml --wait --timeout 5m
```

It becomes Ready without its upstreams and answers 503 for one that is not installed. The release has to be named `envoy`: the DNS rewrite names its Service.

The configuration is [`deploy/envoy/envoy.yaml`](../envoy/envoy.yaml) and the descriptor set `shared/gen/descriptor/merch.binpb`, the same files as in compose. After a change to either, run the command again: it restarts the pod, and without a change the pod keeps running.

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
