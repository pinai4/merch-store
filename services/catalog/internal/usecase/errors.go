package usecase

import "errors"

// ErrInvalidArgument reports input that a use case does not accept. It is
// wrapped with a message that names the problem; the message is shown to the
// client.
var ErrInvalidArgument = errors.New("invalid argument")
