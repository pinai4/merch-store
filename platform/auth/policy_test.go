package auth_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	testgrpc "google.golang.org/grpc/interop/grpc_testing"

	"github.com/pinai4/merch-store/platform/auth"
	"github.com/pinai4/merch-store/platform/grpcx"
)

const testServicePrefix = "/grpc.testing.TestService/"

// fullPolicy has a rule for every method of the gRPC-Go TestService.
func fullPolicy() auth.Policy {
	return auth.Policy{
		testServicePrefix + "EmptyCall":           auth.Public(),
		testServicePrefix + "UnaryCall":           auth.Role("admin"),
		testServicePrefix + "CacheableUnaryCall":  auth.Role("customer"),
		testServicePrefix + "UnimplementedCall":   auth.Public(),
		testServicePrefix + "StreamingOutputCall": auth.Public(),
		testServicePrefix + "StreamingInputCall":  auth.Public(),
		testServicePrefix + "FullDuplexCall":      auth.Public(),
		testServicePrefix + "HalfDuplexCall":      auth.Public(),
	}
}

// newTestServer returns a grpcx server with reflection and the TestService,
// whose services a service would pass to Check.
func newTestServer(t *testing.T) *grpcx.Server {
	t.Helper()
	srv := grpcx.NewServer(
		grpcx.ServerConfig{Host: "127.0.0.1", Port: 50051, Reflection: true, ShutdownTimeout: time.Second},
		slog.New(slog.DiscardHandler),
	)
	testgrpc.RegisterTestServiceServer(srv.GRPC(), testgrpc.UnimplementedTestServiceServer{})
	return srv
}

func TestPolicyCheck(t *testing.T) {
	services := newTestServer(t).GRPC().GetServiceInfo()

	t.Run("a rule for every method passes; health and reflection are public by default", func(t *testing.T) {
		assert.NoError(t, fullPolicy().Check(services))
	})

	t.Run("every method without a rule is reported", func(t *testing.T) {
		policy := fullPolicy()
		delete(policy, testServicePrefix+"UnaryCall")
		delete(policy, testServicePrefix+"FullDuplexCall")

		err := policy.Check(services)
		require.Error(t, err)
		assert.Equal(t,
			testServicePrefix+"UnaryCall: no rule in the auth policy\n"+
				testServicePrefix+"FullDuplexCall: no rule in the auth policy",
			err.Error())
	})

	t.Run("an empty rule counts as no rule", func(t *testing.T) {
		policy := fullPolicy()
		policy[testServicePrefix+"UnaryCall"] = auth.Rule{}

		err := policy.Check(services)
		require.Error(t, err)
		assert.Equal(t, testServicePrefix+"UnaryCall: no rule in the auth policy", err.Error())
	})

	t.Run("a role on a streaming method is reported", func(t *testing.T) {
		policy := fullPolicy()
		policy[testServicePrefix+"StreamingOutputCall"] = auth.Role("admin")

		err := policy.Check(services)
		require.Error(t, err)
		assert.Equal(t,
			testServicePrefix+"StreamingOutputCall: streaming method must be public, roles are checked for unary calls only",
			err.Error())
	})

	t.Run("an optional role on a unary method passes", func(t *testing.T) {
		policy := fullPolicy()
		policy[testServicePrefix+"UnaryCall"] = auth.OptionalRole("customer")

		assert.NoError(t, policy.Check(services))
	})

	t.Run("an optional role on a streaming method is reported", func(t *testing.T) {
		policy := fullPolicy()
		policy[testServicePrefix+"StreamingOutputCall"] = auth.OptionalRole("customer")

		err := policy.Check(services)
		require.Error(t, err)
		assert.Equal(t,
			testServicePrefix+"StreamingOutputCall: streaming method must be public, roles are checked for unary calls only",
			err.Error())
	})
}

func TestRoleWithoutName(t *testing.T) {
	assert.Panics(t, func() { auth.Role("") })
	assert.Panics(t, func() { auth.OptionalRole("") })
}
