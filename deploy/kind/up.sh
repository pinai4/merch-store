#!/usr/bin/env bash
# Creates the local Kind cluster; run it with `task kind:up`, which sets the
# variables checked below. README.md in this directory describes the result.
#
# An existing cluster is not changed, only started when its node is stopped.
# So a cluster that could not be set up completely is deleted: the next run
# would take it for a finished one.
set -Eeuo pipefail

cd "$(dirname "$0")"

: "${KIND:?}" "${KUBECTL:?}" "${KIND_CLUSTER:?}" "${KUBECONFIG:?}"
namespace=merch-store
node="$KIND_CLUSTER-control-plane"

# curl exits with 7 when nothing accepts the connection; every other result
# means that something listens on the port.
require_free_port() {
  local rc=0
  curl -s -o /dev/null --noproxy '*' --max-time 2 http://127.0.0.1:8080/ || rc=$?
  if [ "$rc" -ne 7 ]; then
    echo "Host port 8080 is taken, and the Kind cluster needs it. If the compose stack is running, stop it (its data is kept): task compose:down" >&2
    exit 1
  fi
}

# Right after a start the API server is not reachable yet, and then it still
# reports the node status from before the stop, so wait for the API first.
wait_for_node() {
  local i
  for ((i = 0; i < 60; i++)); do
    if "$KUBECTL" get --raw /readyz >/dev/null 2>&1; then
      "$KUBECTL" wait --for=condition=Ready "node/$node" --timeout=120s
      return
    fi
    sleep 2
  done
  echo "The Kubernetes API of the cluster $KIND_CLUSTER did not become ready." >&2
  return 1
}

# Inside a pod *.localhost does not lead to Envoy. The rewrite sends the public
# hosts to its Service, so pods use the same URLs as the browser (ADR 0021).
# The Service does not have to exist yet.
rewrite_public_hosts() {
  local rules="" host
  for host in merch.localhost api.merch.localhost auth.merch.localhost; do
    rules+="    rewrite name exact $host envoy.$namespace.svc.cluster.local"$'\n'
  done
  "$KUBECTL" -n kube-system get configmap coredns -o json |
    jq --arg rules "$rules" '
      if (.data.Corefile | contains(".:53 {\n"))
      then .data.Corefile |= sub("\\.:53 \\{\n"; ".:53 {\n" + $rules)
      else error("the Corefile of CoreDNS has no .:53 block") end' |
    "$KUBECTL" replace -f -
  "$KUBECTL" -n kube-system rollout restart deployment/coredns
  "$KUBECTL" -n kube-system rollout status deployment/coredns --timeout=120s
}

clusters="$("$KIND" get clusters --quiet)"
if grep -qxF "$KIND_CLUSTER" <<<"$clusters"; then
  if [ "$(docker inspect -f '{{.State.Running}}' "$node")" = true ]; then
    # A start that was interrupted leaves a running node that is not Ready.
    wait_for_node
    echo "The Kind cluster $KIND_CLUSTER is already running."
    exit 0
  fi
  require_free_port
  echo "Starting the stopped Kind cluster $KIND_CLUSTER."
  docker start "$node" >/dev/null
  wait_for_node
  exit 0
fi

require_free_port

complete=false
cleanup() {
  if [ "$complete" = false ]; then
    echo "The Kind cluster was not set up completely, deleting it." >&2
    "$KIND" delete cluster --name "$KIND_CLUSTER" || true
  fi
}
trap cleanup EXIT

"$KIND" create cluster --name "$KIND_CLUSTER" --config cluster.yaml --wait 120s
# kind only warns when the node is not Ready in time.
wait_for_node
"$KUBECTL" create namespace "$namespace"
rewrite_public_hosts
complete=true
echo "The Kind cluster $KIND_CLUSTER is ready."
