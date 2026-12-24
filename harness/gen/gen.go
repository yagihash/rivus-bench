// Package gen renders the Go fixtures from templates/go/*.tmpl and the table.
// Stdlib only; output is deterministic.
package gen

import (
	"bytes"
	"embed"
	"fmt"
	"go/ast"
	gobuild "go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"text/template"
	"unicode/utf8"

	"github.com/yagihash/rivus-bench/harness/table"
)

const (
	// K is the loop bound of the templates (§2.1) and MaxD the static limit of rt.D() per run.
	K    = 2
	MaxD = 6
	file = "fixture.go"
)

//go:embed driver.tmpl
var driverFS embed.FS

// ID is the fixture id: <kind>--<variant> lower-cased and normalized to [a-z0-9-] (§3).
func ID(r table.Row) string {
	id := norm(r.Kind)
	if r.Variant != "-" {
		id += "--" + norm(r.Variant)
	}
	return id
}

func norm(s string) string {
	b := []byte(strings.ToLower(s))
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			b[i] = '-'
		}
	}
	return strings.Trim(string(b), "-")
}

// Render renders one template for a row. The data are Kind, Variant, K and Op.
func Render(name, text string, r table.Row) ([]byte, error) {
	t, err := template.New(name).Option("missingkey=error").Funcs(template.FuncMap{"probe": probe, "eprobe": eprobe, "rtuse": func() string { return rtUseMarker }}).Parse(text)
	if err != nil {
		return nil, fmt.Errorf("%s: template does not parse: %w", name, err)
	}
	var buf bytes.Buffer
	// Op is the lexeme of a machine row's operator; empty for the other rows.
	op, _ := table.OperatorLexeme(r.Variant)
	if r.Split != "machine" {
		op = ""
	}
	// Pkg is the import path of the fixture's own directory, for a template that adds a package to it (splitFiles).
	data := map[string]any{"Kind": r.Kind, "Variant": r.Variant, "K": K, "Op": op, "Pkg": "github.com/yagihash/rivus-bench/fixtures/go/" + ID(r)}
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return resolveRtUse(buf.Bytes()), nil
}

// rtUseMarker is what `{{rtuse}}` writes; resolveRtUse replaces it with the import list of the Rust runtime module (`{d, p, t}`),
// leaving `d` out when the rest of the fixture never calls it, so a template needs no list of variants that use `d`.
const rtUseMarker = "\x00rtuse\x00"

var callD = regexp.MustCompile(`\bd\(\)`)

func rustIdentByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// rustRawStringAt reports whether src[i:] starts a raw string: `r`, any number of `#`, `"`.
func rustRawStringAt(src []byte, i int) bool {
	j := i + 1
	for j < len(src) && src[j] == '#' {
		j++
	}
	return j < len(src) && src[j] == '"'
}

// rustRawPrefixAt reports whether the `r` at src[i] starts a raw string: no identifier byte before it, or only the `b` / `c` of a
// raw byte / C string (`br"x"`, `cr"x"`) that has none before it.
func rustRawPrefixAt(src []byte, i int) bool {
	if i > 0 && (src[i-1] == 'b' || src[i-1] == 'c') {
		i--
	}
	return i == 0 || !rustIdentByte(src[i-1])
}

// rustSkipString returns the index after the string literal whose opening quote is src[i] (a backslash escapes the next byte).
func rustSkipString(src []byte, i int) int {
	for i++; i < len(src); i++ {
		switch src[i] {
		case '\\':
			i++
		case '"':
			return i + 1
		}
	}
	return len(src)
}

// rustCharLen is the length of the char literal that src starts with (`'x'`, `'\n'`, `'\u{41}'`, a multi-byte char), or 0 when it is a lifetime.
func rustCharLen(src []byte) int {
	if len(src) < 3 {
		return 0
	}
	if src[1] == '\\' {
		if k := bytes.IndexByte(src[2:], '\''); k >= 0 && k < 10 {
			return k + 3
		}
		return 0
	}
	_, size := utf8.DecodeRune(src[1:])
	if 1+size < len(src) && src[1+size] == '\'' {
		return size + 2
	}
	return 0
}

