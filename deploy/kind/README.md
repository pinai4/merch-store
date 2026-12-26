# Local Kind cluster

A Kubernetes cluster in Docker that serves the same public URLs as the [compose stack](../compose/README.md) ([§11 Environments and deployment](../../docs/architecture/README.md#11-environments-and-deployment), ADR [0021](../../docs/architecture/adr/0021-cluster-deployment.md)).

## Prerequisites

The tools installed on the host are listed in [`docs/process/dependencies.md`](../../docs/process/dependencies.md#installed-by-hand). `task tools` checks them and installs kind, kubectl, Helm and kubeconform into `.bin/` at the versions pinned in [`.tool-versions`](../../.tool-versions).

## First start

From the repository root, with the compose stack stopped (`task compose:down`):

```sh
task tools         # once, and after a version changes in .tool-versions
task kind:up       # create the cluster
task kind:deploy   # build the images and deploy everything
```

Then open `http://merch.localhost:8080` and log in as `customer` with the password `customer`; the other users are in the [compose README](../compose/README.md#dev-users). The first deployment also downloads the public images. The local configuration of compose and of the services (`.env`) is not used.

## Tasks

From the repository root:

| Task | What it does |
|---|---|
| `task kind:up` | Creates the cluster and returns when its node is Ready. Does nothing when the cluster is running; starts it, with its data, when its node is stopped, for example after a restart of Docker. Fails with a message when host port 8080 is taken. If the setup fails halfway, the unfinished cluster is deleted. |
| `task kind:deploy` | Builds the images from the working tree and installs or upgrades every component. Run it again after any change; see [Deployment](#deployment). |
| `task kind:down` | Deletes the cluster **and all its data**. |

## What the cluster has

- One node; its image is pinned in [`cluster.yaml`](cluster.yaml).
- The namespace `merch-store` for all components.
- Host port 8080, on `127.0.0.1` only, mapped to the `NodePort` 30080, which is the port of the Envoy Service.
- A CoreDNS rewrite of `merch.localhost`, `api.merch.localhost` and `auth.merch.localhost` to `envoy.merch-store.svc.cluster.local`, so pods use the same URLs as the browser. [`up.sh`](up.sh) adds it when it creates the cluster.

A change to `cluster.yaml` or to the rewrite reaches an existing cluster only by recreating it: `task kind:down`, then `task kind:up`.

## Deployment

[`deploy.sh`](deploy.sh), run by `task kind:deploy`, applies [`secrets.yaml`](secrets.yaml) and then installs one Helm release per component, each after the ones it needs: `postgres`, `keycloak`, `catalog` with its demo products, `envoy`, `marketplace`. It waits until a component is ready before the next one, and stops at the first that fails.

An image built from the working tree gets a tag made from its content. So a pod restarts only when its image or its configuration changed, and a deployment without changes restarts nothing. The demo seed is a Job that runs on every deployment; its new pod, which ends as `Completed`, is not a restart. After the build cache of Docker is cleared, a rebuilt image gets a new tag even without a change, and its pod restarts once.

What a change needs:

| Change | How to apply it |
|---|---|
| Code, `deploy/envoy/envoy.yaml`, the descriptor set, a chart or its values | `task kind:deploy` |
| A value in `secrets.yaml` of `catalog` or `marketplace` | `task kind:deploy`, then [restart the component](#restarting-a-component): the charts restart pods only when a ConfigMap changes |
| The realm or the dev users in [`deploy/keycloak/`](../keycloak/), the init script in [`deploy/postgres/init/`](../postgres/init/), a password of `postgres` or `keycloak` in `secrets.yaml` | Recreate the cluster: `task kind:down`, `task kind:up`, `task kind:deploy`. They are used only when the storage is empty |
| `cluster.yaml` or the DNS rewrite in `up.sh` | Recreate the cluster in the same way |

If the init script of Postgres fails before it has created every database, the pod does not become Ready, and a restart does not run the script again: fix the cause and recreate the cluster.

### What survives

The databases are in a volume of the cluster: the products, the Keycloak users and signing keys. They survive `task kind:deploy`, the deletion of a pod and a stop of the cluster, and are lost with `task kind:down`. The seed adds the demo products that are missing and does not change existing rows.

### Secrets

`secrets.yaml` holds the dev Secrets of the cluster, one per component. The values are public and for local use only. The charts refer to the Secrets by name.

### Old images

Every changed image adds a tag to Docker on the host and to the node. `task kind:down` removes those of the node. To remove the ones on the host, except the latest build:

```sh
docker image ls 'merch-store/*' --format '{{.Repository}}:{{.Tag}}' | grep -v ':dev$' | xargs -r docker image rm
```

## Switching between compose and Kind

Both need host port 8080, so only one of them runs at a time.

```sh
task compose:down && task kind:up && task kind:deploy   # the data of compose is kept
task kind:down && task compose:up                       # the data of the Kind cluster is lost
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

### Logs

```sh
.bin/kubectl -n merch-store logs deployment/catalog --follow   # also keycloak, envoy, marketplace
.bin/kubectl -n merch-store logs statefulset/postgres
.bin/kubectl -n merch-store logs job/catalog-seed              # the last run of the seed
.bin/kubectl -n merch-store logs deployment/catalog --previous # the container before a restart
.bin/kubectl -n merch-store describe pod -l app.kubernetes.io/name=catalog   # why a pod does not start
```

### Restarting a component

```sh
.bin/kubectl -n merch-store rollout restart deployment/marketplace
.bin/kubectl -n merch-store rollout status deployment/marketplace
```
