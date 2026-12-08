package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/zazzcode/VCX-go/tools/modules"
)

// TestServicesStandAlone is AC2, the star in the module graph (SC10, NFR-13, NFR-14). It reads what a service's own code
// holds: its go.mod file, the imports of its files that are neither tests nor generated, and what they make of net and
// net/http. A deliberate violation in a scratch branch fails here; one run of it is recorded in the specification's run log.
func TestServicesStandAlone(t *testing.T) {
	all := modulesOf(t)
	for _, service := range slices.DeleteFunc(slices.Clone(all), func(m moduleOf) bool { return !m.at.IsService() }) {
		t.Run(service.at.Name(), func(t *testing.T) {
			t.Run("requires no other service", func(t *testing.T) {
				for _, r := range service.mod.Require {
					if other(r.Path, service.at.Module) {
						t.Errorf("requires %s, a service's module", r.Path)
					}
				}
				for _, replace := range service.mod.Replace {
					if other(replace.Old.Path, service.at.Module) {
						t.Errorf("replaces %s, a service's module", replace.Old.Path)
					}
				}
			})
			t.Run("imports no other service's code", func(t *testing.T) {
				// No service imports another's code: its own packages are its code. Of the generated packages, under
				// proto/, a service imports the common one and its own, and the gateway every service's, as it holds the clients.
				for file, imports := range service.imports(t) {
					for _, path := range imports {
						if anotherServiceCode(path, service.at.Name()) {
							t.Errorf("%s imports %s, which is another service's code or not a generated package of its own", file, path)
						}
					}
				}
			})
			t.Run("brings no dialer, resolver or client of its own", func(t *testing.T) {
				for file, uses := range service.ownOutboundOf(t) {
					for _, use := range uses {
						t.Errorf("%s: %s; a service's outbound traffic goes through internal/labnet", file, use)
					}
				}
			})
		})
	}
	// And the root, whose tools would otherwise join a service's graph, requires no service module.
	for _, root := range all {
		if root.at.Path != "." {
			continue
		}
		for _, r := range root.mod.Require {
			if other(r.Path, "") {
				t.Errorf("the root module requires %s, a service's module", r.Path)
			}
		}
	}
}

// other says whether path is the module of a service other than the one named by except (a module path).
func other(path, except string) bool {
	service := strings.TrimPrefix(path, modules.Root+"/")
	return slices.Contains(modules.Services, service) && path != except
}

// serviceOf says of an import path which service's it is: its code, under the service's module, or its generated
// package, under proto/<service>/v1. The owner is empty for a path that is no service's.
func serviceOf(path string) (owner string, generated bool) {
	rest, ok := strings.CutPrefix(path, modules.Root+"/")
	if !ok {
		return "", false
	}
	rest, generated = strings.CutPrefix(rest, "proto/")
	owner, _, _ = strings.Cut(rest, "/")
	if !slices.Contains(modules.Services, owner) {
		return "", generated
	}
	return owner, generated
}

// anotherServiceCode says whether an import path is a service's to keep from the service named: the code of another
// service, or a generated package that is neither the common one nor its own. The gateway holds every client.
func anotherServiceCode(path, service string) bool {
	owner, generated := serviceOf(path)
	return owner != "" && owner != service && (!generated || service != "gateway")
}

