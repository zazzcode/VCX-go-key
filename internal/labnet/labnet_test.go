package labnet

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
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

func TestGuardedReachesOnlyTheOriginsGiven(t *testing.T) {
	// The baseline of service-communication section 10, decided on the address actually dialed: the origin given, and no
	// other, the loopback's other ports and the lab's own among them; a private address, a link-local one, the unspecified
	// one, and a public one that nobody allowed. A refused dial connects to nothing.
	given := listen(t, nil)
	record := NewRecorder()
	client := Guarded(record, given.origin)
	cases := []struct {
		what, url string
		reached   bool
	}{
		{"the origin given", given.address, true},
		{"the loopback on another port", "http://127.0.0.1:3102/", false},
		{"a private address", "http://10.0.0.1:8080/", false},
		{"a private address of the other range", "http://192.168.1.1:8080/", false},
		{"a link-local address", "http://169.254.169.254:80/latest/meta-data/", false},
		{"a link-local address, IPv6", "http://[fe80::1]:80/", false},
		{"the unspecified address", "http://0.0.0.0:8080/", false},
		{"a public address", "http://93.184.216.34:80/", false},
	}
	var dialed []string
	for _, c := range cases {
		response, err := client.Get(c.url)
		switch {
		case c.reached && (err != nil || response.StatusCode != http.StatusOK):
			t.Errorf("%s: not reached: %v, %v", c.what, err, response)
		case !c.reached && !errors.Is(err, ErrBlocked):
			t.Errorf("%s: the refusal is %v, not ErrBlocked", c.what, err)
		}
		if response != nil && response.Body != nil {
			response.Body.Close()
		}
		u, err := url.Parse(c.url)
		if err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		dialed = append(dialed, net.JoinHostPort(u.Hostname(), u.Port()))
	}
	if !slices.Equal(record.Dialed(), dialed) {
		t.Errorf("the record holds the dials %v; %v was expected", record.Dialed(), dialed)
	}
	if n := len(record.LookedUp()); n != 0 {
		t.Errorf("a literal address is looked up nowhere; the record holds %d lookups", n)
	}
	if n := given.listener.accepted.Load(); n != 1 {
		t.Errorf("the receiver was connected to %d times; once, by the origin given", n)
	}
}

func TestTheDecisionIsTakenOnTheAddressDialed(t *testing.T) {
	// The decision of control without a network. A name whose
	// first answer is a public address, which a guard on the lookup would let through, and whose second is a receiver of
	// the lab on the loopback. The client asks once, and decides where it dials: the public address is no origin, so the
	// dial is refused there; the receiver is never reached, and the second answer is never asked for.
	receiver := listen(t, nil)
	record := NewRecorder()
	dialer := record.Dialer(receiver.origin)
	answers := [][]netip.Addr{{netip.MustParseAddr("93.184.216.34")}, {receiver.origin.IP}}
	asked := 0
	dialer.lookup = func(_ context.Context, host string) ([]netip.Addr, error) {
		if asked >= len(answers) {
			return nil, errors.New("asked once more than the answers there are")
		}
		asked++
		return answers[asked-1], nil
	}
	port := strconv.Itoa(int(receiver.origin.Port))
	_, err := guarded(dialer).Get("http://avatar.example:" + port + "/")
	if !errors.Is(err, ErrBlocked) {
		t.Errorf("the dial was not refused on the address dialed: %v", err)
	}
	if asked != 1 {
		t.Errorf("the name was looked up %d times; once", asked)
	}
	if n := receiver.listener.accepted.Load(); n != 0 {
		t.Errorf("the receiver was connected to %d times; never", n)
	}
	if want := []string{"93.184.216.34:" + port}; !slices.Equal(record.Dialed(), want) {
		t.Errorf("the record holds the dials %v; %v was expected", record.Dialed(), want)
	}
	if want := []string{"avatar.example:" + port}; !slices.Equal(record.LookedUp(), want) {
		t.Errorf("the record holds the lookups %v; %v was expected", record.LookedUp(), want)
	}

	// The same name answering the receiver first: it is an origin, so the request reaches it.
	other := listen(t, nil)
	record = NewRecorder()
	dialer = record.Dialer(other.origin)
	dialer.lookup = func(context.Context, string) ([]netip.Addr, error) { return []netip.Addr{other.origin.IP}, nil }
	response, err := guarded(dialer).Get("http://avatar.example:" + strconv.Itoa(int(other.origin.Port)) + "/")
	if err != nil {
		t.Fatalf("a name answering an origin given: %v", err)
	}
	response.Body.Close()
	if n := other.listener.accepted.Load(); n != 1 {
		t.Errorf("the receiver was connected to %d times; once", n)
	}
}

func TestGuardedFollowsNoRedirect(t *testing.T) {
	// A redirect is answered as it comes: the client is not led to another address, allowed or not. And it has the timeout
	// of the baseline.
	target := listen(t, nil)
	source := listen(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.address, http.StatusFound) })
	client := Guarded(NewRecorder(), source.origin, target.origin)
	response, err := client.Get(source.address + "/")
	if err != nil {
		t.Fatalf("the source: %v", err)
	}
	response.Body.Close()
	if n := target.listener.accepted.Load(); n != 0 || response.StatusCode != http.StatusFound {
		t.Errorf("a redirect was followed (%d connections at the target); the answer was %d", n, response.StatusCode)
	}
	if client.Timeout != 5*time.Second {
		t.Errorf("the client's timeout is %s; five seconds", client.Timeout)
	}
}

func TestControlDecidesOnEachAddress(t *testing.T) {
	record := NewRecorder()
	allowed := map[Origin]bool{mustOrigin(t, "127.0.0.1:4010"): true}
	decide := control(record, allowed)
	addresses := []string{"127.0.0.1:4010", "127.0.0.1:4011", "10.0.0.1:4010", "[::1]:4010", "not an address"}
	for i, address := range addresses {
		err := decide("tcp", address, nil)
		if passes := err == nil; passes != (i == 0) {
			t.Errorf("%s: passes %t, %v", address, passes, err)
		}
	}
	if !slices.Equal(record.Dialed(), addresses) {
		t.Errorf("the record holds %v; every address put to the decision was expected, %v", record.Dialed(), addresses)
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

func mustOrigin(t *testing.T, address string) Origin {
	t.Helper()
	origin, err := originOf(address)
	if err != nil {
		t.Fatalf("%s: %v", address, err)
	}
	return origin
}