// SkipRustLiteral returns the index after the string, raw string or char literal that starts at src[i], or i when none starts there
// (a lifetime `'a` is none).
func SkipRustLiteral(src []byte, i int) int {
	switch {
	case src[i] == '"':
		return rustSkipString(src, i)
	case src[i] == 'r' && rustRawPrefixAt(src, i) && rustRawStringAt(src, i):
		j := i + 1
		for src[j] == '#' {
			j++
		}
		hashes := j - i - 1
		end := bytes.Index(src[j+1:], append([]byte{'"'}, bytes.Repeat([]byte{'#'}, hashes)...))
		if end < 0 {
			return len(src)
		}
		return j + 1 + end + 1 + hashes
	case src[i] == '\'':
		if n := rustCharLen(src[i:]); n > 0 {
			return i + n
		}
	}
	return i
}

// callsD reports whether src calls the runtime function `d()`. It ignores comments (`//`, and `/* */` which nests in Rust)
// and method calls (`x.d()`). The one limit left: `d` passed by name (`f(d)`) is not a call and is missed, so the
// import is left out there. String literals (also raw and byte ones) and char literals are skipped: a comment marker or a `d()` inside one
// is no comment and no call (a lifetime `'a` is not a char literal).
func callsD(src []byte) bool {
	var code []byte
	for i := 0; i < len(src); {
		switch {
		case bytes.HasPrefix(src[i:], []byte("//")):
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case bytes.HasPrefix(src[i:], []byte("/*")):
			depth := 0
			for i < len(src) {
				if bytes.HasPrefix(src[i:], []byte("/*")) {
					depth++
					i += 2
				} else if bytes.HasPrefix(src[i:], []byte("*/")) {
					depth--
					i += 2
					if depth == 0 {
						break
					}
				} else {
					i++
				}
			}
			code = append(code, ' ')
		case src[i] == '"':
			i = rustSkipString(src, i)
			code = append(code, ' ')
		case src[i] == 'r' && rustRawPrefixAt(src, i) && rustRawStringAt(src, i):
			j := i + 1
			for src[j] == '#' {
				j++
			}
			hashes := j - i - 1
			end := bytes.Index(src[j+1:], append([]byte{'"'}, bytes.Repeat([]byte{'#'}, hashes)...))
			if end < 0 {
				i = len(src)
			} else {
				i = j + 1 + end + 1 + hashes
			}
			code = append(code, ' ')
		case src[i] == '\'':
			if n := rustCharLen(src[i:]); n > 0 {
				i += n
				code = append(code, ' ')
			} else { // a lifetime
				code = append(code, src[i])
				i++
			}
		default:
			code = append(code, src[i])
			i++
		}
	}
	for _, m := range callD.FindAllIndex(code, -1) {
		j := m[0]
		for j > 0 && (code[j-1] == ' ' || code[j-1] == '\t' || code[j-1] == '\n') {
			j--
		}
		if j == 0 || code[j-1] != '.' {
			return true
		}
	}
	return false
}

func resolveRtUse(out []byte) []byte {
	m := []byte(rtUseMarker)
	if !bytes.Contains(out, m) {
		return out
	}
	list := "{p, t}"
	if callsD(bytes.ReplaceAll(out, m, nil)) {
		list = "{d, p, t}"
	}
	return bytes.ReplaceAll(out, m, []byte(list))
}

func parse(src []byte) (*token.FileSet, *ast.File, error) { return parseNamed(file, src) }

func parseNamed(name string, src []byte) (*token.FileSet, *ast.File, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	return fset, f, err
}

// funcName is the probe name of a declaration: F, or T.M for a method.
func funcName(d *ast.FuncDecl) string {
	if d.Recv == nil || len(d.Recv.List) == 0 {
		return d.Name.Name
	}
	t := d.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.ParenExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name + "." + d.Name.Name
		default:
			return "?." + d.Name.Name
		}
	}
}

// stdImporter resolves the standard library from GOROOT's source (so `iter.Seq`, `maps.Keys`
// and `slices.Values` have their types) and leaves every other import unresolved: the
// fixture's own module (the rt package) is not type-checked here. One importer serves the
// whole process, with a file set of its own, because loading a package is the slow part.
type stdImporter struct{}

var (
	srcMu       sync.Mutex
	srcImporter types.Importer
)

