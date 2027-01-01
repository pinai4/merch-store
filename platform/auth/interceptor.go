package auth

import (
	"context"
	"slices"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// UnaryInterceptor checks every unary call against policy:
//
//   - a method without a rule fails with PermissionDenied;
//   - a public method is called without looking at the token;
//   - a method with an optional role is called without an identity when the
//     call has no authorization header;
//   - otherwise the call needs an "authorization: Bearer <token>" header
//     with a token that v accepts, or it fails with Unauthenticated, and
//     the token needs the role of the rule, or the call fails with
//     PermissionDenied. The handler gets the caller from [FromContext].
//
// The client gets no details on why a token was rejected; the reason is
// logged at debug level to the logger of v.
func UnaryInterceptor(v *Verifier, policy Policy) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		rule, ok := policy.rule(info.FullMethod)
		if !ok {
			return nil, status.Error(codes.PermissionDenied, "permission denied")
		}
		if rule.public {
			return handler(ctx, req)
		}

		if rule.optional && !hasAuthorization(ctx) {
			return handler(ctx, req)
		}

		token, ok := bearerToken(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing bearer token")
		}
		id, err := v.Verify(ctx, token)
		if err != nil {
			v.log.DebugContext(ctx, "token rejected", "err", err)
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}
		if !slices.Contains(id.Roles, rule.role) {
			return nil, status.Error(codes.PermissionDenied, "permission denied")
		}
		return handler(context.WithValue(ctx, identityKey{}, id), req)
	}
}

// FromContext returns the caller that [UnaryInterceptor] authenticated. It
// returns false in a public method, and in a method with [OptionalRole] when
// the call has no token: the caller is a guest.
func FromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(identityKey{}).(Identity)
	return id, ok
}

type identityKey struct{}

// hasAuthorization reports whether the incoming call has an authorization
// header, whatever its value.
func hasAuthorization(ctx context.Context) bool {
	return len(metadata.ValueFromIncomingContext(ctx, "authorization")) > 0
}

// bearerToken returns the token of the only authorization header of the
// incoming call.
func bearerToken(ctx context.Context) (string, bool) {
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 {
		return "", false
	}
	scheme, token, ok := strings.Cut(values[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return "", false
	}
	return token, true
}