// sources lists a module's Go files that are its own code: not tests, not generated, not under a directory whose name
// starts with a dot. They are relative to the module's directory, with forward slashes.
func (m moduleOf) sources(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join(m.root, filepath.FromSlash(m.at.Path))
	var list []string
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir():
			if strings.HasPrefix(entry.Name(), ".") {
				return filepath.SkipDir
			}
		case strings.HasSuffix(entry.Name(), ".go") && !strings.HasSuffix(entry.Name(), "_test.go"):
			if rel, err := filepath.Rel(dir, path); err == nil && !generated(t, path) {
				list = append(list, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// generated says whether a Go file says of itself that it was written by a command.
func generated(t *testing.T, path string) bool {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	head := make([]byte, 512)
	n, _ := file.Read(head)
	text := string(head[:n])
	return strings.Contains(text, "Code generated") && strings.Contains(text, "DO NOT EDIT")
}

// parse reads a module's own files.
func (m moduleOf) parse(t *testing.T) map[string]*ast.File {
	t.Helper()
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, name := range m.sources(t) {
		path := filepath.Join(m.root, filepath.FromSlash(m.at.Path), filepath.FromSlash(name))
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		files[m.at.Path+"/"+name] = file
	}
	return files
}

// imports lists, for each of a module's own files, what it imports.
func (m moduleOf) imports(t *testing.T) map[string][]string {
	t.Helper()
	found := map[string][]string{}
	for name, file := range m.parse(t) {
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Errorf("%s: %v", name, err)
			}
			found[name] = append(found[name], path)
		}
	}
	return found
}

// An outbound is what a service may not make or use of its own, from one package, by its import path: its type made, the
// package's default, a package function. internal/labnet exists for all three: its dialer and resolver record what they
// are asked for, and its client guards the address.
type outbound struct {
	construct, useDefault, call []string
}

var ownOutbound = map[string]outbound{
	"net": {
		construct:  []string{"Dialer", "Resolver"},
		useDefault: []string{"DefaultResolver"},
		call:       []string{"Dial", "DialTimeout", "LookupAddr", "LookupCNAME", "LookupHost", "LookupIP", "LookupMX", "LookupNS", "LookupPTR", "LookupPort", "LookupSRV", "LookupTXT"},
	},
	"net/http": {
		construct:  []string{"Client"},
		useDefault: []string{"DefaultClient", "DefaultTransport"},
		call:       []string{"Get", "Head", "Post", "PostForm"},
	},
}

// ownOutboundOf lists, for each of a module's own files, the dialer, resolver or HTTP client it makes or uses of its
// own. Its type is made by a composite literal, a conversion, new, or a variable, a field or a named type that holds it
// by value; a pointer to it makes nothing.
func (m moduleOf) ownOutboundOf(t *testing.T) map[string][]string {
	t.Helper()
	found := map[string][]string{}
	for name, file := range m.parse(t) {
		imported := map[string]string{} // the identifier a file gives net or http, and which of the two it is
		var uses []string
		for _, spec := range file.Imports {
			path, _ := strconv.Unquote(spec.Path.Value)
			if _, ok := ownOutbound[path]; !ok {
				continue
			}
			local := path[strings.LastIndex(path, "/")+1:] // imported without a name, a package is named by the last of its path
			if spec.Name != nil {
				local = spec.Name.Name
			}
			imported[local] = path
			if local == "." {
				uses = append(uses, "imports "+path+" into the file's own names")
			}
		}
		// member names the package member a selector names, as the file writes it, when it is of the kind asked for.
		member := func(sel *ast.SelectorExpr, kind func(outbound) []string) (string, bool) {
			x, ok := sel.X.(*ast.Ident)
			if !ok {
				return "", false
			}
			path, ok := imported[x.Name]
			if !ok || !slices.Contains(kind(ownOutbound[path]), sel.Sel.Name) {
				return "", false
			}
			return x.Name + "." + sel.Sel.Name, true
		}
		made := func(o outbound) []string { return o.construct }
		byValue := func(expr ast.Expr) { // what a declaration holds of the type by value
			valueTypes(expr, func(sel *ast.SelectorExpr) {
				if use, ok := member(sel, made); ok {
					uses = append(uses, "a variable, a field or a type of "+use)
				}
			})
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.CompositeLit:
				if sel, ok := node.Type.(*ast.SelectorExpr); ok {
					if use, ok := member(sel, made); ok {
						uses = append(uses, use+"{}")
					}
					break
				}
				valueTypes(node.Type, func(sel *ast.SelectorExpr) { // a slice, a map or a struct of them by value
					if use, ok := member(sel, made); ok {
						uses = append(uses, "a composite literal of "+use)
					}
				})
			case *ast.SelectorExpr:
				if use, ok := member(node, func(o outbound) []string { return o.useDefault }); ok {
					uses = append(uses, use)
				}
				if use, ok := member(node, func(o outbound) []string { return o.call }); ok {
					uses = append(uses, use+"()")
				}
			case *ast.CallExpr:
				if sel, ok := node.Fun.(*ast.SelectorExpr); ok { // a conversion makes one
					if use, ok := member(sel, made); ok {
						uses = append(uses, use+"()")
					}
				}
				if ident, ok := node.Fun.(*ast.Ident); ok && ident.Name == "new" && len(node.Args) == 1 {
					if sel, ok := node.Args[0].(*ast.SelectorExpr); ok {
						if use, ok := member(sel, made); ok {
							uses = append(uses, "new("+use+")")
						}
					}
				}
			case *ast.ValueSpec:
				byValue(node.Type)
			case *ast.Field:
				byValue(node.Type)
			case *ast.TypeSpec:
				byValue(node.Type)
			}
			return true
		})
		if len(uses) > 0 {
			found[name] = uses
		}
	}
	return found
}

