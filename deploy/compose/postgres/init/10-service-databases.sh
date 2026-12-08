#!/usr/bin/env bash
# Creates one database and one login role per service, the role owning its
# database (docs/architecture/README.md §6, ADR 0005). The password of a
# service comes from <SERVICE>_DB_PASSWORD, passed in by compose.yaml.
#
# The postgres image runs this script once, on the first start with an empty
# data directory. `task compose:reset` removes the volume so that it runs again.
#
# By default PUBLIC, that is every role, may connect to every database. The
# script revokes it, so a service role connects only to its own database: the
# owner keeps CONNECT, and the superuser bypasses privilege checks.
#
# To add a service: append it to `services`, add <SERVICE>_DB_PASSWORD to
# compose.yaml and .env.example, and run `task compose:reset`.
set -Eeuo pipefail

services=(catalog)

# Values reach SQL as psql variables (:"name" quotes an identifier, :'name' a
# literal), so they are never spliced into the SQL text. Variables are not
# expanded in `psql -c`, hence the heredocs.
psql_admin() {
  psql -v ON_ERROR_STOP=1 --no-psqlrc --username "$POSTGRES_USER" --dbname postgres "$@"
}

psql_admin <<'SQL'
REVOKE CONNECT ON DATABASE postgres FROM PUBLIC;
REVOKE CONNECT ON DATABASE template1 FROM PUBLIC;
SQL

for service in "${services[@]}"; do
  password_var="${service^^}_DB_PASSWORD"
  password="${!password_var:-}"
  if [ -z "$password" ]; then
    echo "10-service-databases.sh: $password_var is not set" >&2
    exit 1
  fi

  psql_admin -v name="$service" -v password="$password" <<'SQL'
CREATE ROLE :"name" LOGIN PASSWORD :'password';
CREATE DATABASE :"name" OWNER :"name";
REVOKE CONNECT ON DATABASE :"name" FROM PUBLIC;
SQL
  echo "10-service-databases.sh: created database and role $service"
done
