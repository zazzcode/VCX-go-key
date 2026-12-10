//go:build e2e

// Package e2e is the end-to-end suite: the lab as four processes, started by the lab's own start and stopped by each
// test at its end. Every file carries the tag e2e, so that `go test ./...` of the root module does not run them and
// `GOWORK=off go test -tags e2e ./tests/e2e/...` does. No test runs in parallel with another: each has the lab.
//
// The suite imports no service's module and no generated client of a service. A direct call is made by a method's name.
package e2e

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labdata"
	"github.com/zazzcode/VCX-go/internal/labnet"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"github.com/zazzcode/VCX-go/tools/start/labstart"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

// internalHeader is the metadata that marks a call as the system's, with the token of the run.
const internalHeader = "x-internal-token"

// A harness is the lab under one test, and the ways a test calls into it.
type harness struct {
	lab      *labstart.Lab
	record   *labnet.Recorder // the harness's own outbound record: every dial its clients and its probes made
	dialer   *labnet.Dialer   // reaches the lab's four addresses alone, and writes each dial to the record
	client   *http.Client     // to the gateway, through the dialer
	folder   string           // the test's own temporary folder, where the run's directory is made
	internal string           // the token of the system, for a call the gateway makes as the system
	engines  []int            // the process ids of the engines the run started
	dir      string           // the run's directory
}

// start starts the lab on ports nothing holds, and registers the stop check at the test's end.
func start(t *testing.T) *harness {
	t.Helper()
	// The run's directory is made in a folder of the test's own, short by its name and nowhere else: a socket of MySQL's
	// is named under that directory, and its path is limited to 104 characters.
	folder, err := os.MkdirTemp("", "lab-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(folder) })
	h := &harness{folder: folder}
	// TMPDIR is that folder from here to the test's end, in this process and in each one it starts.
	t.Setenv("TMPDIR", folder)
	if os.TempDir() != folder {
		t.Fatalf("with TMPDIR %q os.TempDir() is %q, not the folder of the test", folder, os.TempDir())
	}
	ports, err := labstart.PortsNothingHolds()
	if err != nil {
		t.Fatal(err)
	}
	// What the processes write goes to the test's error stream, which the go command shows for a test that fails.
	if h.lab, err = labstart.Start(t.Context(), labstart.Options{Ports: ports, Out: os.Stderr}); err != nil {
		t.Fatalf("the lab did not start: %v", err)
	}
	t.Cleanup(func() { h.stopCheck(t) })
	h.dir = h.lab.Run.Dir()
	h.internal = string(h.lab.Run.InternalToken())
	for _, instance := range h.lab.Engines {
		h.engines = append(h.engines, instance.Pid())
	}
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

// stopCheck is the stop check, run at the end of every test. It fails the test when the stop of the lab answers an error
// (a process that had to be killed, one that ended by itself, a record missing or off the loopback); when an engine the
// run started is still alive, read by its process id and not by its name, since the engines of another lab may run on
// the machine; when the run's directory or the folder of the test holds anything; or when the outbound record of the
// harness holds an address that is not on the loopback or a name that was looked up.
func (h *harness) stopCheck(t *testing.T) {
	t.Helper()
	// A context of its own: the one of the test has ended by the time its cleanups run.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	if err := h.lab.Stop(ctx); err != nil {
		t.Errorf("the stop of the lab answered: %v", err)
	}
	for _, pid := range h.engines {
		if alive(pid) {
			t.Errorf("an engine the run started, pid %d, is alive after the stop", pid)
		}
	}
	for _, folder := range []string{h.dir, h.folder} {
		entries, _ := os.ReadDir(folder)
		if len(entries) > 0 {
			t.Errorf("after the stop %s holds %d entries, the first being %q", folder, len(entries), nameOf(entries[0]))
		}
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

// token is a session token for a user of the fake data, as a service of the lab signs one: HS256 over the caller's
// identifier, session and role, the moment it was made and the moment it ends, signed with the secret of the run. The
// header is the one the library a service signs with writes: the algorithm and the type.
func (h *harness) token(t *testing.T, user labdata.User) string {
	t.Helper()
	session := make([]byte, 16)
	if _, err := rand.Read(session); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	claims := fmt.Sprintf(`{"sub":%q,"sid":%q,"role":%q,"iat":%d,"exp":%d}`, user.ID, hex.EncodeToString(session), user.Role, now.Unix(), now.Add(12*time.Hour).Unix())
	signing := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." + base64.RawURLEncoding.EncodeToString([]byte(claims))
	mac := hmac.New(sha256.New, h.lab.Run.JWTSecret())
	_, _ = mac.Write([]byte(signing))
	return signing + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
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

// alive says whether a process is: its pid still answers.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// nameOf is an entry's name, with a slash when it is a directory.
func nameOf(entry os.DirEntry) string {
	if entry.IsDir() {
		return entry.Name() + "/"
	}
	return entry.Name()
}
