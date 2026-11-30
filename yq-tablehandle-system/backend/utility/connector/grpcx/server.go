package grpcx

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// HeaderRequestID is the metadata key used to carry the request id between
// clients and servers. The HTTP server uses the equivalent X-Request-Id header.
const HeaderRequestID = "x-request-id"

// ServerOptions builds the options layered on top of the GoFrame grpcx server:
// request-id propagation, message size limits and optional TLS. Tracing, panic
// recovery, error conversion and access/error logging are provided by
// github.com/gogf/gf/contrib/rpc/grpcx/v2 itself, so they are not reimplemented
// here.
//
// The grpc sub-command passes these options to grpcx.ServerConfig.Options.
func ServerOptions(cfg config.GRPCServer) ([]grpc.ServerOption, error) {
	// Keep the helper safe when it is used without config.Load validation.
	maxRecvMsgSize := cfg.MaxRecvMsgSize
	if maxRecvMsgSize <= 0 {
		maxRecvMsgSize = 4 << 20
	}
	maxSendMsgSize := cfg.MaxSendMsgSize
	if maxSendMsgSize <= 0 {
		maxSendMsgSize = 4 << 20
	}

	options := []grpc.ServerOption{
		grpc.MaxRecvMsgSize(maxRecvMsgSize),
		grpc.MaxSendMsgSize(maxSendMsgSize),
		grpc.ChainUnaryInterceptor(unaryRequestID()),
		grpc.ChainStreamInterceptor(streamRequestID()),
	}

	if cfg.TLS.Enabled {
		creds, err := credentials.NewServerTLSFromFile(cfg.TLS.CertFile, cfg.TLS.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("load grpc server tls: %w", err)
		}
		options = append(options, grpc.Creds(creds))
	}
	return options, nil
}

// unaryRequestID reuses the caller's x-request-id or generates one, stores it
// in the context so handlers and logs share it, and echoes it in the response
// header. An HTTP gateway can pass its own request id here.
func unaryRequestID() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		id := requestIDFromIncoming(ctx)
		if id == "" {
			id = requestid.New()
		}
		ctx = requestid.With(ctx, id)
		// SetHeader fails only for malformed transports; the call itself must
		// still succeed, so the error is intentionally ignored.
		_ = grpc.SetHeader(ctx, metadata.Pairs(HeaderRequestID, id))
		return handler(ctx, req)
	}
}

func streamRequestID() grpc.StreamServerInterceptor {
	return func(
		srv any,
		stream grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		id := requestIDFromIncoming(stream.Context())
		if id == "" {
			id = requestid.New()
		}
		ctx := requestid.With(stream.Context(), id)
		_ = stream.SetHeader(metadata.Pairs(HeaderRequestID, id))
		return handler(srv, &contextServerStream{ServerStream: stream, ctx: ctx})
	}
}

func requestIDFromIncoming(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}
	values := md.Get(HeaderRequestID)
	if len(values) == 0 {
		return ""
	}
	return values[0]
}

// contextServerStream replaces the context seen by stream handlers.
type contextServerStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *contextServerStream) Context() context.Context { return s.ctx }
