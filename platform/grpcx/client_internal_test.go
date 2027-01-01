package grpcx

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/resolver"
	"google.golang.org/grpc/resolver/manual"
)

// TestClientBalancesCalls uses the dial options of NewClient with a manual
// resolver, because one DNS name with several addresses needs a DNS server.
func TestClientBalancesCalls(t *testing.T) {
	var addrs []resolver.Address
	var want []string
	for range 2 {
		lis, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		srv := grpc.NewServer()
		healthpb.RegisterHealthServer(srv, health.NewServer())
		go func() { _ = srv.Serve(lis) }()
		t.Cleanup(srv.Stop)
		addrs = append(addrs, resolver.Address{Addr: lis.Addr().String()})
		want = append(want, lis.Addr().String())
	}

	r := manual.NewBuilderWithScheme("test")
	r.InitialState(resolver.State{Addresses: addrs})
	conn, err := grpc.NewClient("test:///upstream",
		append(dialOptions(ClientConfig{Timeout: 5 * time.Second}), grpc.WithResolvers(r))...)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	seen := map[string]bool{}
	require.Eventually(t, func() bool {
		var p peer.Peer
		if _, err := healthpb.NewHealthClient(conn).Check(t.Context(), &healthpb.HealthCheckRequest{}, grpc.Peer(&p)); err != nil {
			return false
		}
		seen[p.Addr.String()] = true
		return len(seen) == len(want)
	}, 10*time.Second, 5*time.Millisecond, "calls reach every address")
	for _, addr := range want {
		assert.True(t, seen[addr])
	}
}
