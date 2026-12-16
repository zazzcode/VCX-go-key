//go:build e2e

// Package e2e is the end-to-end suite: the lab as four processes, started by the lab's own start and stopped by each
// test at its end. Every file carries the tag e2e, so that `go test ./...` of the root module does not run them and
// `GOWORK=off go test -tags e2e ./tests/e2e/...` does. No test runs in parallel with another: each has the lab.
//
// The suite imports no service's module and no generated client of a service. A direct call is made by a method's name.
package e2e

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"github.com/zazzcode/VCX-go/tests/labharness"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

// internalHeader is the metadata that marks a call as the system's, with the token of the run.
const internalHeader = "x-internal-token"

// A harness is the lab under one test, and the ways a test calls into it.
type harness struct {
	lab      *labharness.Harness // the lab under the test: its start, its token and its stop check, of one home
	record   *labnet.Recorder    // the harness's own outbound record: every dial its clients and its probes made
	dialer   *labnet.Dialer      // reaches the lab's four addresses alone, and writes each dial to the record
	client   *http.Client        // to the gateway, through the dialer
	internal string              // the token of the system, for a call the gateway makes as the system
}

// start starts the lab on ports nothing holds, and registers the stop check at the test's end: the lab's, which the
// package labharness holds and registers, and the check of the outbound record of the harness, which is this suite's alone.
// The record is read after the lab has stopped.
func start(t *testing.T) *harness {
	t.Helper()
	h := &harness{}
	// The cleanups of a test run last registered first, and labharness.Start registers the lab's stop check: so the check
	// of the record is registered here, before the lab starts, and it runs after the lab has stopped. The record is read
	// as it stands at stop. This comes before the recorder is made: where a test ends in between, the recorder is never
	// made, and recordCheck reads nothing.
	t.Cleanup(func() { h.recordCheck(t) })
	h.lab = labharness.Start(t)
	h.internal = string(h.lab.Run.InternalToken())
	var addresses []string
	for _, service := range labconfig.Services() {
		addresses = append(addresses, h.lab.Addr(service))
	}
	origins, err := labnet.OriginsOf(addresses...)
	if err != nil {
		t.Fatal(err)
	}
	h.record = labnet.NewRecorder()
	h.dialer = h.record.Dialer(origins...)
	gateway, err := labnet.OriginsOf(h.lab.Addr(labconfig.Gateway))
	if err != nil {
		t.Fatal(err)
	}
	h.client = labnet.Guarded(h.record, gateway...)
	return h
}

// recordCheck fails the test when the outbound record of the harness holds an address that is not on the loopback or a
// name that was looked up. It is the end-to-end suite's alone: the stop of the lab, the engines it started and its two
// folders are read by the stop check of the package labharness. It runs after that stop check, as start says.
//
// It reads nothing when no recorder was made. The harness's clients and probes dial through that recorder alone, and
// each of them is made after it: where it was never made, no dial of the harness's happened, and there is nothing to read.
func (h *harness) recordCheck(t *testing.T) {
	t.Helper()
	if h.record == nil {
		return
	}
	if off := launcher.OffLoopback(h.record.Dialed(), h.record.LookedUp()); len(off) > 0 {
		t.Errorf("the outbound record of the harness holds what is not the loopback's: %q", off)
	}
}

// stop stops one process of the lab, the name on its certificate, as a test asks for a service to be down.
func (h *harness) stop(t *testing.T, service labconfig.Service) {
	t.Helper()
	if err := h.lab.Process(labtls.Name(service)).Stop(t.Context()); err != nil {
		t.Fatalf("stopping %s: %v", service, err)
	}
}

// token is a session token for a user of the fake data, as a service of the lab signs one, signed with the secret of the
// run: the lab's harness mints it.
func (h *harness) token(t *testing.T, user labdata.User) string {
	t.Helper()
	return h.lab.Token(t, user)
}

// An answer is a GraphQL answer: its data, and its errors, each on the path it is at, with its code.
type answer struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Path       []string       `json:"path"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

// query asks the gateway a query, with a caller's token or without one, and answers what it answered. A status other
// than 200 ends the test: it is not an answer of the lab.
func (h *harness) query(t *testing.T, token, query string) answer {
	t.Helper()
	status, body := h.call(t, http.MethodPost, "/graphql", token, fmt.Sprintf(`{"query":%q}`, query))
	if status != http.StatusOK {
		t.Fatalf("POST /graphql answered %d: %s", status, body)
	}
	var got answer
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("POST /graphql answered what does not read as an answer: %v\n%s", err, body)
	}
	return got
}

// call makes a request to the gateway through the harness's client, with a body or without, and answers its status and
// its body.
func (h *harness) call(t *testing.T, method, path, token, body string) (int, []byte) {
	t.Helper()
	var held io.Reader
	if body != "" {
		held = strings.NewReader(body)
	}
	request, err := http.NewRequestWithContext(t.Context(), method, h.lab.URL()+path, held)
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := h.client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("%s %s: reading the body: %v", method, path, err)
	}
	return response.StatusCode, got
}

// connect is a client connection to a service with a certificate of the run, name being the name on that certificate:
// gateway, launcher or tool. It is made through the harness's dialer, and is the test's to close.
func (h *harness) connect(t *testing.T, name labtls.Name, service labconfig.Service) *grpc.ClientConn {
	t.Helper()
	material, err := h.lab.Run.Material(name)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := grpc.NewClient(h.lab.Addr(service),
		grpc.WithTransportCredentials(credentials.NewTLS(labtls.ClientConfig(material, labtls.Name(service)))),
		grpc.WithContextDialer(h.dial),
	)
	if err != nil {
		t.Fatal(err)
	}
	return conn
}

// dial connects to the address it is given and to no other: through the harness's dialer, which reaches the lab's
// addresses alone.
func (h *harness) dial(ctx context.Context, address string) (net.Conn, error) {
	return h.dialer.DialContext(ctx, "tcp", address)
}

// asSystem marks a call as the system's: the token of the run in the metadata, as the gateway sends it.
func (h *harness) asSystem(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, internalHeader, h.internal)
}
