package rpcauth

import "google.golang.org/grpc"

// Chains are a service's interceptor chains, in the order of service-communication section 7: Recover, CallerName,
// InternalToken, Identity. A service registers them with grpc.ChainUnaryInterceptor and grpc.ChainStreamInterceptor.
type Chains struct {
	Unary  []grpc.UnaryServerInterceptor
	Stream []grpc.StreamServerInterceptor
}

// NewChains builds the chains of a service over its table, the run's internal token and the verifier of its tokens.
func NewChains(table Table, internalToken []byte, verifier *Verifier) Chains {
	return Chains{
		Unary: []grpc.UnaryServerInterceptor{
			Recover, CallerName(table), InternalToken(internalToken, table), Identity(verifier, table),
		},
		Stream: []grpc.StreamServerInterceptor{
			RecoverStream, CallerNameStream(table), InternalTokenStream(internalToken, table), IdentityStream(verifier, table),
		},
	}
}
