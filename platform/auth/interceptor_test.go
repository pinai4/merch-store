package auth_test

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	testgrpc "google.golang.org/grpc/interop/grpc_testing"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/grpcx"
)

// guest is the username CacheableUnaryCall answers a call without an identity.
const guest = "guest"

// testService answers UnaryCall and CacheableUnaryCall with the subject of
// the caller. Only CacheableUnaryCall accepts a call without an identity.
type testService struct {
	testgrpc.UnimplementedTestServiceServer
}

func (testService) EmptyCall(ctx context.Context, _ *testgrpc.Empty) (*testgrpc.Empty, error) {
	if _, ok := auth.FromContext(ctx); ok {
		return nil, status.Error(codes.Internal, "identity in a public method")
	}
	return &testgrpc.Empty{}, nil
}

func (testService) UnaryCall(ctx context.Context, _ *testgrpc.SimpleRequest) (*testgrpc.SimpleResponse, error) {
	id, ok := auth.FromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Internal, "no identity")
	}
	return &testgrpc.SimpleResponse{Username: id.Subject}, nil
}

func (testService) CacheableUnaryCall(ctx context.Context, _ *testgrpc.SimpleRequest) (*testgrpc.SimpleResponse, error) {
	id, ok := auth.FromContext(ctx)
	if !ok {
		return &testgrpc.SimpleResponse{Username: guest}, nil
	}
	return &testgrpc.SimpleResponse{Username: id.Subject}, nil
}

// startAuthServer serves a server built only from grpcx and auth over
// bufconn, with the given policy.
func startAuthServer(t *testing.T, iss *testIssuer, policy auth.Policy) *grpc.ClientConn {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	v, err := auth.NewVerifier(t.Context(), iss.config(), log)
	require.NoError(t, err)

	lis := bufconn.Listen(1 << 20)
	srv := grpcx.NewServer(
		grpcx.ServerConfig{Host: "127.0.0.1", Port: 50051, ShutdownTimeout: 5 * time.Second},
		log,
		grpcx.WithListener(lis),
		grpcx.WithUnaryInterceptors(auth.UnaryInterceptor(v, policy)),
	)
	testgrpc.RegisterTestServiceServer(srv.GRPC(), testService{})

	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-served)
		_ = srv.Stop(context.Background()) //nolint:usetesting // t.Context is cancelled in Cleanup.
	})

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestUnaryInterceptor(t *testing.T) {
	iss := newTestIssuer(t)
	policy := fullPolicy()
	delete(policy, testServicePrefix+"CacheableUnaryCall")
	conn := startAuthServer(t, iss, policy)
	client := testgrpc.NewTestServiceClient(conn)

	withToken := func(t *testing.T, token string) context.Context {
		return metadata.AppendToOutgoingContext(t.Context(), "authorization", "Bearer "+token)
	}

	t.Run("health is SERVING without a token", func(t *testing.T) {
		resp, err := healthpb.NewHealthClient(conn).Check(t.Context(), &healthpb.HealthCheckRequest{})
		require.NoError(t, err)
		assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
	})

	t.Run("a public method needs no token", func(t *testing.T) {
		_, err := client.EmptyCall(t.Context(), &testgrpc.Empty{})
		assert.NoError(t, err)
	})

	t.Run("a public method ignores an invalid token", func(t *testing.T) {
		_, err := client.EmptyCall(withToken(t, "not-a-jwt"), &testgrpc.Empty{})
		assert.NoError(t, err)
	})

	tests := []struct {
		name string
		ctx  func(t *testing.T) context.Context
		want codes.Code
	}{
		{"no token", func(t *testing.T) context.Context { return t.Context() }, codes.Unauthenticated},
		{"not a bearer token", func(t *testing.T) context.Context {
			return metadata.AppendToOutgoingContext(t.Context(), "authorization", "Basic dXNlcjpwYXNz")
		}, codes.Unauthenticated},
		{"invalid token", func(t *testing.T) context.Context { return withToken(t, "not-a-jwt") }, codes.Unauthenticated},
		{"expired token", func(t *testing.T) context.Context {
			c := iss.claims("admin")
			c["exp"] = time.Now().Add(-time.Minute).Unix()
			return withToken(t, iss.sign(t, "k1", c))
		}, codes.Unauthenticated},
		{"wrong role", func(t *testing.T) context.Context {
			return withToken(t, iss.sign(t, "k1", iss.claims("customer")))
		}, codes.PermissionDenied},
	}
	for _, tt := range tests {
		t.Run("protected method with "+tt.name, func(t *testing.T) {
			_, err := client.UnaryCall(tt.ctx(t), &testgrpc.SimpleRequest{})
			assert.Equal(t, tt.want, status.Code(err), "err: %v", err)
		})
	}

	t.Run("protected method with the right role gets the caller", func(t *testing.T) {
		resp, err := client.UnaryCall(withToken(t, iss.sign(t, "k1", iss.claims("customer", "admin"))), &testgrpc.SimpleRequest{})
		require.NoError(t, err)
		assert.Equal(t, testSubject, resp.GetUsername())
	})

	t.Run("method without a rule is denied even with a valid token", func(t *testing.T) {
		_, err := client.CacheableUnaryCall(withToken(t, iss.sign(t, "k1", iss.claims("customer", "admin"))), &testgrpc.SimpleRequest{})
		assert.Equal(t, codes.PermissionDenied, status.Code(err))
	})
}

func TestUnaryInterceptorOptionalRole(t *testing.T) {
	iss := newTestIssuer(t)
	policy := fullPolicy()
	policy[testServicePrefix+"CacheableUnaryCall"] = auth.OptionalRole("customer")
	client := testgrpc.NewTestServiceClient(startAuthServer(t, iss, policy))

	valid := "Bearer " + iss.sign(t, "k1", iss.claims("customer"))
	expiredClaims := iss.claims("customer")
	expiredClaims["exp"] = time.Now().Add(-time.Minute).Unix()
	expired := "Bearer " + iss.sign(t, "k1", expiredClaims)
	withoutRole := "Bearer " + iss.sign(t, "k1", iss.claims("admin"))

	tests := []struct {
		name     string
		headers  []string
		want     codes.Code
		username string
	}{
		{"no header is a guest", nil, codes.OK, guest},
		{"valid token", []string{valid}, codes.OK, testSubject},
		{"expired token", []string{expired}, codes.Unauthenticated, ""},
		{"invalid token", []string{"Bearer not-a-jwt"}, codes.Unauthenticated, ""},
		{"not a bearer token", []string{"Basic dXNlcjpwYXNz"}, codes.Unauthenticated, ""},
		{"scheme without a token", []string{"Bearer"}, codes.Unauthenticated, ""},
		{"empty header", []string{""}, codes.Unauthenticated, ""},
		{"two headers", []string{valid, valid}, codes.Unauthenticated, ""},
		{"token without the role", []string{withoutRole}, codes.PermissionDenied, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			for _, h := range tt.headers {
				ctx = metadata.AppendToOutgoingContext(ctx, "authorization", h)
			}
			resp, err := client.CacheableUnaryCall(ctx, &testgrpc.SimpleRequest{})
			require.Equal(t, tt.want, status.Code(err), "err: %v", err)
			assert.Equal(t, tt.username, resp.GetUsername())
		})
	}
}
