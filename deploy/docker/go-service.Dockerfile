# check=skip=InvalidDefaultArgInFrom
#
# Images of the Go services (docs/architecture/README.md §11, ADR 0021). One
# file builds every service, because all have the same layout. Built from the
# repository root with `task images`, which passes both arguments:
#
#   GO_VERSION  the toolchain directive of go.work, the only place that pins
#               it; so it has no default here, and the check above is skipped
#   SERVICE     the directory of the service under services/
#
# Targets:
#   service     only the binary of cmd/<service>
#   seed        only the binary of cmd/seed, which holds the demo data
#
# Only platform, contracts and the module of the service are copied, so a change
# anywhere else leaves every layer cached. .dockerignore keeps local .env
# files, tests and docs out of the build.
ARG GO_VERSION

FROM golang:${GO_VERSION} AS source
ARG SERVICE
# GOWORK=off: go.work names modules that are not copied.
ENV CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local
WORKDIR /src
# The modules are downloaded in a layer of their own, which a change to the
# code does not invalidate. The directories are those of the repository, because
# the replace directives of the service point to ../../platform and ../../contracts.
COPY platform/go.mod platform/go.sum platform/
COPY contracts/go.mod contracts/go.sum contracts/
COPY services/${SERVICE}/go.mod services/${SERVICE}/go.sum services/${SERVICE}/
RUN go -C "services/${SERVICE}" mod download
COPY platform/ platform/
COPY contracts/ contracts/
COPY services/${SERVICE}/ services/${SERVICE}/

# The cache mount keeps the build cache of Go between builds, so a change to the
# code compiles only the packages it affects.
FROM source AS build-service
RUN --mount=type=cache,target=/root/.cache/go-build \
    go -C "services/${SERVICE}" build -trimpath -o /out/service "./cmd/${SERVICE}"

FROM source AS build-seed
RUN --mount=type=cache,target=/root/.cache/go-build \
    go -C "services/${SERVICE}" build -trimpath -o /out/seed ./cmd/seed

# Root certificates and time zones, but no shell and no package manager. By
# digest, because the tag moves (docs/process/dependencies.md).
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS runtime
# The nonroot user of distroless. A number, because Kubernetes cannot check
# runAsNonRoot against a name.
USER 65532:65532

FROM runtime AS seed
COPY --from=build-seed /out/seed /seed
ENTRYPOINT ["/seed"]

# Last, so that a build without --target gives the service and not the seed.
FROM runtime AS service
COPY --from=build-service /out/service /service
ENTRYPOINT ["/service"]
