package launcher

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
)

// TestThePublishersEnginesAreFetchedStartedAndStopped does with the two real engines, from their publishers, what a
// run does: each is fetched into the machine's cache when the cache does not hold what is pinned, both are started,
// each is asked in its own protocol, and both are stopped. It needs the network once per machine, as the lab does.
// An engine that cannot be had from its publisher skips the test, and the skip says why; what a publisher serves and
// is not what was pinned is no reason to skip, and fails. LAUNCHER_RECORD, when it names a file, receives what was
// measured, a JSON object on each line.
func TestThePublishersEnginesAreFetchedStartedAndStopped(t *testing.T) {
	journaled(t)
	cache, err := labconfig.EngineCache(labconfig.Environ())
	if err != nil {
		t.Fatalf("the engines' cache directory: %v", err)
	}
	record := recorder(t)
	for _, engine := range Engines() {
		release, err := ReleaseOf(engine, Platform())
		if err != nil {
			t.Fatalf("%s: %v", engine, err)
		}
		home := filepath.Join(cache, string(engine), release.Version, strings.ReplaceAll(release.Platform, "/", "-"))
		_, statErr := os.Stat(filepath.Join(home, filepath.FromSlash(release.Binary)))
		held := statErr == nil
		began := time.Now()
		if _, err := Fetch(t.Context(), release, cache, Publishers()); err != nil {
			if errors.Is(err, ErrDigest) {
				t.Fatalf("%s for %s: what the publisher serves is not what is pinned: %v", release.Archive, Platform(), err)
			}
			t.Skipf("%s for %s cannot be had from its publisher, so the real engines are not tested here: %v", release.Archive, Platform(), err)
		}
		bytesHeld, files := sizeOf(t, home)
		took := time.Since(began)
		t.Logf("%s %s: held before %t; Fetch %s; %d files, %d bytes in the cache", engine, Platform(), held, took, files, bytesHeld)
		record(map[string]any{"engine": engine, "platform": Platform(), "archive": release.Archive, "held_before": held,
			"fetch_seconds": seconds(took), "cache_files": files, "cache_bytes": bytesHeld})
	}

	// A short directory of its own: a socket's path is at most 104 bytes on macOS.
	dir, err := os.MkdirTemp("", "vcx-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	r, err := Begin(t.Context(), Options{Dir: dir, Cache: cache, Source: Publishers()})
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := r.Stop(ctx); err != nil {
			t.Errorf("the test's end stopped the run and got %v", err)
		}
	})
	began := time.Now()
	got, err := r.Engines(t.Context())
	if err != nil {
		t.Fatalf("Engines: %v", err)
	}
	warm := time.Since(began)
	for _, in := range got {
		var answer error
		switch in.Engine {
		case MongoDB:
			answer = mongoAnswers(t.Context(), in.Addr)
		case MySQL:
			answer = mysqlGreets(t.Context(), in.Addr, MySQLVersion)
		}
		if answer != nil {
			t.Errorf("%s does not answer as itself on %s: %v", in.Engine, in.Addr, answer)
		}
		dataBytes, dataFiles := sizeOf(t, in.Dir)
		t.Logf("%s: listening on %s; its data directory %s holds %d files, %d bytes", in.Engine, in.Addr, in.Dir, dataFiles, dataBytes)
	}
	t.Logf("both engines listening %s after Begin, from a warm cache", warm)
	if warm > 60*time.Second {
		t.Errorf("the warm start of the engines took %s, more than the minute a start of the lab is given once its engines are cached", warm)
	}
	record(map[string]any{"warm_start_seconds": seconds(warm), "engines": fmt.Sprint(len(got))})

	began = time.Now()
	err = r.Stop(t.Context())
	stopped := time.Since(began)
	if err != nil {
		t.Fatalf("Stop: %v", err)
	}
	for _, in := range got {
		if alive(in.proc.Pid()) {
			t.Errorf("%s, pid %d, is still running after the stop", in.Engine, in.proc.Pid())
		}
	}
	if have := names(t, dir); !equal(have, []string{"."}) {
		t.Errorf("after the stop the run's directory holds %q", have)
	}
	record(map[string]any{"stop_seconds": seconds(stopped), "stopped": fmt.Sprint(len(got))})
}

