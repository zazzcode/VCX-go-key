// Package server builds the service's gRPC server: its listener, the interceptor chains over the caller table, and the
// services registered on it.
package server

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/rpcauth"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
	tradingv1 "github.com/zazzcode/VCX-go/proto/trading/v1"
)

// table is the service's caller table: who may call each method, and what the call asks of them. The health probe is the
// launcher's alone and asks for no token. The lab's two calls are the gateway's alone, and each asks for the run's
// token. The service's own RPC is the gateway's, and asks for no token: the markets are public, as in the first lab.
// A method with no row, and a name a row does not list, are refused.
var table = rpcauth.Table{
	"/grpc.health.v1.Health/Check":             {Callers: []labtls.Name{labtls.Launcher}, Public: true},
	"/grpc.health.v1.Health/Watch":             {Callers: []labtls.Name{labtls.Launcher}, Public: true},
	"/vcx.common.v1.Lab/Health":                {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
	"/vcx.common.v1.Lab/Reset":                 {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
	"/vcx.trading.v1.Trading/ListMarkets":      {Callers: []labtls.Name{labtls.Gateway}, Public: true},
	"/vcx.trading.v1.Trading/UserOrders":       {Callers: []labtls.Name{labtls.Gateway}, GatewayOnly: true},
	"/vcx.trading.v1.Trading/MyOrders":         {Callers: []labtls.Name{labtls.Gateway}},
	"/vcx.trading.v1.Trading/GetOrder":         {Callers: []labtls.Name{labtls.Gateway}},
	"/vcx.trading.v1.Trading/OrderByReference": {Callers: []labtls.Name{labtls.Gateway}},
	"/vcx.trading.v1.Trading/OrderLookup":      {Callers: []labtls.Name{labtls.Gateway}},
	"/vcx.trading.v1.Trading/ListTrades":       {Callers: []labtls.Name{labtls.Gateway}, Public: true},
	"/vcx.trading.v1.Trading/TradesNamed":      {Callers: []labtls.Name{labtls.Gateway}, Public: true},
	"/vcx.trading.v1.Trading/TradeHistory":     {Callers: []labtls.Name{labtls.Gateway}},
	"/vcx.trading.v1.Trading/SearchMarkets":    {Callers: []labtls.Name{labtls.Gateway}, Public: true},
}

// Options are what the server is built with.
type Options struct {
	// Material is the service's own: its certificate and key, and the run's authority.
	Material *labtls.Material
	// InternalToken is the run's token of the system, asked of each method the table keeps to the gateway.
	InternalToken []byte
	// Verifier reads the tokens the service's callers present.
	Verifier *rpcauth.Verifier
	// Trading is the service's own handlers, and Lab answers the lab's two calls.
	Trading tradingv1.TradingServer
	Lab     commonv1.LabServer
}

// New is the service's gRPC server. Every caller gives a certificate the run's authority signed, over TLS 1.3 at the
// least. Each call passes, in order: Recover, which turns a panic into Internal; the caller's name against the table; the
// run's token, where the method asks for it; and the caller's own token, where the method asks for one; on a stream as
// on a unary call. The server holds grpc-go's own limits on what it receives. Three services are registered on it and
// no other: the service's own, the lab's and health.
func New(o Options) *grpc.Server {
	chains := rpcauth.NewChains(table, o.InternalToken, o.Verifier)
	server := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(labtls.ServerConfig(o.Material))),
		grpc.ChainUnaryInterceptor(chains.Unary...),
		grpc.ChainStreamInterceptor(chains.Stream...),
	)
	grpc_health_v1.RegisterHealthServer(server, health.NewServer())
	commonv1.RegisterLabServer(server, o.Lab)
	tradingv1.RegisterTradingServer(server, o.Trading)
	return server
}
