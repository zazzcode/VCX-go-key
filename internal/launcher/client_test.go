package launcher

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// A journal is what a source was asked, each request as "METHOD host/path" in order: a server reads the host of a
// request in r.Host.
type journal struct {
	mu   sync.Mutex
	line []string
}

func (j *journal) note(r *http.Request) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.line = append(j.line, r.Method+" "+r.Host+r.URL.Path)
}

func (j *journal) lines() []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]string(nil), j.line...)
}

// TestADownloadTakesNoProxyFromTheEnvironment: a proxy named in the environment, as a machine's may be, is not asked
// for an archive. The transport is given no proxy, and a listener that would be the proxy hears nothing while an
// archive is fetched from a publisher standing on the loopback.
func TestADownloadTakesNoProxyFromTheEnvironment(t *testing.T) {
	if transport, ok := client.Transport.(*http.Transport); !ok || transport.Proxy != nil {
		t.Error("the download client's transport is given a proxy, and it is given none")
	}
	var heard atomic.Int32
	proxy, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, "0"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = proxy.Close() })
	go func() {
		for {
			conn, err := proxy.Accept()
			if err != nil {
				return
			}
			heard.Add(1)
			_ = conn.Close()
		}
	}()
	for _, name := range []string{"HTTPS_PROXY", "HTTP_PROXY", "https_proxy", "http_proxy", "ALL_PROXY"} {
		t.Setenv(name, "http://"+proxy.Addr().String())
	}
	for _, name := range []string{"NO_PROXY", "no_proxy"} {
		t.Setenv(name, "")
	}
	archive := made(t, MongoDB, "mongodb-macos-arm64-8.2.6.tgz", []byte(executable))
	publisherStandIn(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive.archives[archive.Archive])
	}))
	bin, err := Fetch(t.Context(), archive.Release, t.TempDir(), Source{MongoDB: "https://" + mongoDBHost})
	if got := heard.Load(); got != 0 {
		t.Errorf("the proxy the environment names heard %d connection(s): the download went through it", got)
	}
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if got, err := os.ReadFile(bin); err != nil || string(got) != executable {
		t.Errorf("the executable reads %q, %v", got, err)
	}
}

// TestADownloadIsLedOnlyBetweenThePublishers: a redirect the client is answered with is followed to the two publishers'
// names over TLS and with no port named, and to nowhere else: not to another host, not to a publisher named with a
// port or over cleartext, not to the loopback, and not a tenth time. What is followed reads the archive from where it
// led, by the name it led to. What is not is refused, naming where it would have gone, and leaves nothing in the cache.
func TestADownloadIsLedOnlyBetweenThePublishers(t *testing.T) {
	archive := made(t, MongoDB, "mongodb-macos-arm64-8.2.6.tgz", []byte(executable))
	overTLS, cleartext := "https://"+mongoDBHost, "http://"+mongoDBHost
	again := overTLS + "/hop/" + archive.Archive // a hop whose answer leads to it again
	for _, c := range []struct {
		name   string
		lead   string // where the first answer leads
		asks   int    // how many requests the source answers before the download ends
		follow bool
		last   string // the request a followed lead is read by, "METHOD host/path"
	}{
		{"to the other publisher", "https://" + mySQLHost + "/elsewhere/" + archive.Archive, 2, true, "GET " + mySQLHost + "/elsewhere/" + archive.Archive},
		{"to the same publisher", overTLS + "/moved/" + archive.Archive, 2, true, "GET " + mongoDBHost + "/moved/" + archive.Archive},
		{"to another host", "https://downloads.example/" + archive.Archive, 1, false, ""},
		{"to a publisher by name and port", overTLS + ":443/moved/" + archive.Archive, 1, false, ""},
		{"to a publisher over cleartext", cleartext + "/moved/" + archive.Archive, 1, false, ""},
		{"to the loopback", "http://" + net.JoinHostPort(labconfig.Loopback, "1") + "/" + archive.Archive, 1, false, ""},
		{"ten times over", again, 10, false, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			var asked journal
			publisherStandIn(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				asked.note(r)
				switch r.URL.Path {
				case "/" + archive.Archive:
					http.Redirect(w, r, c.lead, http.StatusFound)
				case "/hop/" + archive.Archive:
					http.Redirect(w, r, again, http.StatusFound)
				default:
					_, _ = w.Write(archive.archives[archive.Archive])
				}
			}))
			cache := t.TempDir()
			bin, err := Fetch(t.Context(), archive.Release, cache, Source{MongoDB: overTLS})
			got := asked.lines()
			if len(got) != c.asks {
				t.Errorf("the source answered %d request(s), and %d was looked for: %q", len(got), c.asks, got)
			}
			if c.follow && len(got) > 0 {
				if last := got[len(got)-1]; last != c.last {
					t.Errorf("the archive was asked for as %q, not as %q", last, c.last)
				}
			}
			if c.follow {
				if err != nil {
					t.Fatalf("Fetch: %v", err)
				}
				if got, err := os.ReadFile(bin); err != nil || string(got) != executable {
					t.Errorf("the executable reads %q, %v", got, err)
				}
				return
			}
			refused := c.lead + " is not followed"
			if c.asks == 10 {
				refused = "led by ten redirects"
			}
			if err == nil || !strings.Contains(err.Error(), refused) {
				t.Fatalf("Fetch answered %v, and was expected to name %q", err, refused)
			}
			for _, left := range names(t, cache) {
				if strings.Contains(left, ".part") || strings.Contains(left, ".archive") {
					t.Errorf("the refused download left %s in the cache", left)
				}
			}
		})
	}
}

// publisherStandIn answers a TLS source on the loopback that stands where the two publishers do, serving handler, and
// makes the package's client reach the two hosts there: its certificate carries both names, and the client's dialer,
// for the test, dials each of them to the source, dials the loopback as it is, and refuses every other host, so that
// nothing is asked of the publishers themselves. The client keeps what it does with a redirect, and is restored at the
// test's end.
func publisherStandIn(t *testing.T, handler http.Handler) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		DNSNames:     publisherHosts,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	server.StartTLS()
	t.Cleanup(server.Close)

	roots := x509.NewCertPool()
	roots.AddCert(certificate)
	kept := client
	transport := client.Transport.(*http.Transport).Clone()
	var dialer net.Dialer
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		if slices.Contains(publisherHosts, host) {
			address = server.Listener.Addr().String()
		} else if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			return nil, fmt.Errorf("the test dials %s: neither a publisher it stands for nor the loopback", address)
		}
		return dialer.DialContext(ctx, network, address)
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	client = &http.Client{Transport: transport, CheckRedirect: kept.CheckRedirect}
	t.Cleanup(func() { client = kept })
}
