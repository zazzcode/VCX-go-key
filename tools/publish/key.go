// key-only: tools/publish/key.go

package main

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// mapPages and specPages are the eight pages of the key the check reads beside the catalogue: the four of the port map,
// whose Counterparts cell of each row names a function, and the four service specifications, whose tables name an
// operation or a route to a row. Each is from the root of the key's tree.
var (
	mapPages  = [...]string{".zazz/project/port-map/accounts.md", ".zazz/project/port-map/gateway.md", ".zazz/project/port-map/notifications.md", ".zazz/project/port-map/trading.md"}
	specPages = [...]string{".zazz/project/services/accounts.md", ".zazz/project/services/gateway.md", ".zazz/project/services/notifications.md", ".zazz/project/services/trading.md"}
)

// A Function is a function the key names, as a cell or an entry writes it: the file it is in, from the root, and its
// name as the port map writes it: `Name`, `(*Type).Method` or `Type.Method`.
type Function struct {
	File string
	Name string
}

// Func is the function's name alone: a method's without its type.
func (f Function) Func() string { return f.Name[strings.LastIndex(f.Name, ".")+1:] }

// A Counterpart is a function the key names as a protected counterpart, and where it names it: a Counterparts cell of
// one of the four map pages, or the safeControl of an active entry of the catalogue (000a D-13, rule 8).
type Counterpart struct {
	Function
	Page string // the page that names it, from the root
	Line int    // the line of the page; 0 for the catalogue
}

// An Operation is what one row of an operation table of a service specification names: a route or a GraphQL field. The
// row carries a scenario when its Scenario cell is filled (000a D-13, rule 6).
type Operation struct {
	Name string // the route's path as the table writes it, or the field's name
	Path bool   // a route; false for a GraphQL field
	Row  bool   // the row carries a scenario
	Page string
	Line int
}

// A Package is a package of the key, as a file the key names is found in its tree: its name, its directory from the
// root, the import path its module gives it, and the operations its files that are neither tests nor generated declare,
// each by name (000a D-13, rules 7 and 8).
type Package struct {
	Name       string
	Dir        string
	ImportPath string
	Functions  []string

	byFile map[string][]string // the operations of each file of the package, by its path from the root
}

// A Sink is where an active entry's weakness is: the file its source names, the operations of its package that are
// weak, and the others of that package, which are safe (000a D-13, rule 7).
type Sink struct {
	File string
	Weak []string
	Safe []string
}

// A Key is what the check reads in the key and the tree it checks does not hold. The command reads it once from the
// key's tree it is given (ReadKey) and hands it to Check and to Make as a value, so that a test gives fixture ones as it
// gives a fixture tree.
type Key struct {
	Entries      []catalogEntry
	Counterparts []Counterpart
	Operations   []Operation
	Packages     map[string]*Package // by directory, from the root
	Sinks        []Sink
}

// ReadKey reads the Key of the key's tree at repoRoot. A page that cannot be read as the tool expects is one error
// naming the file and the line. A directory the key does not hold is left out of Packages: no test of it can be in a
// tree made from the key, so nothing of it can be named in one.
func ReadKey(ctx context.Context, repoRoot string) (Key, error) {
	key := Key{Packages: map[string]*Package{}}
	if err := ctx.Err(); err != nil {
		return key, err
	}
	entries, err := readCatalog(ctx, repoRoot)
	if err != nil {
		return key, err
	}
	key.Entries = entries
	for _, page := range mapPages {
		text, err := readPage(ctx, repoRoot, page)
		if err != nil {
			return key, err
		}
		found, err := readCounterparts(page, text)
		if err != nil {
			return key, err
		}
		key.Counterparts = append(key.Counterparts, found...)
	}
	for _, page := range specPages {
		text, err := readPage(ctx, repoRoot, page)
		if err != nil {
			return key, err
		}
		found, err := readOperations(page, text)
		if err != nil {
			return key, err
		}
		key.Operations = append(key.Operations, found...)
	}
	if err := key.readGo(ctx, repoRoot); err != nil {
		return key, err
	}
	return key, nil
}

