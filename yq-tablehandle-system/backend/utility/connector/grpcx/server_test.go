package grpcx

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"multi-system/yq-tablehandle-system/backend/utility/config"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

func TestUnaryRequestIDReusesIncomingValue(t *testing.T) {
	stream := &captureTransportStream{}
	ctx := metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs(HeaderRequestID, "req-123"),
	)
	ctx = grpc.NewContextWithServerTransportStream(ctx, stream)

	var seen string
	_, err := unaryRequestID()(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/test.Service/Call"},
		func(ctx context.Context, req any) (any, error) {
			seen = requestid.From(ctx)
			return "ok", nil
		})
	if err != nil {
		t.Fatalf("interceptor error = %v", err)
	}
	if seen != "req-123" {
		t.Fatalf("context request id = %q, want req-123", seen)
	}
	if got := stream.header.Get(HeaderRequestID); len(got) != 1 || got[0] != "req-123" {
		t.Fatalf("response header = %v, want [req-123]", got)
	}
}

func TestUnaryRequestIDGeneratesMissingValue(t *testing.T) {
	stream := &captureTransportStream{}
	ctx := grpc.NewContextWithServerTransportStream(context.Background(), stream)

	var seen string
	_, err := unaryRequestID()(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/test.Service/Call"},
		func(ctx context.Context, req any) (any, error) {
			seen = requestid.From(ctx)
			return "ok", nil
		})
	if err != nil {
		t.Fatalf("interceptor error = %v", err)
	}
	if seen == "" {
		t.Fatal("expected a generated request id in the context")
	}
	if got := stream.header.Get(HeaderRequestID); len(got) != 1 || got[0] != seen {
		t.Fatalf("response header = %v, want [%s]", got, seen)
	}
}

func TestServerOptionsRequiresTLSFiles(t *testing.T) {
	_, err := ServerOptions(config.GRPCServer{
		TLS: config.ServerTLS{Enabled: true, CertFile: "missing.crt", KeyFile: "missing.key"},
	})
	if err == nil {
		t.Fatal("expected an error when TLS is enabled without readable files")
	}
}

// captureTransportStream records headers set by the request-id interceptor.
type captureTransportStream struct {
	header metadata.MD
}

func (s *captureTransportStream) Method() string { return "/test.Service/Call" }

func (s *captureTransportStream) SetHeader(md metadata.MD) error {
	s.header = md.Copy()
	return nil
}

func (s *captureTransportStream) SendHeader(md metadata.MD) error {
	s.header = md.Copy()
	return nil
}

func (s *captureTransportStream) SetTrailer(md metadata.MD) error { return nil }