func (stdImporter) Import(path string) (*types.Package, error) {
	if st, err := os.Stat(filepath.Join(gobuild.Default.GOROOT, "src", filepath.FromSlash(path))); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("imports other than the standard library are not resolved here: %s", path)
	}
	srcMu.Lock()
	defer srcMu.Unlock()
	if srcImporter == nil {
		srcImporter = importer.ForCompiler(token.NewFileSet(), "source", nil)
	}
	return srcImporter.Import(path)
}

// Module resolves the packages of one program from their sources, so that the probes of a file whose types are declared in another
// package of the program can be inserted; what is not a package of the program is left to stdImporter. A nil *Module has no package.
// Each package is type-checked once, whoever imports it. The sources may be those before or after the probes: the types are the same.
// A Module is not safe for concurrent use.
type Module struct {
	fset *token.FileSet
	srcs map[string][][]byte       // the files of each package, by import path
	pkgs map[string]*types.Package // the packages checked so far; nil while one is being checked
}

// NewModule returns the Module of the packages in srcs: the source of each file of a package, by the package's import path.
func NewModule(srcs map[string][][]byte) *Module {
	return &Module{fset: token.NewFileSet(), srcs: srcs, pkgs: map[string]*types.Package{}}
}

// Import implements types.Importer.
func (m *Module) Import(path string) (*types.Package, error) {
	if m == nil || m.srcs[path] == nil {
		return stdImporter{}.Import(path)
	}
	if p, ok := m.pkgs[path]; ok {
		if p == nil {
			return nil, fmt.Errorf("import cycle through %s", path)
		}
		return p, nil
	}
	m.pkgs[path] = nil
	var files []*ast.File
	for i, src := range m.srcs[path] {
		f, err := parser.ParseFile(m.fset, fmt.Sprintf("%s/%d.go", path, i), src, parser.SkipObjectResolution)
		if err != nil {
			delete(m.pkgs, path)
			return nil, err
		}
		files = append(files, f)
	}
	// a type error leaves the types it touches unknown, which rangeFuncs reports where a loop needs one of them
	conf := types.Config{Importer: m, Error: func(error) {}, GoVersion: goVersion}
	p, _ := conf.Check(path, m.fset, files, nil)
	m.pkgs[path] = p
	return p, nil
}

const goVersion = "go1.23"

// rangeFuncs returns the range statements of f that range over a function (Go 1.23 iterators),
// whose body is a synthesized function the iterator calls. The file is type-checked with the
// other files of its package, the standard library (a std iterator such as `slices.Values(s)`
// or `maps.Keys(m)` is a function too) and the packages of m resolved, and the other imports
// left unresolved: a range expression whose type that leaves unknown is an error, so a loop is
// never skipped silently.
func rangeFuncs(m *Module, fset *token.FileSet, f *ast.File, others ...*ast.File) (map[*ast.RangeStmt]bool, []string) {
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: m, Error: func(error) {}, GoVersion: goVersion}
	conf.Check("main", fset, append([]*ast.File{f}, others...), info) // the other files of the package give the types its own declarations need
	out := map[*ast.RangeStmt]bool{}
	var errs []string
	ast.Inspect(f, func(n ast.Node) bool {
		if rs, ok := n.(*ast.RangeStmt); ok {
			t := info.TypeOf(rs.X)
			if t == nil || t == types.Typ[types.Invalid] {
				p := fset.Position(rs.Pos())
				errs = append(errs, fmt.Sprintf("%s:%d:%d: the type of the range expression is unknown (only the standard library and the program's own packages are resolved)", p.Filename, p.Line, p.Column))
			} else if _, ok := t.Underlying().(*types.Signature); ok {
				out[rs] = true
			}
		}
		return true
	})
	return out, errs
}

