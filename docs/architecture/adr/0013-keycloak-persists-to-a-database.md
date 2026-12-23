# 0013. Keycloak persists to a database; the realm export is the initial state

Status: accepted. Amends [0008](0008-authentication-model.md). Amended by [0021](0021-cluster-deployment.md).

## Context

ADR 0008 keeps the realm as a JSON export in the repository and imports it at startup. Keycloak imports a realm only when it does not exist yet, so the local stack ran Keycloak without persistent storage and recreated it on every start to keep the realm equal to the repository. As a result Keycloak was the only component that lost its data on restart: local users disappeared while service data that refers to them (`sub`) stayed, the signing keys changed on every start so Envoy had to be recreated with Keycloak, and the realm export had to stop Keycloak because its file database allows one process. The same import rule makes a Keycloak without storage unusable in a cluster.

## Decision

- Keycloak persists to a Postgres database in every environment. Locally it is the `keycloak` database of the compose Postgres, with its own user, created by the same init script as the service databases.
- The realm JSON in the repository is the initial state: it is imported into an empty database only.
- Realm changes are still made in the admin console and exported to the repository for review.
- Locally, a realm change from the repository is applied by recreating the stack (`task compose:reset`), which recreates every database at once and keeps users and service data consistent. `task compose:up` warns when the realm or the init scripts changed since the databases were created.
- Applying realm changes to an existing database without losing data (staging, Kind) is decided with the cluster deployment.
- Everything else in ADR 0008 is unchanged.

## Consequences

- Users, sessions and signing keys survive a restart; Envoy no longer has to be recreated with Keycloak.
- Taking a realm change from the repository locally deletes all local data; own realm changes have to be exported first.
- Keycloak depends on Postgres in every environment.
- The export still stops Keycloak, because Keycloak requires a stopped server for a consistent export.
