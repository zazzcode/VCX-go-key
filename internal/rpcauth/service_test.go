package rpcauth

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/zazzcode/VCX-go/internal/labtls"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

const (
	service        = "/vcx.test.Things/"
	secret         = "0123456789abcdef0123456789abcdef"
	internalToken  = "the run's internal token"
	listed, public = labtls.Gateway, labtls.Launcher
)

// A thingsServer is what the service's handlers are methods of, as a generated service's interface is.
type thingsServer interface {
	call(ctx context.Context) (*commonv1.HealthResponse, error)
	stream(ss grpc.ServerStream) error
}

// things is the service of the test: it answers, and tells what it saw of its caller.
type things struct{ seen chan string }

func (s *things) call(ctx context.Context) (*commonv1.HealthResponse, error) {
	s.seen <- describe(ctx)
	return &commonv1.HealthResponse{}, nil
}

func (s *things) stream(ss grpc.ServerStream) error {
	s.seen <- describe(ss.Context())
	return ss.SendMsg(&commonv1.HealthResponse{})
}

// describe is what a handler sees of its caller: the subject of its token, and whether it is the system's call.
func describe(ctx context.Context) string {
	who := "nobody"
	if claims, ok := FromContext(ctx); ok {
		who = claims.Subject
	}
	if SystemOf(ctx) {
		who += " as the system"
	}
	return who
}

// unaryHandler is the unary method named, whose handler is call.
func unaryHandler(name string, call func(*things, context.Context) (*commonv1.HealthResponse, error)) grpc.MethodDesc {
	return grpc.MethodDesc{MethodName: name, Handler: func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		in := new(commonv1.HealthRequest)
		if err := dec(in); err != nil {
			return nil, err
		}
		if interceptor == nil {
			return call(srv.(*things), ctx)
		}
		info := &grpc.UnaryServerInfo{Server: srv, FullMethod: service + name}
		return interceptor(ctx, in, info, func(ctx context.Context, _ any) (any, error) { return call(srv.(*things), ctx) })
	}}
}

// streamHandler is the server stream named, whose handler is stream.
func streamHandler(name string, stream func(*things, grpc.ServerStream) error) grpc.StreamDesc {
	return grpc.StreamDesc{StreamName: name, ServerStreams: true, Handler: func(srv any, ss grpc.ServerStream) error {
		return stream(srv.(*things), ss)
	}}
}

// The service of the test, as the generated code of a service would describe it: a unary method and a server stream for
// each kind of row: listed, public, and gateway-only.
var serviceDesc = grpc.ServiceDesc{
	ServiceName: "vcx.test.Things",
	HandlerType: (*thingsServer)(nil),
	Methods: []grpc.MethodDesc{
		unaryHandler("Unary", (*things).call),
		unaryHandler("Public", (*things).call),
		unaryHandler("System", (*things).call),
	},
	Streams: []grpc.StreamDesc{
		streamHandler("Stream", (*things).stream),
		streamHandler("PublicStream", (*things).stream),
		streamHandler("SystemStream", (*things).stream),
	},
}

var table = Table{
	service + "Unary":        {Callers: []labtls.Name{listed}},
	service + "Stream":       {Callers: []labtls.Name{listed}},
	service + "Public":       {Callers: []labtls.Name{listed, public}, Public: true},
	service + "PublicStream": {Callers: []labtls.Name{listed, public}, Public: true},
	service + "System":       {Callers: []labtls.Name{listed}, GatewayOnly: true},
	service + "SystemStream": {Callers: []labtls.Name{listed}, GatewayOnly: true},
}

// A lab is one server of the test behind the chains, and a connection to it as each process of the lab.
type lab struct {
	sessions map[string]bool
	seen     chan string
	address  string
	material map[labtls.Name]*labtls.Material
}

// start is a lab on the loopback, stopped when the test ends: the service of the test behind chains built from its
// table.
func start(t *testing.T) *lab {
	t.Helper()
	return serve(t, &serviceDesc, table, []labtls.Name{labtls.Accounts, listed, public})
}

// serve is a lab on the loopback, stopped when the test ends: the service given behind chains built from the table
// given, and a certificate for each process named, the accounts service's the one the server holds.
func serve(t *testing.T, desc *grpc.ServiceDesc, rows Table, names []labtls.Name) *lab {
	t.Helper()
	authority, err := labtls.NewAuthority()
	if err != nil {
		t.Fatalf("the authority: %v", err)
	}
	l := &lab{sessions: map[string]bool{"s-live": true}, seen: make(chan string, 8), material: map[labtls.Name]*labtls.Material{}}
	for _, name := range names {
		if l.material[name], err = authority.Issue(name); err != nil {
			t.Fatalf("%s's certificate: %v", name, err)
		}
	}
	verifier := NewVerifier([]byte(secret), func(_ context.Context, id string) (bool, error) { return l.sessions[id], nil })
	chains := NewChains(rows, []byte(internalToken), verifier)
	server := grpc.NewServer(grpc.Creds(credentials.NewTLS(labtls.ServerConfig(l.material[labtls.Accounts]))),
		grpc.ChainUnaryInterceptor(chains.Unary...), grpc.ChainStreamInterceptor(chains.Stream...))
	server.RegisterService(desc, &things{seen: l.seen})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("a listener on the loopback: %v", err)
	}
	go server.Serve(listener)
	t.Cleanup(server.Stop)
	l.address = listener.Addr().String()
	return l
}

// as is a connection to the lab with the certificate of a process.
func (l *lab) as(t *testing.T, name labtls.Name) *grpc.ClientConn {
	t.Helper()
	conn, err := grpc.NewClient(l.address, grpc.WithTransportCredentials(credentials.NewTLS(labtls.ClientConfig(l.material[name], labtls.Accounts))))
	if err != nil {
		t.Fatalf("a connection as %s: %v", name, err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// call makes one request, unary or stream, with the metadata given, and answers its status.
func call(ctx context.Context, conn *grpc.ClientConn, stream bool, method string) error {
	if !stream {
		return conn.Invoke(ctx, service+method, &commonv1.HealthRequest{}, &commonv1.HealthResponse{})
	}
	s, err := conn.NewStream(ctx, &grpc.StreamDesc{ServerStreams: true}, service+method)
	if err != nil {
		return err
	}
	return s.RecvMsg(&commonv1.HealthResponse{})
}
