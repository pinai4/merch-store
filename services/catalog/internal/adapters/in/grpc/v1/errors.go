package v1

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/pinai4/merch-store/services/catalog/internal/usecase"
)

// toStatus maps an error of a use case to the gRPC status the client gets
// (docs/architecture/service-template.md, "Errors"). This is the only place
// where errors of merch.catalog.v1 get their codes.
func toStatus(err error) error {
	switch {
	case errors.Is(err, usecase.ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, usecase.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return internalError{cause: err}
	}
}

// internalError is an error the client must not see the details of. The
// client gets Internal with a fixed message; the logging interceptor of
// platform/grpcx logs Error, which keeps the cause.
type internalError struct {
	cause error
}

// Error returns the text of the cause, for the server log.
func (e internalError) Error() string { return e.cause.Error() }

// Unwrap returns the cause.
func (e internalError) Unwrap() error { return e.cause }

// GRPCStatus returns the status sent to the client. grpc-go uses it because
// internalError implements it directly, not through a wrapped error.
func (e internalError) GRPCStatus() *status.Status {
	return status.New(codes.Internal, "internal error")
}
