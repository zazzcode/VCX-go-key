package launcher

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// MaxArchive is the most an engine's archive may hold. The largest pinned is MySQL's for Linux on arm64,
// 821,007,868 bytes.
const MaxArchive = 2 << 30

// Stall is how long a download may go on without a byte before it is given up. A variable for a test to shorten.
var Stall = 60 * time.Second

// A Source is where an engine's archive is read from: a base URL for each engine, under which Release.Archive is
// appended. The fetch's location is an input, so a test serves archives of its own from the loopback.
type Source struct {
	MongoDB string
	MySQL   string
}

// The two publishers, by the host an engine's archive is read from.
const (
	mongoDBHost = "fastdl.mongodb.org"
	mySQLHost   = "cdn.mysql.com"
)

// publisherHosts are the two publishers' hosts, and the only ones a download is led to by a redirect.
var publisherHosts = []string{mongoDBHost, mySQLHost}

// Publishers is the source the releases are pinned against: MongoDB's download service and MySQL's archives on its
// CDN.
func Publishers() Source {
	return Source{
		MongoDB: "https://" + mongoDBHost,
		MySQL:   "https://" + mySQLHost + "/archives/mysql-8.4",
	}
}

func (s Source) base(engine Engine) string {
	if engine == MongoDB {
		return s.MongoDB
	}
	return s.MySQL
}

// archive is where an engine's archive is read from. A source is a publisher, over TLS, or the loopback of a test:
// anything else is refused, since these two downloads are the lab's only calls off the loopback.
func (s Source) archive(r Release) (*url.URL, error) {
	base, err := url.Parse(strings.TrimRight(s.base(r.Engine), "/"))
	if err != nil || base.Host == "" {
		return nil, fmt.Errorf("launcher: no source is named for %s", r.Engine)
	}
	loopback := base.Scheme == "http" && base.Hostname() == "127.0.0.1"
	if base.Scheme != "https" && !loopback {
		return nil, fmt.Errorf("launcher: %s is neither a publisher over TLS nor a source on the loopback", base)
	}
	if base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, fmt.Errorf("launcher: %s is not a base URL", base)
	}
	return base.JoinPath(r.Archive), nil
}

// client is the launcher's own, for the two downloads of the engines: the lab's only client that dials off the
// loopback. It is the one exception to the rule that every outbound request of the lab goes through internal/labnet's
// recorded dialer and resolver (AGENTS.md's invariant 5; the security model's section 3; ADR-005's consequences), and
// nothing else is: those two downloads finish before any listener opens and before any recorder exists, so they cannot
// be made with that dialer, which records what it is asked for and reaches the loopback alone. The client takes no
// proxy from the environment. A redirect it is answered with is followed only when the URL it leads to is https and
// its host is one of the two publishers' names, `fastdl.mongodb.org` or `cdn.mysql.com`, with no port named, and nine
// times at the most: the tenth is refused as every other is, naming where it would have led.
var client = &http.Client{
	Transport: &http.Transport{
		Proxy:                 nil, // none from the environment: a proxy would be one more place a download goes
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		MaxIdleConns:          2,
		IdleConnTimeout:       30 * time.Second,
		ForceAttemptHTTP2:     true,
	},
	CheckRedirect: follows,
}

// follows is the client's rule on a redirect: to is where the redirect would lead, and via holds the requests made
// already, the first being the one asked for. A rule of the package's own takes the place of net/http's, which gives a
// download up after ten redirects; that bound is kept. A download is led to the two publishers over TLS and to nowhere
// else: not to another host, which would be one more place the lab calls; not over cleartext, where what is read can
// be seen and changed on the way; and not to the loopback, which is the lab's own and no publisher's.
func follows(to *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return fmt.Errorf("launcher: a download of %s is led by ten redirects, the last to %s, and is given up", via[0].URL.Redacted(), to.URL.Redacted())
	}
	if to.URL.Scheme != "https" || !slices.Contains(publisherHosts, to.URL.Host) {
		return fmt.Errorf("launcher: a redirect to %s is not followed: only to %s, over TLS, is one followed", to.URL.Redacted(), strings.Join(publisherHosts, " and "))
	}
	return nil
}

