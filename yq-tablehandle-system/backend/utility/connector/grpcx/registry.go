// Package grpcx provides the gRPC client registry and server options shared by
// services in this repository. The server itself is built with GoFrame's
// github.com/gogf/gf/contrib/rpc/grpcx/v2, which supplies tracing, panic
// recovery, error conversion and logging.
//
// Client connections are lazy and named; service definitions live under
// grpc.clients in config. The registry deliberately does not know about
// business protos: obtain a *grpc.ClientConn with Get and pass it to the
// generated client constructor.
//
// ServerOptions adds request-id propagation, message size limits and optional
// TLS to a grpcx.ServerConfig.
package grpcx

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/glog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// Registry owns all external gRPC connections.
type Registry struct {
	mu      sync.RWMutex
	clients map[string]config.GRPCClient
	conns   map[string]*grpc.ClientConn
}

func NewRegistry(cfg config.GRPC) *Registry {
	return &Registry{
		clients: cfg.Clients,
		conns:   make(map[string]*grpc.ClientConn, len(cfg.Clients)),
	}
}

// Get returns the named connection, dialing on first use. grpc.NewClient is
// lazy: it does not block until the first RPC.
func (r *Registry) Get(name string) (*grpc.ClientConn, error) {
	r.mu.RLock()
	conn, ok := r.conns[name]
	r.mu.RUnlock()
	if ok {
		return conn, nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if conn, ok = r.conns[name]; ok {
		return conn, nil
	}
	client, ok := r.clients[name]
	if !ok {
		return nil, fmt.Errorf("grpc client %q is not configured", name)
	}
	conn, err := newConn(name, client)
	if err != nil {
		return nil, err
	}
	r.conns[name] = conn
	return conn, nil
}

// Names returns configured client names.
func (r *Registry) Names() []string {
	names := make([]string, 0, len(r.clients))
	for name := range r.clients {
		names = append(names, name)
	}
	return names
}

// Ping calls the standard gRPC health service on the named target.
func (r *Registry) Ping(ctx context.Context, name string) error {
	client, ok := r.clients[name]
	if !ok {
		return fmt.Errorf("grpc client %q is not configured", name)
	}
	conn, err := r.Get(name)
	if err != nil {
		return err
	}
	callCtx, cancel := context.WithTimeout(ctx, client.Timeout)
	defer cancel()
	_, err = grpc_health_v1.NewHealthClient(conn).Check(callCtx, &grpc_health_v1.HealthCheckRequest{})
	return err
}

// Close closes every connection opened by the registry.
func (r *Registry) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var firstErr error
	for name, conn := range r.conns {
		if err := conn.Close(); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("close grpc client %q: %w", name, err)
		}
		delete(r.conns, name)
	}
	return firstErr
}

func newConn(name string, client config.GRPCClient) (*grpc.ClientConn, error) {
	creds, err := credentialsFor(client.TLS)
	if err != nil {
		return nil, fmt.Errorf("grpc client %q: %w", name, err)
	}
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(creds),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(client.MaxRecvMsgSize)),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                client.Keepalive.Time,
			Timeout:             client.Keepalive.Interval,
			PermitWithoutStream: client.Keepalive.PermitWithoutStream,
		}),
		grpc.WithChainUnaryInterceptor(unaryInterceptor(name, client.Timeout)),
	}
	return grpc.NewClient(client.Target, opts...)
}

func credentialsFor(cfg config.TLS) (credentials.TransportCredentials, error) {
	if !cfg.Enabled {
		return insecure.NewCredentials(), nil
	}
	tlsConfig := &tls.Config{MinVersion: tls.VersionTLS12}
	if cfg.ServerName != "" {
		tlsConfig.ServerName = cfg.ServerName
	}
	if cfg.CAFile != "" {
		pem, err := os.ReadFile(cfg.CAFile)
		if err != nil {
			return nil, fmt.Errorf("read tls.caFile: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("tls.caFile %q contains no valid certificates", cfg.CAFile)
		}
		tlsConfig.RootCAs = pool
	}
	return credentials.NewTLS(tlsConfig), nil
}

// unaryInterceptor applies the configured timeout when the caller did not set
// one and logs slow or failed calls with the request id.
func unaryInterceptor(client string, timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		if _, hasDeadline := ctx.Deadline(); !hasDeadline && timeout > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		// Propagate the request id so the callee logs can be correlated with
		// the caller. An explicit outgoing value always wins.
		if id := requestid.From(ctx); id != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, HeaderRequestID, id)
		}
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		elapsed := time.Since(start)
		if err != nil {
			glog.Warningf(ctx, "grpc client=%s method=%s requestId=%s elapsed=%s error=%v",
				client, method, requestid.From(ctx), elapsed, err)
		} else if elapsed > time.Second {
			glog.Infof(ctx, "slow grpc client=%s method=%s requestId=%s elapsed=%s",
				client, method, requestid.From(ctx), elapsed)
		}
		return err
	}
}