// parseOthers parses the other files of a package into fset.
func parseOthers(fset *token.FileSet, others [][]byte) ([]*ast.File, error) {
	var out []*ast.File
	for i, o := range others {
		g, err := parser.ParseFile(fset, fmt.Sprintf("other%d.go", i), o, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

// probeSite is a function body that needs a probe: the position that names it, its
// name and the body.
type probeSite struct {
	pos  token.Pos
	name string
	body *ast.BlockStmt
}

// sites lists the bodies of the function literals and the range-over-func loops inside
// n, in source order, with their ids: "func-lit" for a function literal and
// "range-body" for a range-over-func loop body (the position in front makes them
// unique, §3).
func sites(n ast.Node, rf map[*ast.RangeStmt]bool, out *[]probeSite) {
	ast.Inspect(n, func(x ast.Node) bool {
		var body *ast.BlockStmt
		var id string
		switch x := x.(type) {
		case *ast.FuncLit:
			id = "func-lit"
			body = x.Body
		case *ast.RangeStmt:
			if !rf[x] {
				return true
			}
			id = "range-body"
			body = x.Body
		default:
			return true
		}
		*out = append(*out, probeSite{x.Pos(), id, body})
		sites(body, rf, out) // the body's own literals; the range statement's other parts have none that matter here
		return false
	})
}

// InsertProbes writes the entry probe rt.P("fixture.go:<line>:<col> <Name>") right after the
// opening brace of every function declaration and function literal, and rt.PB("...")
// after that of every range-over-func loop body. The committed fixture holds no `defer`
// of the probe: harness/wrap makes it `defer rt.P("...")()` (the exit hook that records how
// the call ends, §2.4) on the copy take-truth runs.
// The text goes on the brace's line, so no line moves; the brace has to end its line so
// that no column moves either. Positions come from the source before the insertion.
// It writes no rt.S (after a defer statement) or rt.G (in front of a go statement) either:
// harness/wrap adds them to the copy take-truth runs, so the committed fixture has the
// defers and statements of the template only.
// Output is not gofmt-ed.
func InsertProbes(src []byte) ([]byte, []string) { return insertProbes(nil, file, src) }

// InsertProbesIn is InsertProbes for another file of the same package as the others (a combos fixture's carrier.go): the file is
// probed under its own path, and the others (their source, fixture.go for one) are type-checked with it, so a range expression whose
// type is declared there is known.
func InsertProbesIn(name string, src []byte, others ...[]byte) ([]byte, []string) {
	return insertProbes(nil, name, src, others...)
}

// InsertProbesIn is InsertProbesIn for a file of a program that has several packages: those of m are resolved too.
func (m *Module) InsertProbesIn(name string, src []byte, others ...[]byte) ([]byte, []string) {
	return insertProbes(m, name, src, others...)
}

// insertProbes is InsertProbes for the file name, which the callee ids carry (a package
// of its own in the fixture directory has a path such as "dep/dep.go", see splitFiles).
func insertProbes(m *Module, name string, src []byte, others ...[]byte) ([]byte, []string) {
	fset, f, err := parseNamed(name, src)
	if err != nil {
		return nil, []string{err.Error()}
	}
	of, err := parseOthers(fset, others)
	if err != nil {
		return nil, []string{err.Error()}
	}
	rf, errs := rangeFuncs(m, fset, f, of...)
	var all []probeSite
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if d.Body == nil {
				continue
			}
			all = append(all, probeSite{d.Name.Pos(), funcName(d), d.Body})
			sites(d.Body, rf, &all)
		case *ast.GenDecl:
			sites(d, rf, &all)
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].body.Lbrace < all[j].body.Lbrace })
	type edit struct {
		off  int
		text string
	}
	var edits []edit
	for _, s := range all {
		p := fset.Position(s.pos)
		lb := fset.Position(s.body.Lbrace)
		if rest := src[lb.Offset+1:]; len(rest) > 0 && rest[0] != '\n' && !bytes.HasPrefix(rest, []byte("\r\n")) {
			errs = append(errs, fmt.Sprintf("%s:%d:%d: the opening brace of %s must end its line", file, lb.Line, lb.Column, s.name))
			continue
		}
		id := fmt.Sprintf("%s:%d:%d %s", name, p.Line, p.Column, s.name)
		text := fmt.Sprintf("rt.P(%q)", id)
		if s.name == "range-body" { // the wrapper must not defer it: a defer in a loop body belongs to the enclosing function (§2.3)
			text = fmt.Sprintf("rt.PB(%q)", id)
		}
		edits = append(edits, edit{lb.Offset + 1, text})
	}
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].off < edits[j].off })
	var out bytes.Buffer
	last := 0
	for _, e := range edits {
		out.Write(src[last:e.off])
		out.WriteString(e.text)
		last = e.off
	}
	out.Write(src[last:])
	return out.Bytes(), errs
}

// Unprobed lists the function declarations, function literals and range-over-func loop
// bodies of a generated fixture whose first statement is not a probe, rt.P(...) or rt.PB(...). It finds the range-over-func loops
// as InsertProbes does.
func Unprobed(src []byte) []string { return unprobed(nil, file, src) }

