package usecase

import "errors"

// Sentinel errors of the use cases. Each is wrapped with a message that names
// the problem; the message is shown to the client.
var (
	// ErrInvalidArgument reports input that a use case does not accept.
	ErrInvalidArgument = errors.New("invalid argument")
	// ErrNotFound reports that the requested entity does not exist.
	ErrNotFound = errors.New("not found")
)
