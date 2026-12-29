#!/usr/bin/env bash
# Installs Task on a CI runner from its release binary, at the version pinned in
# .tool-versions, and adds it to the PATH of the next steps of the job
# (.github/workflows/ci.yml, .github/workflows/e2e.yml).
#
# The archive is compared with the SHA-256 published in the same release; when
# they differ, the script fails and installs nothing. It does not use
# `task tools:download`, which does the same for the other tools, because that
# needs Task itself.
#
# Run from the repository root. Needs curl; reads RUNNER_TEMP and GITHUB_PATH,
# which GitHub Actions sets. Supports only Linux on x86-64, the platform of the
# runners.
set -euo pipefail

: "${RUNNER_TEMP:?is not set}" "${GITHUB_PATH:?is not set}"

platform="$(uname -s)/$(uname -m)"
if [[ $platform != Linux/x86_64 ]]; then
  echo "task: $platform is not supported, only Linux/x86_64" >&2
  exit 1
fi

version="$(awk '$1 == "task" { print $2 }' .tool-versions)"
if [[ -z $version ]]; then
  echo "task: no version in .tool-versions" >&2
  exit 1
fi

file=task_linux_amd64.tar.gz
url="https://github.com/go-task/task/releases/download/v$version"
bin="$RUNNER_TEMP/task-bin"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# --retry alone does not cover a connection that breaks during the download.
# --max-time limits each attempt, so a stalled one is retried too.
download=(curl -sSfL --retry 3 --retry-all-errors --connect-timeout 10 --max-time 60)
"${download[@]}" -o "$tmp/$file" "$url/$file"
"${download[@]}" -o "$tmp/checksums" "$url/task_checksums.txt"

want="$(awk -v file="$file" '$2 == file { print $1; exit }' "$tmp/checksums")"
have="$(sha256sum "$tmp/$file" | awk '{ print $1 }')"
if [[ -z $want || $have != "$want" ]]; then
  echo "task: the SHA-256 of $file is $have, the published one is '$want'" >&2
  exit 1
fi

tar -xzf "$tmp/$file" -C "$tmp" task
mkdir -p "$bin"
install -m 755 "$tmp/task" "$bin/task"
"$bin/task" --version
echo "$bin" >> "$GITHUB_PATH"
