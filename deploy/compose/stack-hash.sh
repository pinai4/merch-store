#!/usr/bin/env bash
# Tracks whether the databases of the local stack match the files they were
# created from: the realm in deploy/keycloak/, which Keycloak imports only into
# an empty database, and the init scripts in deploy/compose/postgres/init/,
# which Postgres runs only on an empty volume. Neither is applied again to
# existing data, so a change to either needs `task compose:reset` (README.md,
# "Data and compose:reset").
#
# The hashes are kept in deploy/compose/.stack-hash (gitignored), one line per
# directory:
#   realm <sha256 of deploy/keycloak/>
#   init <sha256 of deploy/compose/postgres/init/>
#
# Usage, from deploy/compose/Taskfile.yml:
#   stack-hash.sh write        both lines; when the Postgres volume is created
#   stack-hash.sh write-realm  the realm line only; after compose:keycloak:export,
#                              which makes the files match the database
#   stack-hash.sh check        a warning for every directory that changed or has
#                              no recorded hash; always exits 0
set -Eeuo pipefail

cd "$(dirname "$0")/../.."

state=deploy/compose/.stack-hash
dirs=(realm:deploy/keycloak init:deploy/compose/postgres/init)

# sha256sum on Linux, shasum on macOS.
if command -v sha256sum >/dev/null; then sha=(sha256sum); else sha=(shasum -a 256); fi

# Hash of the names and the contents of the files in a directory.
dir_hash() {
  (cd "$1" && find . -type f -print0 | LC_ALL=C sort -z | xargs -0 "${sha[@]}") | "${sha[@]}" | cut -d' ' -f1
}

recorded() {
  if [ -f "$state" ]; then
    awk -v k="$1" '$1 == k { print $2 }' "$state"
  fi
}

write() {
  local only="${1:-}" lines=() entry key dir hash
  for entry in "${dirs[@]}"; do
    key="${entry%%:*}" dir="${entry#*:}"
    if [ -z "$only" ] || [ "$only" = "$key" ]; then
      hash="$(dir_hash "$dir")"
    else
      hash="$(recorded "$key")"
    fi
    if [ -n "$hash" ]; then
      lines+=("$key $hash")
    fi
  done
  printf '%s\n' "${lines[@]}" >"$state"
}

check() {
  local entry key dir want
  for entry in "${dirs[@]}"; do
    key="${entry%%:*}" dir="${entry#*:}"
    want="$(recorded "$key")"
    if [ -z "$want" ]; then
      echo "WARNING: unknown whether the databases match $dir/: no hash in $state." >&2
    elif [ "$want" != "$(dir_hash "$dir")" ]; then
      echo "WARNING: $dir/ changed since the databases were created." >&2
    else
      continue
    fi
    echo "  The data keeps the old state. To apply the files, run: task compose:reset" >&2
    echo "  It deletes all local data; export your own realm changes first: task compose:keycloak:export" >&2
  done
}

case "${1:-}" in
  write) write ;;
  write-realm) write realm ;;
  check) check ;;
  *)
    echo "usage: $0 write|write-realm|check" >&2
    exit 2
    ;;
esac
