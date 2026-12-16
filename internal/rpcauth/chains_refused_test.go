// key-only: internal/rpcauth/chains_refused_test.go

package rpcauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/zazzcode/VCX-go/internal/labtls"
	commonv1 "github.com/zazzcode/VCX-go/proto/common/v1"
)

// signed makes a token: a JWT by the method and the key given, or by hand when the method is none.
func signed(t *testing.T, method string, key any, claims map[string]any) string {
	t.Helper()
	if method != "none" {
		token, err := jwt.NewWithClaims(jwt.GetSigningMethod(method), jwt.MapClaims(claims)).SignedString(key)
		if err != nil {
			t.Fatalf("a token signed with %s: %v", method, err)
		}
		return token
	}
	part := func(v any) string {
		text, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(text)
	}
	return part(map[string]string{"alg": "none", "typ": "JWT"}) + "." + part(claims) + "."
}

func TestTheChainsRefuseAndAdmit(t *testing.T) {
	// The chains of a service, over mutual TLS, unary and stream alike. A row of the table for each thing the
	// chains decide: the certificate, the internal token, the caller's token, and a handler's panic.
	l := startRefused(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("a key for RS256: %v", err)
	}
	now := time.Now()
	live := map[string]any{"sub": "u-alice", "sid": "s-live", "role": "USER", "iat": now.Unix(), "exp": now.Add(time.Hour).Unix()}
	with := func(edit func(map[string]any)) map[string]any {
		claims := map[string]any{}
		for k, v := range live {
			claims[k] = v
		}
		edit(claims)
		return claims
	}
	bearer := func(method string, key any, claims map[string]any) metadata.MD {
		return metadata.Pairs("authorization", "Bearer "+signed(t, method, key, claims))
	}
	valid := bearer("HS256", []byte(secret), live)
	system := metadata.Pairs(InternalTokenHeader, internalToken)

	type ask struct {
		what          string
		conn          *grpc.ClientConn
		unary, stream string
		md            metadata.MD
		code          codes.Code
		handlerSees   string
	}
	asks := []ask{
		{"a valid token", l.as(t, labtls.Gateway), "Unary", "Stream", valid, codes.OK, "u-alice"},
		{"no token", l.as(t, labtls.Gateway), "Unary", "Stream", nil, codes.Unauthenticated, ""},
		{"a token signed with none", l.as(t, labtls.Gateway), "Unary", "Stream", bearer("none", nil, live), codes.Unauthenticated, ""},
		{"a token signed with RS256", l.as(t, labtls.Gateway), "Unary", "Stream", bearer("RS256", key, live), codes.Unauthenticated, ""},
		{"a token signed with another secret", l.as(t, labtls.Gateway), "Unary", "Stream", bearer("HS256", []byte("another secret of thirty-two bytes"), live), codes.Unauthenticated, ""},
		{"an expired token", l.as(t, labtls.Gateway), "Unary", "Stream", bearer("HS256", []byte(secret), with(func(c map[string]any) { c["exp"] = now.Add(-time.Hour).Unix() })), codes.Unauthenticated, ""},
		{"a token with no expiry", l.as(t, labtls.Gateway), "Unary", "Stream", bearer("HS256", []byte(secret), with(func(c map[string]any) { delete(c, "exp") })), codes.Unauthenticated, ""},
		{"a token of a revoked session", l.as(t, labtls.Gateway), "Unary", "Stream", bearer("HS256", []byte(secret), with(func(c map[string]any) { c["sid"] = "s-revoked" })), codes.Unauthenticated, ""},
		{"a public method, no token asked", l.as(t, labtls.Gateway), "Public", "PublicStream", nil, codes.OK, "nobody"},
		{"a public method, the launcher", l.as(t, labtls.Launcher), "Public", "PublicStream", nil, codes.OK, "nobody"},
		{"a method asking a token, a certificate its row does not list: the launcher", l.as(t, labtls.Launcher), "Unary", "Stream", valid, codes.PermissionDenied, ""},
		{"a method asking a token, a certificate its row does not list: the tool", l.as(t, labtls.Tool), "Unary", "Stream", valid, codes.PermissionDenied, ""},
		{"a method with no row", l.as(t, labtls.Gateway), "Orphan", "OrphanStream", valid, codes.PermissionDenied, ""},
		{"a gateway-only method with a token and no internal token", l.as(t, labtls.Gateway), "System", "SystemStream", valid, codes.PermissionDenied, ""},
		{"a gateway-only method with a wrong internal token", l.as(t, labtls.Gateway), "System", "SystemStream", metadata.Join(valid, metadata.Pairs(InternalTokenHeader, "not the run's")), codes.PermissionDenied, ""},
		{"a gateway-only method with the run's internal token", l.as(t, labtls.Gateway), "System", "SystemStream", system, codes.OK, "nobody as the system"},
		{"a handler that panics", l.as(t, labtls.Gateway), "Panic", "PanicStream", valid, codes.Internal, ""},
	}
	want := map[codes.Code]refusal{codes.Unauthenticated: unauthenticated, codes.PermissionDenied: forbidden, codes.Internal: internal}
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
			if status.Code(err) != a.code {
				t.Errorf("%s: %v was answered; %s was expected", what, err, a.code)
				continue
			}
			if a.code == codes.OK {
				select {
				case seen := <-l.seen:
					if seen != a.handlerSees {
						t.Errorf("%s: the handler sees %q; %q was expected", what, seen, a.handlerSees)
					}
				case <-time.After(10 * time.Second):
					t.Errorf("%s: the handler ran and said nothing", what)
				}
				continue
			}
			st := status.Convert(err)
			var detail *commonv1.ErrorDetail
			for _, d := range st.Details() {
				detail, _ = d.(*commonv1.ErrorDetail)
			}
			r := want[a.code]
			if detail == nil || detail.StatusCode != r.status || detail.Code != r.name || st.Message() != r.message {
				t.Errorf("%s: answered without the lab's detail: %v, %+v", what, st, detail)
			}
			if strings.Contains(st.Message(), panicText) {
				t.Errorf("%s: the answer carries the panic", what)
			}
		}
	}
	if text := l.logs.String(); !strings.Contains(text, panicText) || !strings.Contains(text, "runtime/debug.Stack") {
		t.Errorf("the panic was not logged with its stack: %q", text)
	}
	if text := l.logs.String(); strings.Contains(text, "the run's internal token") && !strings.Contains(text, "a handler panicked") {
		t.Errorf("the log holds what it should not: %q", text)
	}
	select {
	case seen := <-l.seen:
		t.Errorf("a handler ran for a refused call, and saw %q", seen)
	default:
	}
}

func TestTheInternalTokenIsComparedInConstantTime(t *testing.T) {
	// asSystem is written against a comparison of the header with ==. Its own source is read, in internal.go: the
	// comparison is subtle.ConstantTimeCompare's, and the header is compared with nothing else.
	source, err := os.ReadFile("internal.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(source)
	if !strings.Contains(text, "subtle.ConstantTimeCompare([]byte(values[0]), token) == 1") {
		t.Errorf("the internal token is not compared with subtle.ConstantTimeCompare")
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "values[0]") && (strings.Contains(line, "values[0] == ") || strings.Contains(line, "string(token) ==")) {
			t.Errorf("the header is compared with ==: %s", line)
		}
	}
}