// valueTypes visits the type names expr holds that are not behind a pointer: a value of net.Dialer is a dialer, a
// *net.Dialer only a reference to one.
func valueTypes(expr ast.Expr, visit func(*ast.SelectorExpr)) {
	switch e := expr.(type) {
	case *ast.StarExpr:
	case *ast.SelectorExpr:
		visit(e)
	case *ast.ParenExpr:
		valueTypes(e.X, visit)
	case *ast.ArrayType:
		valueTypes(e.Elt, visit)
	case *ast.Ellipsis:
		valueTypes(e.Elt, visit)
	case *ast.MapType:
		valueTypes(e.Key, visit)
		valueTypes(e.Value, visit)
	}
}

func TestServiceOf(t *testing.T) {
	// What is a service's, as an import path says it: its code under its module, its generated package under proto/;
	// anything else is no service's, the common packages and a shared library included.
	for path, want := range map[string]struct {
		owner     string
		generated bool
	}{
		"net/http":                              {},
		modules.Root:                            {},
		modules.Root + "/internal/labnet":       {},
		modules.Root + "/proto/common/v1":       {generated: true},
		modules.Root + "/proto/accounts/v1":     {owner: "accounts", generated: true},
		modules.Root + "/accounts/internal/api": {owner: "accounts"},
		modules.Root + "/gateway/clients":       {owner: "gateway"},
	} {
		if owner, generated := serviceOf(path); owner != want.owner || generated != want.generated {
			t.Errorf("serviceOf(%q) is %q, %t; %q, %t was expected", path, owner, generated, want.owner, want.generated)
		}
	}
}

func TestAnotherServiceCode(t *testing.T) {
	// What accounts may not import: another service's code, and a generated package that is neither the common one nor
	// its own; its own packages are its code. The gateway imports every generated package, and no service's code.
	root := modules.Root
	for path, refuse := range map[string]bool{
		root: false, root + "/internal/labnet": false, root + "/proto/common/v1": false,
		root + "/accounts/internal/api": false, root + "/proto/accounts/v1": false,
		root + "/trading/internal/api": true, root + "/proto/trading/v1": true, root + "/notifications/internal/api": true,
	} {
		if got := anotherServiceCode(path, "accounts"); got != refuse {
			t.Errorf("anotherServiceCode(%q, accounts) is %t; %t was expected", path, got, refuse)
		}
	}
	if anotherServiceCode(root+"/proto/trading/v1", "gateway") || !anotherServiceCode(root+"/trading/internal/api", "gateway") {
		t.Errorf("for the gateway: every generated package is its own to import, and no service's code is")
	}
}

func TestOwnOutboundOfSeesWhatAFileMakes(t *testing.T) {
	// The ways a file makes or takes a dialer, a resolver or an HTTP client of its own, each once, with net and http
	// imported under their names and net under another; and what it may do, which is not listed.
	const file = `package api

import (
	"net"
	"net/http"
	renamed "net"
)

type holds struct {
	net.Resolver
	client *http.Client
}

var (
	zero net.Dialer
	one  renamed.Resolver
)

func f(address string) {
	_ = net.Dialer{}
	_ = &http.Client{}
	_ = new(net.Resolver)
	_ = http.Client(*new(http.Client))
	_ = []renamed.Dialer{{}}
	_, _ = http.DefaultClient, net.DefaultResolver
	_, _ = net.Dial("tcp", address)
	_, _ = http.Get("http://" + address)
	_ = http.DefaultTransport
	_ = http.NewRequest
	_ = net.Listen
	_ = (&holds{}).client
	_ = one
}
`
	root := t.TempDir()
	dir := filepath.Join(root, "svc", "internal", "api")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "x.go"), []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	module := moduleOf{at: modules.Module{Path: "svc", Module: modules.Root + "/svc"}, root: root}
	uses := module.ownOutboundOf(t)["svc/internal/api/x.go"]
	want := []string{
		"a composite literal of renamed.Dialer", "a variable, a field or a type of net.Dialer", "a variable, a field or a type of net.Resolver",
		"a variable, a field or a type of renamed.Resolver", "http.Client()", "http.Client{}", "http.DefaultClient", "http.DefaultTransport", "http.Get()",
		"net.DefaultResolver", "net.Dial()", "net.Dialer{}", "new(http.Client)", "new(net.Resolver)",
	}
	slices.Sort(uses)
	if !slices.Equal(uses, want) {
		t.Errorf("the file's outbound uses are\n%q\nand were expected as\n%q", uses, want)
	}
}
