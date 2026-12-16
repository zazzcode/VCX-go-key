// Package collections is the suite of the API collections: every collection under postman/, run once each by Newman
// against the lab as four processes, on ports nothing holds. The parts that need neither the lab nor Newman are in this
// file and in newman_test.go, with their tests, and run in every clone; the one test that starts the lab and runs Newman
// is in run_test.go, behind the build tag collections, so that no ordinary run starts it:
//
//	GOWORK=off go test -count=1 -tags collections ./tests/collections/...
//
// Newman comes through npx at one version, and the repository holds no package.json. No test runs Newman but the one
// under the tag: the runner is a value, and the tests of this package give one that runs nothing.
package collections

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/modules"
)

const (
	// folder holds the environment and, under it, a folder a service with its collection: from the root of the repository.
	folder = "postman"
	// environmentFile is the environment, in that folder: the names of its variables are what the collections read.
	environmentFile = "local.postman_environment.json"
	// collectionSuffix ends the name of a collection.
	collectionSuffix = ".postman_collection.json"
	// secret is the type of a variable Postman hides: each variable that holds a token of a run is one.
	secret = "secret"
)

// collections lists the collections the folder holds, by their path from it and in order: every file whose name ends as
// a collection's, at any depth. A tree that holds no such folder holds none.
func collections(ctx context.Context, root string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir := filepath.Join(root, folder)
	var found []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrNotExist) && path == dir: // the tree holds no folder
			return nil
		case err != nil:
			return err
		case entry.IsDir():
			return nil
		case strings.HasSuffix(entry.Name(), collectionSuffix):
			found = append(found, filepath.ToSlash(strings.TrimPrefix(strings.TrimPrefix(path, dir), string(filepath.Separator))))
		}
		return nil
	})
	slices.Sort(found)
	return found, err
}

// A variable is one variable of a Postman environment.
type variable struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

// An environment is a Postman environment: the variables a collection reads by name, in double braces.
type environment struct {
	ID     string     `json:"id"`
	Name   string     `json:"name"`
	Values []variable `json:"values"`
	Scope  string     `json:"_postman_variable_scope"`
}

// readEnvironment reads an environment file.
func readEnvironment(file string) (*environment, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var e environment
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("%s: not an environment: %w", filepath.Base(file), err)
	}
	return &e, nil
}

// bytes is the environment as a file holds it: indented by two spaces, a newline at the end.
func (e *environment) bytes() []byte {
	data, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return nil
	}
	return append(data, '\n')
}

// of is the environment of one run: for each variable whose name is among values, that value; the committed one for
// every other. A name the environment does not hold is not a variable of it.
func (e *environment) of(values map[string]string) *environment {
	of := &environment{ID: e.ID, Name: e.Name, Scope: e.Scope}
	for _, v := range e.Values {
		if value, named := values[v.Key]; named {
			v.Value = value
		}
		of.Values = append(of.Values, v)
	}
	return of
}

// A request is one request of a collection, as a collection file writes it.
type request struct {
	Name    string
	URL     string
	Headers []map[string]string
	Body    string
	Script  []string // the lines of its test script; none when it has no test
}

// An item is one member of a collection: a folder of items, or a request with its events.
type item struct {
	Name    string  `json:"name"`
	Item    []item  `json:"item"`
	Request rawReq  `json:"request"`
	Event   []event `json:"event"`
}

// A rawReq is the request of an item: its headers, its body, and its URL, which a file writes as text or as an object.
type rawReq struct {
	Header []map[string]string `json:"header"`
	Body   struct {
		Raw string `json:"raw"`
	} `json:"body"`
	URL json.RawMessage
}

// An event is a script a request runs before or after it is sent.
type event struct {
	Listen string `json:"listen"`
	Script struct {
		Exec []string `json:"exec"`
	} `json:"script"`
}

var reVariable = regexp.MustCompile(`\{\{([^{}]+)\}\}`)

// requests lists the requests of a collection file, in its order, through the folders it holds them in.
func requests(file string) ([]request, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var c struct {
		Item []item `json:"item"`
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s: not a collection: %w", filepath.Base(file), err)
	}
	var out []request
	var walk func(items []item) error
	walk = func(items []item) error {
		for _, one := range items {
			if len(one.Item) > 0 {
				if err := walk(one.Item); err != nil {
					return err
				}
				continue
			}
			r := request{Name: one.Name, Headers: one.Request.Header, Body: one.Request.Body.Raw}
			if err := json.Unmarshal(one.Request.URL, &r.URL); err != nil {
				var url struct {
					Raw string `json:"raw"`
				}
				if err := json.Unmarshal(one.Request.URL, &url); err != nil {
					return fmt.Errorf("%s, %s: its URL is neither text nor an object", filepath.Base(file), one.Name)
				}
				r.URL = url.Raw
			}
			for _, e := range one.Event {
				if e.Listen == "test" {
					r.Script = e.Script.Exec
				}
			}
			out = append(out, r)
		}
		return nil
	}
	return out, walk(c.Item)
}