// Unprobed is Unprobed for the file name of a program that has several packages, with the other files of its package: it answers
// as m.InsertProbesIn does with the same arguments.
func (m *Module) Unprobed(name string, src []byte, others ...[]byte) []string {
	return unprobed(m, name, src, others...)
}

func unprobed(m *Module, name string, src []byte, others ...[]byte) []string {
	fset, f, err := parseNamed(name, src)
	if err != nil {
		return []string{err.Error()}
	}
	of, err := parseOthers(fset, others)
	if err != nil {
		return []string{err.Error()}
	}
	rf, errs := rangeFuncs(m, fset, f, of...)
	probed := func(b *ast.BlockStmt) bool {
		if len(b.List) == 0 {
			return false
		}
		st, ok := b.List[0].(*ast.ExprStmt) // rt.P("<id>") or rt.PB("<id>")
		if !ok {
			return false
		}
		c, ok := st.X.(*ast.CallExpr)
		return ok && isRT(c, "P", "PB")
	}
	ast.Inspect(f, func(n ast.Node) bool {
		var b *ast.BlockStmt
		switch x := n.(type) {
		case *ast.FuncDecl:
			b = x.Body
		case *ast.FuncLit:
			b = x.Body
		case *ast.RangeStmt:
			if rf[x] {
				b = x.Body
			}
		}
		if b != nil && !probed(b) {
			p := fset.Position(n.Pos())
			errs = append(errs, fmt.Sprintf("%s:%d:%d: function without a probe", name, p.Line, p.Column))
		}
		return true
	})
	return errs
}

func isRT(c *ast.CallExpr, names ...string) bool {
	s, ok := c.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	if !ok || x.Name != "rt" {
		return false
	}
	for _, n := range names {
		if s.Sel.Name == n {
			return true
		}
	}
	return false
}

// Check returns the static problems of a rendered fixture: more than MaxD rt.D() per
// run (call sites, each multiplied by K for every loop around it) and more than one call
// expression on a source line, rt.T/rt.D/rt.P not counted (§8.5).
func Check(src []byte) []string {
	fset, f, err := parse(src)
	if err != nil {
		return []string{err.Error()}
	}
	var errs []string
	perLine := map[int]int{}
	funcs := map[string]*ast.FuncDecl{}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Body != nil {
			funcs[fd.Name.Name] = fd
		}
	}
	// count returns the rt.D() calls of one call of a fixture function: its own sites plus,
	// for each call of another fixture function, that function's count, each multiplied by K
	// per loop around it. Function literals count where they are written (the templates call
	// them at most where defined); methods are not followed (the templates have none).
	var count func(name string, stack []string) int
	count = func(name string, stack []string) int {
		for _, s := range stack {
			if s == name {
				if reachesD(funcs, name, map[string]bool{}) {
					errs = append(errs, fmt.Sprintf("%s: recursion through %s calls rt.D(), which cannot be bounded statically", file, name))
				}
				return 0
			}
		}
		stack = append(stack, name)
		d := 0
		var walk func(n ast.Node, mult int)
		walk = func(n ast.Node, mult int) {
			ast.Inspect(n, func(x ast.Node) bool {
				switch x := x.(type) {
				case *ast.ForStmt, *ast.RangeStmt:
					if x != n {
						walk(x, mult*K) // a loop: its whole subtree counts K times more
						return false
					}
				case *ast.CallExpr:
					if isRT(x, "D") {
						d += mult
					} else if id, ok := x.Fun.(*ast.Ident); ok && funcs[id.Name] != nil {
						d += mult * count(id.Name, stack)
					}
				}
				return true
			})
		}
		walk(funcs[name].Body, 1)
		return d
	}
	d := 0
	if funcs["fixture"] != nil {
		d = count("fixture", nil)
	}
	for _, decl := range f.Decls {
		ast.Inspect(decl, func(x ast.Node) bool {
			if c, ok := x.(*ast.CallExpr); ok && !isRT(c, "D", "T", "P", "PB", "S", "G", "Chose") {
				perLine[fset.Position(c.Pos()).Line]++
			}
			return true
		})
	}
	if d > MaxD {
		errs = append(errs, fmt.Sprintf("%s: %d rt.D() calls per run counting loops %d times (limit %d)", file, d, K, MaxD))
	}
	for _, decl := range f.Decls { // the value-flow variants (§4): a run reaches one of them
		if fd, ok := decl.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Body != nil && flowFuncRe.MatchString(fd.Name.Name) {
			if n := count(fd.Name.Name, nil); n > MaxDVariant {
				errs = append(errs, fmt.Sprintf("%s: %d rt.D() calls in the variant (limit %d)", fd.Name.Name, n, MaxDVariant))
			}
		}
	}
	var lines []int
	for l, c := range perLine {
		if c > 1 {
			lines = append(lines, l)
		}
	}
	sort.Ints(lines)
	for _, l := range lines {
		errs = append(errs, fmt.Sprintf("%s:%d: %d call expressions on one line (at most one besides rt.T/rt.D/rt.P)", file, l, perLine[l]))
	}
	return errs
}