// readGo reads what the key's Go files say of the sinks and the counterparts: the package each sits in, and which
// operations of a sink's package are weak and which are safe.
func (k *Key) readGo(ctx context.Context, root string) error {
	var sinks []Sink
	dirs := map[string]bool{}
	for _, e := range k.Entries {
		if !e.active() {
			continue
		}
		file, function := sourceOf(e.Source)
		if file == "" {
			continue
		}
		sinks = append(sinks, Sink{File: file, Weak: namesOf(function)})
		dirs[path.Dir(file)] = true
		k.Counterparts = append(k.Counterparts, counterpartsOf(e)...)
	}
	for _, c := range k.Counterparts {
		dirs[path.Dir(c.File)] = true
	}
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		pkg, err := readPackage(ctx, root, dir)
		if err != nil {
			return err
		}
		if pkg != nil {
			k.Packages[dir] = pkg
		}
	}
	// A source that names no function is the file: its weakness is in what the file holds, so its operations are the
	// file's. Of a package the key does not hold there is nothing to read.
	for i, s := range sinks {
		pkg := k.Packages[path.Dir(s.File)]
		if pkg == nil {
			continue
		}
		if len(s.Weak) == 0 {
			sinks[i].Weak = pkg.byFile[s.File]
		}
	}
	weak := map[string]map[string]bool{} // by directory, the operations no sink leaves safe
	for _, s := range sinks {
		if weak[path.Dir(s.File)] == nil {
			weak[path.Dir(s.File)] = map[string]bool{}
		}
		for _, w := range s.Weak {
			weak[path.Dir(s.File)][w] = true
		}
	}
	for _, s := range sinks {
		pkg := k.Packages[path.Dir(s.File)]
		if pkg == nil || len(s.Weak) == 0 {
			continue
		}
		for _, f := range pkg.Functions {
			if !weak[path.Dir(s.File)][f] {
				s.Safe = append(s.Safe, f)
			}
		}
		k.Sinks = append(k.Sinks, s)
	}
	return nil
}

// namesOf is the one name a cell gives when it gives one: "" for none.
func namesOf(function string) []string {
	if function == "" {
		return nil
	}
	return []string{Function{Name: function}.Func()}
}

// counterpartsOf are the counterparts an active entry names: its safeControl and each of its safeControls, where one
// names a function after its file.
func counterpartsOf(e catalogEntry) []Counterpart {
	var out []Counterpart
	for _, source := range append([]string{e.SafeControl}, e.SafeControls...) {
		if file, function := sourceOf(source); file != "" && function != "" {
			out = append(out, Counterpart{Function: Function{File: file, Name: function}, Page: catalogFile})
		}
	}
	return out
}

// sourceOf splits the function from the file that names it, as a source is written: the file from the root, a middle
// dot, and the function. Either is "" when it is not named.
func sourceOf(source string) (file, function string) {
	file, function, _ = strings.Cut(source, " · ")
	return strings.TrimSpace(file), strings.TrimSpace(function)
}

// readPackage reads the package in dir under root: the name its files give, the import path of its module, and the
// operations its files declare. It answers nil when the key holds no file there that is neither a test nor generated.
func readPackage(ctx context.Context, root, dir string) (*Package, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	full := filepath.Join(root, filepath.FromSlash(dir))
	entries, err := os.ReadDir(full)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("check: read %s: %w", dir, err)
	}
	pkg := &Package{Dir: dir, byFile: map[string][]string{}}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(full, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("check: read %s: %w", path.Join(dir, e.Name()), err)
		}
		if generated(data) {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), e.Name(), data, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("%s: does not parse: %w", path.Join(dir, e.Name()), err)
		}
		pkg.Name = parsed.Name.Name
		var names []string
		for _, decl := range parsed.Decls {
			if fn, is := decl.(*ast.FuncDecl); is {
				names = append(names, fn.Name.Name)
			}
		}
		pkg.byFile[path.Join(dir, e.Name())] = names
		pkg.Functions = append(pkg.Functions, names...)
	}
	if pkg.Name == "" {
		return nil, nil
	}
	if pkg.ImportPath, err = importPath(ctx, root, dir); err != nil {
		return nil, err
	}
	return pkg, nil
}

var reModuleLine = regexp.MustCompile(`(?m)^module[ \t]+([^ \t\n]+)`)

// importPath is the import path of a directory of the key: the module path of the nearest go.mod above it, and the
// directory under that module.
func importPath(ctx context.Context, root, dir string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	for d := dir; ; d = path.Dir(d) {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(d), "go.mod"))
		switch {
		case err == nil:
			m := reModuleLine.FindSubmatch(data)
			if m == nil {
				return "", fmt.Errorf("check: %s: no module line", path.Join(d, "go.mod"))
			}
			module := strings.Trim(string(m[1]), `"`)
			if under := strings.TrimPrefix(strings.TrimPrefix(dir, d), "/"); under != "" {
				return module + "/" + under, nil
			}
			return module, nil
		case !os.IsNotExist(err):
			return "", fmt.Errorf("check: read %s: %w", path.Join(d, "go.mod"), err)
		case d == ".":
			return "", fmt.Errorf("check: no go.mod above %s in the key", dir)
		}
	}
}

func readPage(ctx context.Context, root, page string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(page)))
	if err != nil {
		return "", fmt.Errorf("check: read %s: %w", page, err)
	}
	return string(data), nil
}

func pageError(page string, line int, format string, args ...any) error {
	return fmt.Errorf("%s:%d: cannot be read as the check expects: %s", page, line, fmt.Sprintf(format, args...))
}

// generated says whether a generator wrote a Go file: one of its first ten lines says so, its leading blanks set aside.
func generated(data []byte) bool {
	for i, line := range strings.Split(string(data), "\n") {
		if i == 10 {
			break
		}
		if strings.HasPrefix(strings.TrimLeft(line, " \t"), "// Code generated ") {
			return true
		}
	}
	return false
}
