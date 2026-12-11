package launcher

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

// An entry is one of an archive a test makes.
type entry struct {
	kind byte
	name string
	data string
	mode int64
	link string
}

// file is an executable under bin/, and a plain file anywhere else.
func file(name, data string) entry {
	mode := int64(0o644)
	if strings.HasPrefix(name, "bin/") || strings.Contains(name, "/bin/") {
		mode = 0o755
	}
	return entry{tar.TypeReg, name, data, mode, ""}
}

func link(name, target string) entry {
	return entry{tar.TypeSymlink, name, "", 0o777, target}
}

// archiveOf is an archive made for a test from its entries: gzip by .tgz or .tar.gz, xz by .tar.xz.
func archiveOf(t *testing.T, name string, entries ...entry) []byte {
	t.Helper()
	var out bytes.Buffer
	var stream io.Writer = &out
	var closeStream func() error
	switch {
	case strings.HasSuffix(name, ".xz"):
		compressed, err := xz.NewWriter(&out)
		if err != nil {
			t.Fatal(err)
		}
		stream, closeStream = compressed, compressed.Close
	case strings.HasSuffix(name, ".gz"), strings.HasSuffix(name, ".tgz"):
		compressed := gzip.NewWriter(&out)
		stream, closeStream = compressed, compressed.Close
	default:
		t.Fatalf("%s is neither gzip nor xz", name)
	}
	tarball := tar.NewWriter(stream)
	for _, e := range entries {
		header := &tar.Header{Typeflag: e.kind, Name: e.name, Mode: e.mode, Linkname: e.link}
		if e.kind == tar.TypeReg {
			header.Size = int64(len(e.data))
		}
		if err := tarball.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if e.kind == tar.TypeReg {
			if _, err := tarball.Write([]byte(e.data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tarball.Close(); err != nil {
		t.Fatal(err)
	}
	if err := closeStream(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// sumOf is the SHA-256 of some bytes, as hex.
func sumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// A fake is an archive a test made, and the release pinned against it exactly as it is. The archive holds one
// directory, named unlike the archive, as MongoDB's for macOS are; the executable under bin/, the content given; and
// a link inside.
type fake struct {
	Release
	archives map[string][]byte
}

// The content of a fake's executable, when a test does not give one.
const executable = "the executable, as the archive holds it"

var formats = []struct {
	engine Engine
	name   string
}{
	{MongoDB, "mongodb-macos-arm64-8.2.6.tgz"},
	{MySQL, "mysql-8.4.9-macos15-arm64.tar.gz"},
	{MySQL, "mysql-8.4.9-linux-glibc2.17-x86_64-minimal.tar.xz"},
}

func made(t *testing.T, engine Engine, name string, content []byte) fake {
	t.Helper()
	version, path, binary := MongoDBVersion, "osx/"+name, "bin/mongod"
	if engine == MySQL {
		version, path, binary = MySQLVersion, name, "bin/mysqld"
	}
	data := archiveOf(t, name, file("a-directory-of-its-own/"+binary, string(content)),
		file("a-directory-of-its-own/bin/other", "another file"), link("a-directory-of-its-own/lib/one", "one.1"))
	r := Release{engine, version, darwinArm64, path, sumOf(data), binary, sumOf(content)}
	return fake{r, map[string][]byte{path: data}}
}

// serve holds archives by their path under the source, and answers a source on the loopback that counts what is
// read from it.
func serve(t *testing.T, archives map[string][]byte) (Source, *int) {
	t.Helper()
	dir := t.TempDir()
	for path, data := range archives {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reads := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*reads++
		noteAs("source", "served", r.URL.Path)
		http.FileServer(http.Dir(dir)).ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return Source{MongoDB: server.URL, MySQL: server.URL}, reads
}

// homeOf is where a release is installed in a cache.
func homeOf(cache string, r Release) string {
	return filepath.Join(cache, string(r.Engine), r.Version, strings.ReplaceAll(r.Platform, "/", "-"))
}

// names lists what is under a directory, relative to it and sorted.
func names(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	if err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(dir, path)
		found = append(found, relative)
		return nil
	}); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	sort.Strings(found)
	return found
}

func equal(a, b []string) bool {
	return strings.Join(a, "\n") == strings.Join(b, "\n")
}

// escapingOf is an archive holding the executable and one more entry: the one a test names.
func escapingOf(t *testing.T, name string, one entry) []byte {
	t.Helper()
	return archiveOf(t, name, file("top/bin/mongod", "the executable, as the archive holds it"), one)
}