// root is the root of the repository.
func root(t *testing.T) string {
	t.Helper()
	dir, err := modules.RootDirectory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// TestEveryCollectionInTheFolderIsFound: every file whose name ends as a collection's, at any depth, in the order of its
// path; the environment and other files are not collections; a folder the tree does not hold holds none.
func TestEveryCollectionInTheFolderIsFound(t *testing.T) {
	tree := t.TempDir()
	for _, name := range []string{
		"postman/local.postman_environment.json", "postman/notes.txt", "postman/trading/VCX-go.trading.postman_collection.json",
		"postman/accounts/VCX-go.accounts.postman_collection.json", "postman/accounts/VCX-go.accounts.postman_collection.json.bak",
		"postman/gateway/VCX-go.gateway.postman_collection.json", "postman/notifications/VCX-go.notifications.postman_collection.json",
	} {
		if err := os.MkdirAll(filepath.Join(tree, filepath.Dir(name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(tree, name), []byte("{}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{
		"accounts/VCX-go.accounts.postman_collection.json", "gateway/VCX-go.gateway.postman_collection.json",
		"notifications/VCX-go.notifications.postman_collection.json", "trading/VCX-go.trading.postman_collection.json",
	}
	if got, err := collections(t.Context(), tree); err != nil || !slices.Equal(got, want) {
		t.Errorf("the collections of the folder are %q, %v; %q was expected", got, err, want)
	}
	if got, err := collections(t.Context(), t.TempDir()); err != nil || len(got) != 0 {
		t.Errorf("a tree that holds no folder: %q, %v; none was expected", got, err)
	}
}

// TestTheEnvironmentOfTheTreeHoldsNoTokenAndIsAsTheSuiteWritesIt: the committed environment gives the gateway's address
// and the names of its tokens, and holds no token's value; and the suite writes an environment in the form the file has.
func TestTheEnvironmentOfTheTreeHoldsNoTokenAndIsAsTheSuiteWritesIt(t *testing.T) {
	file := filepath.Join(root(t), folder, environmentFile)
	e, err := readEnvironment(file)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Values) < 2 || e.Values[0].Key != "gatewayUrl" || !strings.HasPrefix(e.Values[0].Value, "http://127.0.0.1:") {
		t.Fatalf("the environment's variables are %+v; the gateway's address is expected first", e.Values)
	}
	for _, v := range e.Values[1:] {
		if v.Value != "" || v.Type != secret || !v.Enabled {
			t.Errorf("the variable %q holds %q of the type %q; a token of a run is expected here, empty and secret", v.Key, v.Value, v.Type)
		}
	}
	held, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(held, e.bytes()) {
		t.Errorf("%s is not as the suite writes an environment; this is what it writes of what it read:\n%s", environmentFile, e.bytes())
	}
}

// TestTheEnvironmentOfARunHoldsTheAddressAndTheTokens: the values given by name take the committed ones, every other
// stays, and a name the environment does not hold is not a variable of it.
func TestTheEnvironmentOfARunHoldsTheAddressAndTheTokens(t *testing.T) {
	committed := &environment{ID: "an-id", Name: "a name", Scope: "environment", Values: []variable{
		{Key: "gatewayUrl", Value: "http://127.0.0.1:3000", Type: "default", Enabled: true},
		{Key: "accessToken", Value: "", Type: secret, Enabled: true},
		{Key: "adminToken", Value: "", Type: secret, Enabled: true},
	}}
	given := map[string]string{"gatewayUrl": "http://127.0.0.1:40000", "accessToken": "a-token", "notHeld": "a value"}
	of := committed.of(given)
	want := []string{"gatewayUrl=http://127.0.0.1:40000", "accessToken=a-token", "adminToken="}
	var got []string
	for _, v := range of.Values {
		got = append(got, v.Key+"="+v.Value)
	}
	if !slices.Equal(got, want) || of.ID != committed.ID || committed.Values[0].Value != "http://127.0.0.1:3000" || committed.Values[1].Value != "" {
		t.Errorf("the environment of the run is %q; %q was expected, and the committed one changed: %+v", got, want, committed.Values)
	}
	file := filepath.Join(t.TempDir(), "environment.json")
	if err := os.WriteFile(file, of.bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	read, err := readEnvironment(file)
	if err != nil || len(read.Values) != 3 || read.Values[1].Value != "a-token" || read.Values[1].Type != secret {
		t.Errorf("the environment read back: %+v, %v; the token of the run, secret, was expected", read, err)
	}
}

// TestEveryRequestOfEveryCollectionIsSentToTheGatewayWithTheVariablesOfTheEnvironment: in every collection of the folder
// each request is sent to the gateway's address alone, names no variable the environment does not hold, and carries a
// test. It reads the files and runs nothing.
func TestEveryRequestOfEveryCollectionIsSentToTheGatewayWithTheVariablesOfTheEnvironment(t *testing.T) {
	dir := root(t)
	e, err := readEnvironment(filepath.Join(dir, folder, environmentFile))
	if err != nil {
		t.Fatal(err)
	}
	held := map[string]bool{}
	for _, v := range e.Values {
		held[v.Key] = true
	}
	list, err := collections(t.Context(), dir)
	if err != nil || len(list) == 0 {
		t.Fatalf("the collections of the folder: %q, %v; at least one was expected", list, err)
	}
	for _, name := range list {
		of, err := requests(filepath.Join(dir, folder, name))
		if err != nil || len(of) == 0 {
			t.Errorf("%s: its requests: %v; at least one was expected", name, err)
			continue
		}
		for _, r := range of {
			if !strings.HasPrefix(r.URL, "{{gatewayUrl}}/") {
				t.Errorf("%s, %s: is sent to %q; the gateway's address was expected", name, r.Name, r.URL)
			}
			text := strings.Join(r.Script, "\n") + r.Body + r.URL
			for _, h := range r.Headers {
				text += h["value"]
			}
			for _, key := range reVariable.FindAllStringSubmatch(text, -1) {
				if !held[key[1]] {
					t.Errorf("%s, %s: names the variable %q, which the environment does not hold", name, r.Name, key[1])
				}
			}
			if len(r.Script) == 0 {
				t.Errorf("%s, %s: carries no test; each request asserts the answer", name, r.Name)
			}
		}
	}
}
