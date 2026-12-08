package rpcauth

import (
	"bytes"
	"context"
	"log/slog"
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
	panicText      = "a secret of the stack: nobody@example.invalid"
	listed, public = labtls.Gateway, labtls.Launcher
)

// A thingsServer is what the service's handlers are methods of, as a generated service's interface is.
type thingsServer interface {
	call(ctx context.Context, method string) (*commonv1.HealthResponse, error)
	stream(method string, ss grpc.ServerStream) error
}

// things is the service of the test: it answers, or tells what it saw of its caller, or panics.
type things struct{ seen chan string }

func (s *things) call(ctx context.Context, method string) (*commonv1.HealthResponse, error) {
	if method == "Panic" {
		panic(panicText)
	}
	s.seen <- describe(ctx)
	return &commonv1.HealthResponse{}, nil
}

func (s *things) stream(method string, ss grpc.ServerStream) error {
	if method == "PanicStream" {
		panic(panicText)
	}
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

func unaryHandler(method string) func(any, context.Context, func(any) error, grpc.UnaryServerInterceptor) (any, error) {
	return func(srv any, ctx context.Context, dec func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		in := new(commonv1.HealthRequest)
		if err := dec(in); err != nil {
			return nil, err
		}
		if interceptor == nil {
			return srv.(*things).call(ctx, method)
		}
		info := &grpc.UnaryServerInfo{Server: srv, FullMethod: service + method}
		return interceptor(ctx, in, info, func(ctx context.Context, _ any) (any, error) { return srv.(*things).call(ctx, method) })
	}
}

func streamHandler(method string) grpc.StreamHandler {
	return func(srv any, ss grpc.ServerStream) error { return srv.(*things).stream(method, ss) }
}

// The service of the test, as the generated code of a service would describe it: two unary methods and two streams for
// each kind of row, and one without a row.
var serviceDesc = grpc.ServiceDesc{
	ServiceName: "vcx.test.Things",
	HandlerType: (*thingsServer)(nil),
	Methods: []grpc.MethodDesc{
		{MethodName: "Unary", Handler: unaryHandler("Unary")},
		{MethodName: "Public", Handler: unaryHandler("Public")},
		{MethodName: "System", Handler: unaryHandler("System")},
		{MethodName: "Panic", Handler: unaryHandler("Panic")},
		{MethodName: "Orphan", Handler: unaryHandler("Orphan")},
	},
	Streams: []grpc.StreamDesc{
		{StreamName: "Stream", Handler: streamHandler("Stream"), ServerStreams: true},
		{StreamName: "PublicStream", Handler: streamHandler("PublicStream"), ServerStreams: true},
		{StreamName: "SystemStream", Handler: streamHandler("SystemStream"), ServerStreams: true},
		{StreamName: "PanicStream", Handler: streamHandler("PanicStream"), ServerStreams: true},
		{StreamName: "OrphanStream", Handler: streamHandler("OrphanStream"), ServerStreams: true},
	},
}

var table = Table{
	service + "Unary":        {Callers: []labtls.Name{listed}},
	service + "Stream":       {Callers: []labtls.Name{listed}},
	service + "Public":       {Callers: []labtls.Name{listed, public}, Public: true},
	service + "PublicStream": {Callers: []labtls.Name{listed, public}, Public: true},
	service + "System":       {Callers: []labtls.Name{listed}, GatewayOnly: true},
	service + "SystemStream": {Callers: []labtls.Name{listed}, GatewayOnly: true},
	service + "Panic":        {Callers: []labtls.Name{listed}},
	service + "PanicStream":  {Callers: []labtls.Name{listed}},
}

// A lab is one server of the test behind the chains, and a connection to it as each process of the lab.
type lab struct {
	sessions map[string]bool
	seen     chan string
	logs     *bytes.Buffer
	address  string
	material map[labtls.Name]*labtls.Material
}

// start is a lab on the loopback, stopped when the test ends, and the logger of its handlers kept in a buffer.
func start(t *testing.T) *lab {
	t.Helper()
	authority, err := labtls.NewAuthority()
	if err != nil {
		t.Fatalf("the authority: %v", err)
	}
	l := &lab{sessions: map[string]bool{"s-live": true}, seen: make(chan string, 8), logs: &bytes.Buffer{}, material: map[labtls.Name]*labtls.Material{}}
	for _, name := range []labtls.Name{labtls.Accounts, listed, public, labtls.Tool} {
		if l.material[name], err = authority.Issue(name); err != nil {
			t.Fatalf("%s's certificate: %v", name, err)
		}
	}
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(l.logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	verifier := NewVerifier([]byte(secret), func(_ context.Context, id string) (bool, error) { return l.sessions[id], nil })
	chains := NewChains(table, []byte(internalToken), verifier)
	server := grpc.NewServer(grpc.Creds(credentials.NewTLS(labtls.ServerConfig(l.material[labtls.Accounts]))),
		grpc.ChainUnaryInterceptor(chains.Unary...), grpc.ChainStreamInterceptor(chains.Stream...))
	server.RegisterService(&serviceDesc, &things{seen: l.seen})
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
