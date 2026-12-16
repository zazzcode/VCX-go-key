//go:build e2e

package e2e

import (
	"crypto/tls"
	"slices"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	grpcpeer "google.golang.org/grpc/peer"
	"google.golang.org/protobuf/types/known/emptypb"
)

// healthMethod is Lab/Health by its name: a method that admits the certificate of the gateway alone, with the token of the
// run. Its request holds nothing, so an empty message is it.
const healthMethod = "/vcx.common.v1.Lab/Health"

// TestEveryHopIsTLS13AndNamesTheServiceItReaches: for each of the three services, a call made with the certificate of
// the gateway and the token of the run completes, and the peer the call saw says TLS 1.3 and names the service on its
// certificate. The calls the gateway itself makes complete, since the query of me is answered: orders and alerts are
// answered to the certificate of the gateway alone. And the record of the probe that waited for the services, admitted by
// grpc.health.v1 with the certificate of the launcher alone, holds each service's address on the loopback and no name.
func TestEveryHopIsTLS13AndNamesTheServiceItReaches(t *testing.T) {
	h := start(t)
	services := []labconfig.Service{labconfig.Accounts, labconfig.Trading, labconfig.Notifications}
	for _, service := range services {
		conn := h.connect(t, labtls.Gateway, service)
		var peer grpcpeer.Peer
		if err := conn.Invoke(h.asSystem(t.Context()), healthMethod, &emptypb.Empty{}, &emptypb.Empty{}, grpc.Peer(&peer)); err != nil {
			t.Errorf("the call with the certificate of the gateway to Lab/Health on %s does not complete: %v", service, err)
			_ = conn.Close()
			continue
		}
		if info, ok := peer.AuthInfo.(credentials.TLSInfo); !ok || info.State.Version != tls.VersionTLS13 ||
			!slices.Contains(info.State.PeerCertificates[0].DNSNames, labtls.Name(service).DNS()) {
			t.Errorf("the peer the call on %s saw is %+v, not a connection over TLS 1.3 whose certificate names %s", service, peer.AuthInfo, labtls.Name(service).DNS())
		}
		_ = conn.Close()
	}

	// The gateway's own calls complete: the query of me reaches the three services, orders and alerts among them.
	alice, ok := labdata.ByID("u-alice")
	if !ok {
		t.Fatal("the fake data has no alice")
	}
	if got := h.query(t, h.token(t, alice), me); len(got.Errors) != 0 {
		t.Errorf("the query of me through the gateway carries errors: %+v", got.Errors)
	}

	// The record of the probe: each service's address on the loopback, and no name.
	dialed, lookedUp := h.lab.Probe().Dialed(), h.lab.Probe().LookedUp()
	for _, service := range services {
		if !slices.Contains(dialed, h.lab.Addr(service)) {
			t.Errorf("the record of the probe does not hold the address of %s, %s: %q", service, h.lab.Addr(service), dialed)
		}
	}
	if off := launcher.OffLoopback(dialed, lookedUp); len(off) > 0 {
		t.Errorf("the record of the probe holds what is not the loopback's: %q", off)
	}
}
