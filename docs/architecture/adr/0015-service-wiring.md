# 0015. Service wiring: shared resources in `New`, a function per component, components run concurrently

Status: accepted. Amends [0014](0014-go-service-template.md).

## Context

ADR 0014 decided that `app` wires the service by hand and that "each resource and each runnable component is built by its own function". Written into `catalog`, the first service, the rule produced a wrapper function for every value, including a logger and a closer built by one call, so the wiring had to be read by jumping between small functions. It also left open where a dependency of a single component is built, and how one process runs several components: the first version of `Run` served the gRPC server only, while later phases add Kafka consumers and an outbox relay to the same services.

## Decision

- `New` builds the service top to bottom: the resources shared by the components first (logger, closer, tracing, database pool), then the components. A dependency that only one component uses, such as the token verifier of the gRPC server, is built inside that component's function.
- Each runnable component (gRPC server, consumer, worker) is built by its own function, so it can later run in a process of its own. A shared resource gets its own function only when building it takes several steps (database pool: connect, ping); otherwise it is built inline in `New`.
- Builders are plain functions that take their dependencies as arguments, not methods of `App`, so the compiler checks the order of the wiring.
- A resource or component registers its shutdown step in `platform/closer` right after it is created; when `New` fails, the steps registered so far run.
- `App` keeps the components in one list, fixed in `New`. `Run` runs them concurrently; when one fails, the others are stopped. Then the closer runs the shutdown steps in reverse order of registration, so components stop before the resources they use.
- Everything else in ADR 0014 is unchanged.

## Alternatives

- **A function per resource, as ADR 0014 had it.** A function that wraps one call hides nothing and moves the wiring out of sight.
- **Builders as methods of `App`** (`a.initGRPCServer()`) that read and fill its fields. Fewer arguments, but the dependencies become implicit: a builder that reads a field before it is set compiles and fails at runtime with a nil pointer.
- **Separate `initResources` and `initComponents` functions.** The resources have to be passed between them, which spreads the graph over the file. The boundary becomes code when a service gets a second process mode, each with its own `New` reusing the component functions.
- **Named fields per component instead of a list.** `Run` still needs a list, so the set of components is written twice; a component added to `App` and not to `Run` is built and never started.
- **`errgroup` or `oklog/run`.** They run the same pattern (Prometheus, Kratos and others use it); the standard library (`sync.WaitGroup.Go` and a cancelled context) covers it in a few lines without a new dependency.

## Consequences

- The wiring of a service is read in one function, in the order of creation.
- Adding a component means adding its function and putting it in the list of `New`; `Run` does not change.
- A component that fails to run stops the whole process, so the orchestrator restarts it instead of leaving it half working.
- Splitting the components into several processes later adds a `New` per process mode that reuses the component functions.
