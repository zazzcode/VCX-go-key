package rpcauth

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/peer"

	"github.com/zazzcode/VCX-go/internal/labtls"
)

// A Rule is one method's row in a service's table: who may call it, and what it asks of them.
type Rule struct {
	Callers     []labtls.Name // the certificates that may call the method; none means no caller
	GatewayOnly bool          // the call must carry the run's internal token
	Public      bool          // no token is asked of the caller
}

// A Table is a service's caller table, by full method name, "/vcx.accounts.v1.Accounts/CurrentUser". A method with no
// row may be called by no one.
type Table map[string]Rule

// Caller is the name on the certificate the listener verified for a call. A call without a verified certificate names
// no caller.
func Caller(ctx context.Context) (labtls.Name, error) {
	peer, ok := peer.FromContext(ctx)
	if !ok || peer.AuthInfo == nil || peer.AuthInfo.AuthType() != "tls" {
		return "", unauthenticated.detailed()
	}
	state, ok := peer.AuthInfo.(credentials.TLSInfo)
	if !ok || len(state.State.VerifiedChains) == 0 || len(state.State.PeerCertificates) == 0 {
		return "", unauthenticated.detailed()
	}
	return labtls.Caller(state.State.PeerCertificates[0])
}

// admissible says whether the caller of a context may call the method, by the table. It is where CallerName takes
// the decision. The name is read from the verified certificate and not from anything the caller sent; a method without
// a row, and a name the row does not list, are refused.
func admissible(ctx context.Context, table Table) error {
	stream := grpc.ServerTransportStreamFromContext(ctx)
	if stream == nil {
		return forbidden.detailed()
	}
	caller, err := Caller(ctx)
	if err != nil {
		return err
	}
	for _, name := range table[stream.Method()].Callers {
		if name == caller {
			return nil
		}
	}
	return forbidden.detailed()
}

// CallerName refuses a call from a certificate the method's row does not list.
func CallerName(table Table) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if err := admissible(ctx, table); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// CallerNameStream is CallerName for a stream's handler.
func CallerNameStream(table Table) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		if err := admissible(ss.Context(), table); err != nil {
			return err
		}
		return handler(srv, ss)
	}
}
