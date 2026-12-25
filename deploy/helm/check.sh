#!/usr/bin/env bash
# Checks the charts; run it with `task helm:check`, which sets the variables
# checked below.
#
# Every values/<component>/<environment>.yaml is one check, together with the
# common.yaml next to it, if there is one: helm lint, then the rendered
# manifests go through kubeconform. The chart is <component>/ when it exists,
# otherwise the generic one, app/. So a new component or environment is checked
# without a change here.
#
# kubeconform is strict, so an unknown field fails. It also rejects a rendered
# Secret: charts only refer to Secrets by name (ADR 0021).
set -euo pipefail
shopt -s nullglob

cd "$(dirname "$0")"

: "${HELM:?}" "${KUBECONFORM:?}" "${KUBERNETES_VERSION:?}"

failed=0
used=" "

check() {
  local component=$1 chart=$2
  shift 2
  "$HELM" lint --strict --quiet "$chart" "$@" || return 1
  "$HELM" template "$component" "$chart" --namespace merch-store "$@" |
    "$KUBECONFORM" -strict -summary -reject Secret -kubernetes-version "$KUBERNETES_VERSION"
}

for file in values/*/*.yaml; do
  environment=$(basename "$file" .yaml)
  if [ "$environment" = common ]; then continue; fi
  dir=$(dirname "$file")
  component=$(basename "$dir")
  chart=app
  if [ -f "$component/Chart.yaml" ]; then chart=$component; fi
  used+="$chart "
  args=()
  if [ -f "$dir/common.yaml" ]; then args+=(--values "$dir/common.yaml"); fi
  args+=(--values "$file")
  echo "== $component, $environment (chart $chart)"
  check "$component" "$chart" "${args[@]}" || failed=1
done

# A chart without values would otherwise pass unchecked.
for file in */Chart.yaml; do
  chart=$(dirname "$file")
  if [[ $used != *" $chart "* ]]; then
    echo "The chart $chart has no values in values/, so it was not checked." >&2
    failed=1
  fi
done

exit "$failed"