// Fetch answers the path of an engine's executable in the cache directory, the one its release pins. The cache is
// looked at first, and what it holds is checked against the executable's digest: what is not there, or is not what
// was pinned, is refused and fetched again. A fetch reads the archive from the source into the cache under a name of
// its own, checks it against its digest before anything is made of it, unpacks it through an os.Root, checks the
// executable the archive holds, and only then moves it into place. Nothing of a fetch that fails is left in the cache.
func Fetch(ctx context.Context, r Release, cache string, src Source) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	home := filepath.Join(cache, string(r.Engine), r.Version, strings.ReplaceAll(r.Platform, "/", "-"))
	binary := filepath.Join(home, filepath.FromSlash(r.Binary))
	if sum, err := fileSum(binary); err == nil && sum == r.BinarySum {
		return binary, nil
	}
	if err := os.MkdirAll(filepath.Dir(home), 0o755); err != nil {
		return "", err
	}
	unpacked, archive := home+".part", home+".archive"
	defer os.Remove(archive)
	if err := install(ctx, r, src, home, unpacked, archive); err != nil {
		os.Remove(archive)
		os.RemoveAll(unpacked)
		prune(cache, home)
		return "", err
	}
	return binary, nil
}

// prune removes the directories a failed fetch made for home, from its parent up to the cache, while they are empty.
func prune(cache, home string) {
	for dir := filepath.Dir(home); dir != cache && strings.HasPrefix(dir, cache+string(filepath.Separator)); dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil {
			return
		}
	}
}

// install is one fetch: the archive read and checked, unpacked and checked again, then moved into home.
func install(ctx context.Context, r Release, src Source, home, unpacked, archive string) error {
	for _, stale := range []string{unpacked, archive} {
		if err := os.RemoveAll(stale); err != nil {
			return err
		}
	}
	if err := download(ctx, src, r, archive); err != nil {
		return err
	}
	if err := matches(archive, r.Sum); err != nil {
		return fmt.Errorf("%w: %s %s: the archive the source served for %s is not the one pinned", err, r.Engine, r.Platform, r.Archive)
	}
	if err := os.Mkdir(unpacked, 0o755); err != nil {
		return err
	}
	file, err := os.Open(archive)
	if err != nil {
		return err
	}
	err = unpack(ctx, r.Archive, file, unpacked)
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return fmt.Errorf("launcher: %s %s: %w", r.Engine, r.Platform, err)
	}
	top, err := theOne(unpacked)
	if err != nil {
		return fmt.Errorf("launcher: %s %s: %w", r.Engine, r.Platform, err)
	}
	if err := matches(filepath.Join(unpacked, top, r.Binary), r.BinarySum); err != nil {
		return fmt.Errorf("%w: %s %s: the executable the archive holds at %s is not the one pinned", err, r.Engine, r.Platform, r.Binary)
	}
	if err := os.RemoveAll(home); err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(unpacked, top), home); err != nil {
		return err
	}
	return os.RemoveAll(unpacked)
}

// download reads an engine's archive from its source into to, a file not there before: no more than MaxArchive of
// it, and no longer than Stall without a byte.
func download(ctx context.Context, src Source, r Release, to string) error {
	where, err := src.archive(r)
	if err != nil {
		return err
	}
	pulse := newPulse(ctx)
	defer pulse.done()
	request, err := http.NewRequestWithContext(pulse.ctx, http.MethodGet, where.String(), nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("launcher: %s %s: %s: %w", r.Engine, r.Platform, where, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("launcher: %s %s: %s answers %s", r.Engine, r.Platform, where, response.Status)
	}
	file, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	size, err := io.Copy(file, io.LimitReader(&touched{response.Body, pulse.beat}, MaxArchive+1))
	if closed := file.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return fmt.Errorf("launcher: %s %s: %s: %w", r.Engine, r.Platform, where, err)
	}
	if size > MaxArchive {
		return fmt.Errorf("launcher: %s %s: %s holds more than %d bytes", r.Engine, r.Platform, where, MaxArchive)
	}
	return nil
}

// A touched is a download's body, and it beats with every read of its bytes.
type touched struct {
	body io.Reader
	beat chan<- struct{}
}

func (t *touched) Read(p []byte) (int, error) {
	n, err := t.body.Read(p)
	if n > 0 {
		select {
		case t.beat <- struct{}{}:
		default:
		}
	}
	return n, err
}

// A pulse is a download's context and the watch that ends it when the download stalls: its context is the caller's
// until Stall goes by without a beat, and is cancelled then, so that the read of the body fails instead of waiting.
type pulse struct {
	ctx    context.Context
	cancel context.CancelFunc
	beat   chan struct{}
	ended  chan struct{}
}

func newPulse(ctx context.Context) *pulse {
	p := &pulse{beat: make(chan struct{}, 1), ended: make(chan struct{})}
	p.ctx, p.cancel = context.WithCancel(ctx)
	go p.watch()
	return p
}

func (p *pulse) watch() {
	defer close(p.ended)
	timer := time.NewTimer(Stall)
	defer timer.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-timer.C:
			p.cancel()
			return
		case <-p.beat:
			timer.Reset(Stall)
		}
	}
}

// done ends the watch, when the download is over whether or not it stalled.
func (p *pulse) done() {
	p.cancel()
	<-p.ended
}
