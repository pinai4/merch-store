#!/usr/bin/env bash
# Deploys the whole system to the local Kind cluster; run it with
# `task kind:deploy`, which builds the images merch-store/*:dev and sets the
# variables checked below. README.md in this directory describes the result.
#
#   deploy.sh check   only checks that the cluster is running
#   deploy.sh         deploys
set -Eeuo pipefail

cd "$(dirname "$0")/../.."

: "${KIND:?}" "${KUBECTL:?}" "${HELM:?}" "${KIND_CLUSTER:?}" "${KUBECONFIG:?}"
namespace=merch-store
node="$KIND_CLUSTER-control-plane"

require_cluster() {
  if [ "$(docker inspect -f '{{.State.Running}}' "$node" 2>/dev/null)" != true ]; then
    echo "The Kind cluster $KIND_CLUSTER does not exist or is stopped. Run: task kind:up" >&2
    exit 1
  fi
  if ! "$KUBECTL" get --raw /readyz >/dev/null; then
    echo "The Kind cluster $KIND_CLUSTER does not answer. Run: task kind:up; if the kubeconfig is lost, see deploy/kind/README.md, \"kubectl\"." >&2
    exit 1
  fi
  # task kind:up creates the namespace only together with the cluster.
  if ! "$KUBECTL" get namespace "$namespace" >/dev/null; then
    echo "The Kind cluster $KIND_CLUSTER has no namespace $namespace. Recreate the cluster, which deletes its data: task kind:down, then task kind:up" >&2
    exit 1
  fi
}

# Prints the tag of an image: the start of its ID, which is a hash of its
# content. So an unchanged image keeps its tag, and its pods keep running.
image_tag() {
  local id
  id="$(docker image inspect -f '{{.Id}}' "merch-store/$1:dev")"
  id="${id#sha256:}"
  echo "${id:0:12}"
}

# Tags an image with its content tag and loads it, unless the node has it.
load_image() {
  local ref="merch-store/$1:$2"
  docker tag "merch-store/$1:dev" "$ref"
  if docker exec "$node" crictl inspecti -q "docker.io/$ref" >/dev/null 2>&1; then
    echo "$ref is already in the cluster."
    return
  fi
  "$KIND" load docker-image "$ref" --name "$KIND_CLUSTER"
}

# release NAME [HELM ARGUMENTS] installs or upgrades one component and waits
# until it is ready. The chart and the values are found as in
# deploy/helm/check.sh.
release() {
  local name=$1 chart=app args=()
  shift
  if [ -f "deploy/helm/$name/Chart.yaml" ]; then chart=$name; fi
  if [ -f "deploy/helm/values/$name/common.yaml" ]; then
    args+=(--values "deploy/helm/values/$name/common.yaml")
  fi
  args+=(--values "deploy/helm/values/$name/kind.yaml" "$@")
  echo "== $name"
  # The timeout includes the download of a public image on the first run.
  if ! "$HELM" upgrade --install "$name" "deploy/helm/$chart" \
    --namespace "$namespace" "${args[@]}" --wait --timeout 10m >/dev/null; then
    echo "The deployment of $name failed; the components after it were not deployed." >&2
    "$KUBECTL" -n "$namespace" get pods -l "app.kubernetes.io/name=$name" >&2 || true
    exit 1
  fi
}

# app NAME deploys a Go service, with its demo seed if it has one, or a web app
# from the image built from the working tree.
app() {
  local name=$1 tag args
  tag="$(image_tag "$name")"
  load_image "$name" "$tag"
  args=(--set-string "image.tag=$tag")
  if [ -d "services/$name/cmd/seed" ]; then
    tag="$(image_tag "$name-seed")"
    load_image "$name-seed" "$tag"
    args+=(--set-string "seed.image.tag=$tag")
  fi
  release "$name" "${args[@]}"
}

require_cluster
case "${1:-}" in
  "") ;;
  check) exit 0 ;;
  *)
    echo "usage: $0 [check]" >&2
    exit 2
    ;;
esac

"$KUBECTL" apply -f deploy/kind/secrets.yaml

# In the order of the dependencies: each component finds those it needs ready.
release postgres
release keycloak
app catalog
release envoy
app marketplace

"$KUBECTL" -n "$namespace" get pods
echo "The system is deployed: http://merch.localhost:8080"
