#!/bin/sh
# Starts Redis with redis.conf and one Redis user per service
# (docs/architecture/README.md §6, ADR 0024). Arguments are passed on to
# redis-server, after the file, so they override its settings.
#
# Redis does not read environment variables in its configuration, so the users
# are written to an ACL file from <NAME>_REDIS_PASSWORD on every start. A changed
# password or permission therefore applies after a restart and does not touch
# the data. The file holds SHA-256 hashes, which also allows any character in a
# password.
#
# The modules bundled with the image (JSON, search and others) are not loaded:
# its entrypoint adds them only when the command is redis-server itself. The
# integration tests run without them too (platform/testcontainers/redistest).
#
# Runs as the user redis of the image, and writes only to /tmp and /data.
#
# To add a service, add a service_user line below and <NAME>_REDIS_PASSWORD to
# compose.yaml and .env.example in deploy/compose/.
set -eu

acl_file=/tmp/users.acl

hash() {
  printf '%s' "$1" | sha256sum | cut -d' ' -f1
}

# service_user <name> <password>: a user that can access only the keys
# <name>:*. Key patterns do not limit commands without a key, so those that
# delete or list the keys of other services are denied: FLUSHDB, FLUSHALL and
# KEYS (@dangerous), FUNCTION FLUSH (@scripting), SCAN, RANDOMKEY and DBSIZE.
# Pub/sub and scripts are not allowed until a service needs them.
service_user() {
  echo "user $1 on #$(hash "$2") resetchannels ~$1:* -@all" \
    "+@read +@write +@connection +@transaction" \
    "-@dangerous -@scripting -scan -randomkey -dbsize"
}

umask 077
{
  # The administrator, for inspecting the data and for the health check.
  echo "user default on #$(hash "${REDIS_PASSWORD:?is not set}") ~* &* +@all"
  service_user cart "${CART_REDIS_PASSWORD:?is not set}"
} >"$acl_file"

exec redis-server "$(dirname "$0")/redis.conf" --aclfile "$acl_file" "$@"
