#!/usr/bin/env bash
# Creates one database and one login role per service, the role owning its
# database (docs/architecture/README.md §6, ADR 0005), and the same for
# Keycloak, which keeps its data in the keycloak database (ADR 0013). The
# password of each comes from <NAME>_DB_PASSWORD, passed in by compose.yaml and,
# in the cluster, by the chart deploy/helm/postgres from a Secret.
#
# The postgres image runs this script once, on the first start with an empty
# data directory. In compose, `task compose:reset` removes the volume so that it
# runs again, and `task compose:up` warns when this directory changed since then.
# In Kind, recreating the cluster runs it again.
#
# By default PUBLIC, that is every role, may connect to every database. The
# script revokes it, so each role connects only to its own database: the
# owner keeps CONNECT, and the superuser bypasses privilege checks.
#
# To add a service, append it to `databases` here and in
# deploy/helm/postgres/values.yaml, and add <SERVICE>_DB_PASSWORD to compose.yaml
# and .env.example in deploy/compose/ and to deploy/kind/secrets.yaml. Then run
# `task compose:reset` and recreate the Kind cluster.
set -Eeuo pipefail

databases=(catalog keycloak)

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

for name in "${databases[@]}"; do
  password_var="${name^^}_DB_PASSWORD"
  password="${!password_var:-}"
  if [ -z "$password" ]; then
    echo "10-service-databases.sh: $password_var is not set" >&2
    exit 1
  fi

  psql_admin -v name="$name" -v password="$password" <<'SQL'
CREATE ROLE :"name" LOGIN PASSWORD :'password';
CREATE DATABASE :"name" OWNER :"name";
REVOKE CONNECT ON DATABASE :"name" FROM PUBLIC;
SQL
  echo "10-service-databases.sh: created database and role $name"
done
