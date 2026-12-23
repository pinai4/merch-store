# 0021. Cluster deployment

Status: accepted. Amends [0009](0009-local-and-cluster-deployment.md), [0013](0013-keycloak-persists-to-a-database.md).

## Context

ADR 0009 runs the whole system in Kind from the Helm charts of staging, with images that CI pushes to GHCR. It does not say how images are built, how the charts are divided, how traffic enters the cluster or where Secrets come from. ADR 0013 leaves open how a realm change reaches a cluster whose Keycloak database already exists.

Kind is the only cluster for now: no implementation phase includes staging. The decisions below are made for Kind and keep the way to staging open where that costs nothing. The public URLs are those of compose, because the Keycloak issuer, the redirect URIs and the Envoy routes contain them.

## Decision

- **Images.** One Dockerfile builds every Go service, because all have the same layout. It builds with `GOWORK=off`, so an image needs only `platform`, `shared` and the module of its service, and a change in another service does not invalidate its layers. A service image is the same for every environment; environments differ in configuration only. The demo seed is a separate image, so that a service image holds no demo data. Kind uses images built locally from the working tree.
- **Image builds in CI.** CI builds the image of a component when a change can affect it, to find a broken Dockerfile in the pull request, and does not publish it. Publishing to GHCR is deferred until a staging cluster exists ([#145](https://github.com/pinai4/merch-store/issues/145)): nothing would pull the images before.
- **Charts.** One generic chart deploys Go services and web apps; Postgres, Keycloak and Envoy have a chart each, because they share little with the services and with each other. Every component is a release of its own, so it is deployed and rolled back alone. All releases are in one namespace, which the short upstream names of Envoy require (ADR 0012). There is no umbrella chart.
- **Entry point.** Envoy is the only entry point, without an ingress controller, which would be a second proxy with routing rules of its own. In Kind its Service is a `NodePort` mapped to host port 8080.
- **Public URLs inside the cluster.** A web app calls Keycloak and the API by their public URLs, and inside a pod `*.localhost` does not lead to Envoy. In Kind a CoreDNS rewrite sends `merch.localhost`, `api.merch.localhost` and `auth.merch.localhost` to the Envoy Service, which listens on the same port 8080. The issuer is then the same for the browser and the pods.
- **gRPC upstreams.** A gRPC service has a ClusterIP Service while it runs one replica. With two or more it gets a headless Service: gRPC keeps one HTTP/2 connection open, and a ClusterIP balances connections, not requests. A headless Service gives Envoy the address of every pod, so it balances per request. A service that calls another one directly, such as `orders` calling `catalog`, also needs a `dns:///` target and the `round_robin` policy, because a Go gRPC client uses one address by default. The generic chart gets the headless option with the first service that runs two replicas.
- **Secrets.** Charts refer to Secrets by name and never render them, so no value reaches a values file or the release data of Helm. The dev Secrets of Kind are a committed manifest with values for local use only. The one exception is the realm import: the files in `deploy/keycloak/` hold client secrets and password hashes of the dev users, public and for local use only, and the Keycloak chart mounts them as they are. [#145](https://github.com/pinai4/merch-store/issues/145) removes them for staging.
- **Migrations and demo data.** A service applies its migrations when it starts, under a lock that lets replicas start together, so the deployment has no migration step. During a rolling update the previous version runs against the new schema, so a migration must be compatible with the previous version of its service. The seed runs as a Helm hook after install and upgrade, enabled for Kind only.
- **Keycloak.** It runs with `start`, not `start-dev`, so that Kind checks the production mode. In Kind, a change to the realm is applied by recreating the cluster. So is a change to the Postgres init script, for example the database of a new service: both run only against empty storage.

What a staging cluster can use as it is, and what it cannot:

| Ready | Not ready, part of [#145](https://github.com/pinai4/merch-store/issues/145) |
|---|---|
| service and web app images, the generic chart, the Postgres chart | `deploy/envoy/envoy.yaml`: local hosts and issuer, no TLS |
| Secrets referred to by name | the realm: local redirect URIs, the client `dev-cli`, dev users and secrets |
| the Envoy and Keycloak charts, once the files they mount are ready | realm and init script changes without losing data |
| | publishing images, creating Secrets from GitHub Secrets, the deployment workflow |

Everything else in ADR 0009 and 0013 is unchanged.

## Alternatives

- **An umbrella chart.** One command installs everything, but every deployment is then an upgrade of the whole system, and one failed component fails the release.
- **An ingress controller in front of Envoy.** It is common in clusters, but host routing would live in two places, and compose has no counterpart.
- **An internal issuer URL for pods.** It needs no DNS rewrite, but tokens carry the public issuer, and the marketplace accepts an issuer over plain HTTP only on localhost.
- **Headless Services from the start.** They avoid a later change, but Envoy then depends on DNS to notice a replaced pod, which gives nothing while there is one.
- **Migrations as a Helm hook or an init container.** They separate schema changes from the start of the service, but need another command, while the service has to work the same way outside the cluster.

## Consequences

- Kind and compose both need host port 8080 and do not run at the same time.
- Values that several components share, such as the public hosts, are repeated in their releases and have to agree.
- Helm does not see a change in the content of a Secret, so the pods that use it are restarted by hand.
- `clusterIP` of a Service cannot be changed in place: moving a service to a headless Service recreates the Service. The Service port must then equal the container port, because a headless Service does not translate ports.
- Some resolvers and HTTP clients send `*.localhost` to the loopback address without asking DNS, so the CoreDNS rewrite does not work for them. It has to be checked with the image of every web app.
- An image is built from the `go.mod` of its service, while local builds and tests use the workspace, where another module can raise the version of a shared dependency. The versions have to be kept equal.
- Adding a database in Kind loses the data of the cluster.
