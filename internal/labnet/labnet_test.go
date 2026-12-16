package labnet

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"sync/atomic"
	"testing"
)

// counting is a listener that counts the connections it hands out.
type counting struct {
	net.Listener
	accepted atomic.Int32
}

func (l *counting) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err == nil {
		l.accepted.Add(1)
	}
	return conn, err
}

// A receiver is a listener on the loopback, on a free port, with its origin and its address as a URL.
type receiver struct {
	origin   Origin
	address  string
	listener *counting
}

// listen starts a receiver on the loopback, closed when the test ends. With no handler, it answers 200 to whatever it gets.
func listen(t *testing.T, handler http.HandlerFunc) *receiver {
	t.Helper()
	if handler == nil {
		handler = func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("a listener on the loopback: %v", err)
	}
	counted := &counting{Listener: ln}
	srv := &httptest.Server{Listener: counted, Config: &http.Server{Handler: handler}}
	srv.Start()
	t.Cleanup(srv.Close)
	return &receiver{origin: Origin{IP: netip.MustParseAddr("127.0.0.1"), Port: uint16(ln.Addr().(*net.TCPAddr).Port)},
		address: srv.URL, listener: counted}
}

func TestGuardedReachesTheOriginGiven(t *testing.T) {
	given := listen(t, nil)
	record := NewRecorder()
	client := Guarded(record, given.origin)
	response, err := client.Get(given.address)
	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("the origin given was not reached: %v, %v", err, response)
	}
	response.Body.Close()
	u, err := url.Parse(given.address)
	if err != nil {
		t.Fatal(err)
	}
	wantDialed := []string{net.JoinHostPort(u.Hostname(), u.Port())}
	if !slices.Equal(record.Dialed(), wantDialed) {
		t.Errorf("the record holds the dials %v; %v was expected", record.Dialed(), wantDialed)
	}
	if n := len(record.LookedUp()); n != 0 {
		t.Errorf("a literal address is looked up nowhere; the record holds %d lookups", n)
	}
	if n := given.listener.accepted.Load(); n != 1 {
		t.Errorf("the receiver was connected to %d times; once, by the origin given", n)
	}
}

func TestOriginsAreAddressesWithAPort(t *testing.T) {
	list, err := ParseOrigins([]string{"http://127.0.0.1:4010", "https://[::1]:8443"})
	if err != nil || len(list) != 2 || list[0].String() != "127.0.0.1:4010" || list[1].String() != "[::1]:8443" {
		t.Errorf("ParseOrigins: %v, %v", list, err)
	}
	for _, text := range []string{"http://localhost:4010", "ftp://127.0.0.1:21", "127.0.0.1:4010", "http://127.0.0.1", "http://127.0.0.1:70000", ""} {
		if _, err := ParseOrigins([]string{text}); err == nil {
			t.Errorf("%q is read as an origin, and names none", text)
		}
	}
	own, err := OriginsOf("127.0.0.1:3101", "127.0.0.1:3102")
	if err != nil || len(own) != 2 || own[1].String() != "127.0.0.1:3102" {
		t.Errorf("OriginsOf: %v, %v", own, err)
	}
}
