# 0016. Input validation and error logging

Status: accepted. Amends [0014](0014-go-service-template.md).

## Context

ADR 0014 decided where errors are declared and that each inbound gRPC version folder maps them to status codes. It did not decide where the input of a request is checked, or who logs an error whose details the client must not see.

Input is checked at three levels: the format of a request (required fields, length, range, pattern), the checks of a use case, some of which need the database or another service, and the invariants of the domain model. A use case may have several callers (gRPC versions, Kafka consumers, later a CLI), and their clients want errors in different shapes: a form wants every invalid field at once, a client paging with server-issued tokens needs only a code.

The client must not see the details of an `Internal` error, so the mapping function replaces its text with a fixed message. The logging interceptor of `platform/grpcx` logs the error it receives; if that is only the fixed message, the cause has to be logged somewhere else, and every inbound adapter would need a logger for it.

## Decision

- **The use case is the guarantee.** A use case checks the input it uses before acting on it; the domain keeps its invariants in aggregates and value objects. No caller can get invalid input past it.
- **The use case stops at the first problem.** It returns an error as soon as it finds one and does not collect every possible problem. Cheap checks done together may be reported in one error; this is a matter of the code at hand, not a rule.
- **Adapter checks are for the client.** An inbound adapter checks the format of a request (required fields, length, range, pattern) before calling the use case. A form is the typical case: the adapter returns all problems together as `InvalidArgument` with `google.rpc.BadRequest` field violations, and the use case is not called. The use case does not rely on these checks. An endpoint whose client gains nothing from them, such as `ListProducts`, has none. How adapter checks are written (by hand, or declared in the proto with `protovalidate`) is decided with the first endpoint that needs them.
- **Errors are logged by the interceptor.** Adapters and use cases do not log the errors they return. The error that the mapping function returns for `Internal` keeps its cause: `Error()` returns the cause, which the logging interceptor of `platform/grpcx` writes, and `GRPCStatus()` returns the fixed status that grpc-go sends to the client.

## Alternatives

- **The use case collects every problem into one error with field violations.** It serves forms, but the business layer would shape its errors for one kind of client, and collecting problems across checks that need the database or another service makes the use case harder to follow.
- **Validation only in the inbound adapter.** Every adapter of the use case would have to repeat the checks, and one that misses them lets invalid input reach the database or the domain.
- **Validation rules as struct tags on the query** (`validate:"required,min=1"`). The tags are metadata and import nothing, but they write the rules of one library's syntax and one client's form into the use case's contract, and the field violations would name Go fields instead of the request's fields.
- **Logging in the mapping function.** Works, but every inbound adapter needs a logger, and an error that passes through several layers risks being logged more than once.

## Consequences

- The rules for the format of a form exist twice, in the adapter and in the use case or domain; the adapter's copy can be removed without making the service accept invalid input.
- Inbound adapters and use cases need no logger to report errors.
- A client that needs grouped field errors gets them from its adapter, without changes to the use case.
