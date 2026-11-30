package grpcx

import (
	"testing"
	"time"

	"multi-system/yq-tablehandle-system/backend/utility/config"
)

func TestGetReturnsLazyConnection(t *testing.T) {
	registry := NewRegistry(config.GRPC{Clients: map[string]config.GRPCClient{
		"demo": {
			Target:         "127.0.0.1:9090",
			Timeout:        time.Second,
			MaxRecvMsgSize: 4 << 20,
			Keepalive: config.Keepalive{
				Time:     30 * time.Second,
				Interval: 10 * time.Second,
			},
		},
	}})

	conn, err := registry.Get("demo")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if conn == nil {
		t.Fatal("Get() returned a nil connection")
	}
	again, err := registry.Get("demo")
	if err != nil || again != conn {
		t.Fatalf("Get() did not return the cached connection: %v", err)
	}
	if err := registry.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestGetRejectsUnknownAndInvalidTLS(t *testing.T) {
	registry := NewRegistry(config.GRPC{Clients: map[string]config.GRPCClient{
		"bad-tls": {
			Target:  "127.0.0.1:9090",
			Timeout: time.Second,
			TLS:     config.TLS{Enabled: true, CAFile: "/does/not/exist.crt"},
		},
	}})

	if _, err := registry.Get("missing"); err == nil {
		t.Fatal("expected an error for an unknown client")
	}
	if _, err := registry.Get("bad-tls"); err == nil {
		t.Fatal("expected an error for a missing CA file")
	}
}
