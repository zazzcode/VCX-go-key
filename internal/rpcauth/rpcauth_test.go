package rpcauth

import (
	"context"
	"fmt"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labtls"
)

func TestTheChainsAdmit(t *testing.T) {
	// The chains of a service, over mutual TLS, unary and stream alike, answering entitled callers.
	l := start(t)
	now := time.Now()
	token, err := Issue([]byte(secret), &Claims{
		Subject:   "u-alice",
		Session:   "s-live",
		Role:      "USER",
		ExpiresAt: now.Add(time.Hour),
	}, now)
	if err != nil {
		t.Fatalf("Issue: %v", err)
	}
	valid := metadata.Pairs("authorization", "Bearer "+token)
	system := metadata.Pairs(InternalTokenHeader, internalToken)

	type ask struct {
		what          string
		conn          *grpc.ClientConn
		unary, stream string
		md            metadata.MD
		handlerSees   string
	}
	asks := []ask{
		{"a valid token", l.as(t, labtls.Gateway), "Unary", "Stream", valid, "u-alice"},
		{"a public method, no token asked", l.as(t, labtls.Gateway), "Public", "PublicStream", nil, "nobody"},
		{"a public method, the launcher", l.as(t, labtls.Launcher), "Public", "PublicStream", nil, "nobody"},
		{"a gateway-only method with the run's internal token", l.as(t, labtls.Gateway), "System", "SystemStream", system, "nobody as the system"},
	}
	for _, a := range asks {
		for _, stream := range []bool{false, true} {
			method, kind := a.unary, "unary"
			if stream {
				method, kind = a.stream, "stream"
			}
			ctx := context.Background()
			if len(a.md) > 0 {
				ctx = metadata.NewOutgoingContext(ctx, a.md)
			}
			err := call(ctx, a.conn, stream, method)
			what := fmt.Sprintf("%s, %s", a.what, kind)
			if status.Code(err) != codes.OK {
				t.Errorf("%s: %v was answered; %s was expected", what, err, codes.OK)
				continue
			}
			select {
			case seen := <-l.seen:
				if seen != a.handlerSees {
					t.Errorf("%s: the handler sees %q; %q was expected", what, seen, a.handlerSees)
				}
			case <-time.After(10 * time.Second):
				t.Errorf("%s: the handler ran and said nothing", what)
			}
		}
	}
}