// recorder answers a function that writes what was measured to the file LAUNCHER_RECORD names, and nothing when it
// names none.
func recorder(t *testing.T) func(map[string]any) {
	t.Helper()
	path := os.Getenv("LAUNCHER_RECORD")
	if path == "" {
		return func(map[string]any) {}
	}
	return func(measured map[string]any) {
		line, err := json.Marshal(measured)
		if err != nil {
			t.Fatal(err)
		}
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.Write(append(line, '\n')); err != nil {
			t.Fatal(err)
		}
	}
}

func seconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1e6
}

// sizeOf is how much a directory tree holds: the bytes of its files and how many they are. A symbolic link is not
// counted: MySQL's archive holds thirty-four, and the first lab gives the bytes of the files alone.
func sizeOf(t *testing.T, dir string) (int64, int) {
	t.Helper()
	var bytes int64
	files := 0
	if err := filepath.WalkDir(dir, func(_ string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		bytes += info.Size()
		files++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return bytes, files
}

// mongoAnswers asks a stand-alone mongod for `hello`, in its wire protocol, and says whether it answered that all is
// well: an OP_MSG back whose document holds `isWritablePrimary` and `ok` of one.
func mongoAnswers(ctx context.Context, addr string) error {
	// {hello: 1, helloOk: true, $db: "admin"}: the server insists on the database a request names.
	document := []byte{0x10, 'h', 'e', 'l', 'l', 'o', 0, 1, 0, 0, 0, 0x08, 'h', 'e', 'l', 'l', 'o', 'O', 'k', 0, 1,
		0x02, '$', 'd', 'b', 0, 6, 0, 0, 0, 'a', 'd', 'm', 'i', 'n', 0, 0}
	document = append(binary.LittleEndian.AppendUint32(nil, uint32(len(document)+4)), document...)
	message := make([]byte, 0, 21+len(document))
	message = binary.LittleEndian.AppendUint32(message, uint32(21+len(document)))
	message = binary.LittleEndian.AppendUint32(message, 1)    // the request's id
	message = binary.LittleEndian.AppendUint32(message, 0)    // no message it answers
	message = binary.LittleEndian.AppendUint32(message, 2013) // OP_MSG
	message = binary.LittleEndian.AppendUint32(message, 0)    // no flag
	message = append(message, 0)                              // one section, a document
	message = append(message, document...)

	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := conn.Write(message); err != nil {
		return err
	}
	reply := make([]byte, 16)
	if _, err := io.ReadFull(conn, reply); err != nil {
		return err
	}
	length := binary.LittleEndian.Uint32(reply)
	if length < 21 || length > 1<<20 {
		return fmt.Errorf("an answer of %d bytes, which is not one of hello's", length)
	}
	rest := make([]byte, length-16)
	if _, err := io.ReadFull(conn, rest); err != nil {
		return err
	}
	if code := binary.LittleEndian.Uint32(reply[12:]); code != 2013 {
		return fmt.Errorf("answered with opcode %d, not OP_MSG", code)
	}
	answer := rest[5:]
	ok := []byte{0x01, 'o', 'k', 0, 0, 0, 0, 0, 0, 0, 0xf0, 0x3f} // a double of one: BSON's 0x01, as hello answers it
	if !bytes.Contains(answer, []byte("isWritablePrimary")) || !bytes.Contains(answer, ok) {
		return fmt.Errorf("the answer does not say of a stand-alone server that all is well: its last bytes are %x", answer[max(0, len(answer)-96):])
	}
	return nil
}

// mysqlGreets reads the greeting mysqld sends first to a connection, and says whether it is one of the version's.
func mysqlGreets(ctx context.Context, addr, version string) error {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(conn)
	// A packet of the protocol: three bytes of its payload's length, one of its sequence number, then the payload.
	header := make([]byte, 4)
	if _, err := io.ReadFull(reader, header); err != nil {
		return err
	}
	protocol, err := reader.ReadByte()
	if err != nil {
		return err
	}
	serverVersion, err := reader.ReadString(0)
	if err != nil {
		return err
	}
	if protocol != 10 || !strings.HasPrefix(serverVersion, version) {
		return fmt.Errorf("a greeting of protocol %d from %q, not protocol 10 from %s", protocol, serverVersion, version)
	}
	return nil
}
