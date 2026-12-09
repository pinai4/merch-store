# 0012. Envoy addresses upstreams by service name

Status: accepted. Amends [0011](0011-envoy-in-local-compose.md).

## Context

ADR 0011 runs Envoy in compose and has it reach the services on the host through `host.docker.internal`, so the compose and the cluster configurations differ in upstream addresses while the shared part must not be duplicated. Envoy's static configuration has no variable substitution: two sets of addresses need a template rendered in two ways, by a script in compose and by Helm in the cluster, and a mistake in either shows up in one environment only.

## Decision

- Envoy has one static configuration, `deploy/envoy/envoy.yaml`, mounted unchanged in compose and in the cluster.
- Every upstream cluster addresses its service by DNS name and the port of its cluster Service, for example `catalog:50051`.
- In the cluster the names are Kubernetes Services in Envoy's namespace.
- In compose, `extra_hosts` of the Envoy service maps the name of every service and web app that runs from the host to `host-gateway`. Components that run inside compose are reached by their compose service name.
- Everything else in ADR 0011 is unchanged.

## Consequences

- No templating: the file that `envoy --mode validate` checks is the file that runs everywhere.
- A service on the host listens on the port of its cluster Service and on all interfaces; two upstreams cannot share a port.
- Adding an upstream that runs from the host takes a cluster in `envoy.yaml` and a line in `extra_hosts`.
- Envoy and the services it routes to share a namespace in the cluster, because short names resolve only there.