var flowFuncRe = regexp.MustCompile(`^(flow_\w+|ctrl_[12])$`)

// reachesD reports whether the fixture function name calls rt.D() itself or through another fixture function.
func reachesD(funcs map[string]*ast.FuncDecl, name string, seen map[string]bool) bool {
	if seen[name] {
		return false
	}
	seen[name] = true
	found := false
	ast.Inspect(funcs[name].Body, func(x ast.Node) bool {
		if c, ok := x.(*ast.CallExpr); ok && !found {
			if isRT(c, "D") {
				found = true
			} else if id, ok := c.Fun.(*ast.Ident); ok && funcs[id.Name] != nil {
				found = reachesD(funcs, id.Name, seen)
			}
		}
		return !found
	})
	return found
}

// build checks and probes one rendered template and returns the files of its fixture directory.
func build(lang string, src []byte, variants []string) (map[string][]byte, []string) {
	if lang == "dart" {
		return buildDart(src, variants)
	}
	if lang == "rust" {
		return buildRust(src, variants)
	}
	src, extra, err := splitFiles(src)
	if err != nil {
		return nil, []string{err.Error()}
	}
	full := src
	driver, _ := driverFS.ReadFile("driver.tmpl")
	if len(variants) > 0 {
		// the driver reaches the variants through this map (§4: the table is checked by running)
		var names []string
		for _, v := range variants {
			n := variantName(v)
			names = append(names, "\t\""+n+"\": "+n+",\n")
		}
		full = append(append([]byte{}, src...), []byte("\n"+FlowMarker+"\n\n"+strings.Join(variants, "\n")+"\nvar flowVariants = map[string]func(){\n"+strings.Join(names, "")+"}\n")...)
		driver = bytes.Replace(driver, []byte("rt.RunFlows(nil, ss)"), []byte("rt.RunFlows(flowVariants, ss)"), 1)
		if strings.Contains(strings.Join(variants, ""), "sinkString(") || strings.Contains(strings.Join(variants, ""), "sourceString(") {
			// a string variant (§4.3): the driver offers the string ends and prints the string traces too
			driver = bytes.Replace(driver, []byte(`map[string]any{"flows": o}`), []byte(`map[string]any{"flows": o, "strings": rt.StringFlows()}`), 1)
			driver = append(driver, []byte("\n// sourceString and sinkString are the ends of the string variants (rt.SourceString, rt.SinkString).\nfunc sourceString() string { return rt.SourceString() }\nfunc sinkString(v string) { rt.SinkString(v) }\n")...)
		}
	}
	problems := Check(full)
	probed, perrs := InsertProbes(full)
	files := map[string][]byte{"fixture.go": probed, "main.go": driver}
	for name, text := range extra {
		if d, t, err := Count(text); err != nil {
			problems = append(problems, name+": "+err.Error())
		} else if d+t > 0 {
			// a mark's line is taken to be a line of fixture.go (§2.4), so a package of its own makes none
			problems = append(problems, name+": a package of its own cannot call rt.T or rt.D")
		}
		p, errs := insertProbes(nil, name, text)
		files[name], perrs = p, append(perrs, errs...)
	}
	return files, append(problems, perrs...)
}

// splitFiles cuts the rendered text of a fixture with a package of its own (ImportSpec)
// at the lines "//file: <path>": the text before the first is fixture.go, the text after
// each is the file of that path, relative to the fixture directory, such as "dep/dep.go".
// The fixture's own import path is the template's {{.Pkg}}.
func splitFiles(src []byte) ([]byte, map[string][]byte, error) {
	const marker = "//file: "
	parts := bytes.Split(src, []byte("\n"+marker))
	if len(parts) == 1 {
		return src, nil, nil
	}
	extra := map[string][]byte{}
	for _, p := range parts[1:] {
		name, text, ok := bytes.Cut(p, []byte("\n"))
		if !ok || len(name) == 0 || bytes.Contains(name, []byte("..")) || filepath.IsAbs(string(name)) {
			return nil, nil, fmt.Errorf("bad %q line in the template", marker)
		}
		extra[string(name)] = text
	}
	return append(parts[0], '\n'), extra, nil
}

// Generate writes fixtures/<lang>/<id>/{fixture.go,main.go} (Dart: fixture.dart, main.dart)
// for every template row and removes the directories of fixtures that no longer exist. All problems are returned.
func Generate(root, lang string) []string {
	rows, err := table.LoadDir(filepath.Join(root, "templates", lang, "rows"))
	if err != nil {
		return []string{err.Error()}
	}
	meanings, err := table.LoadMeaningDir(filepath.Join(root, "templates", lang, "meaning"))
	if err != nil {
		return []string{err.Error()}
	}
	variants := map[string][]string{}
	for _, m := range meanings {
		variants[m.Row] = VariantsOf(lang, m)
	}
	out := filepath.Join(root, "fixtures", lang)
	var errs []string
	want := map[string]bool{}
	if lang == "dart" {
		// The fixtures use only the SDK; the constraint pins the language version (§0.1).
		err := os.MkdirAll(out, 0o755)
		if err == nil {
			err = os.WriteFile(filepath.Join(out, "pubspec.yaml"), []byte(dartPubspec), 0o644)
		}
		if err != nil {
			errs = append(errs, err.Error())
		}
	}
	for _, r := range rows {
		if !r.Generated() || r.Pointer() {
			continue
		}
		id := ID(r)
		bad := func(m string) { errs = append(errs, id+": "+m) }
		if want[id] {
			bad("fixture id is not unique")
			continue
		}
		want[id] = true
		if r.Template == "" {
			bad("state is template but the row names no template")
			continue
		}
		text, err := os.ReadFile(filepath.Join(root, "templates", lang, r.Template))
		if err != nil {
			bad(err.Error())
			continue
		}
		src, err := Render(r.Template, string(text), r)
		if err != nil {
			bad(err.Error())
			continue
		}
		files, problems := build(lang, src, variants[r.ID()])
		for _, p := range problems {
			bad(p)
		}
		if len(problems) > 0 {
			continue
		}
		if r.State == "nondeterministic" && lang == "go" {
			// the goroutines' interleaving differs run to run: the driver repeats each run (rt.ExploreND)
			files["main.go"] = bytes.Replace(files["main.go"], []byte("rt.Explore(fixture)"), []byte("rt.ExploreND(fixture)"), 1)
		}
		if lang == "rust" {
			var crates []string
			for _, c := range rustCrateDirs {
				if _, ok := files[c+"/Cargo.toml"]; ok {
					crates = append(crates, c)
				}
			}
			files["Cargo.toml"] = cargoToml(id, crates)
		}
		dir := filepath.Join(out, id)
		if err := os.RemoveAll(dir); err != nil { // not a file left from an earlier template
			bad(err.Error())
			continue
		}
		for name, data := range files {
			if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
				bad(err.Error())
				continue
			}
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				bad(err.Error())
			}
		}
	}
	if ents, err := os.ReadDir(out); err == nil {
		for _, e := range ents {
			if e.IsDir() && !want[e.Name()] && !strings.HasPrefix(e.Name(), ".") {
				if err := os.RemoveAll(filepath.Join(out, e.Name())); err != nil {
					errs = append(errs, err.Error())
				}
			}
		}
	}
	sort.Strings(errs)
	return errs
}

// Count returns the static number of rt.D() call sites and rt.T marks of a fixture
// (each site once, loops not multiplied; COVERAGE.md shows them).
func Count(src []byte) (d, t int, err error) {
	text, _, _ := strings.Cut(string(src), FlowMarker) // the variants are not part of the row's run
	_, f, err := parse([]byte(text))
	if err != nil {
		return 0, 0, err
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if isRT(c, "D") {
				d++
			} else if isRT(c, "T") {
				t++
			}
		}
		return true
	})
	return d, t, nil
}
