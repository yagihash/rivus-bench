package library

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/yagihash/rivus-bench/harness/axes"
	"github.com/yagihash/rivus-bench/harness/gen"
)

const (
	rtModule = "github.com/yagihash/rivus-bench" // the root module, which holds the runtime
	rtImport = "rt \"" + rtModule + "/harness/rt/go\""
	libPath  = "examplelib"
	userPath = "exampleuser"
	toRoot   = "../../../.." // from library/<lang>/<tree>/<id>
)

// The types of a set's rows and the roles of its units, in the order they are written.
var (
	types = []string{"int", "string"}
	roles = []string{"Flow", "Ctrl", "Ctrl2"}
)

// wrappers are the source and the sink of the two types, at the end of gate.go. They are added after the probes, so that they have none.
const wrappers = `
func source() int { return rt.Source() }

func sink(v int) { rt.Sink(v) }

func sourceString() string { return rt.SourceString() }

func sinkString(v string) { rt.SinkString(v) }
`

var goVersionLine = regexp.MustCompile(`(?m)^go\s+(\d+(?:\.\d+)*)\s*$`)

// readGoVersion is the go version of the root module, which the modules of the fixtures take.
func readGoVersion(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	m := goVersionLine.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("library: go.mod has no go line")
	}
	return string(m[1]), nil
}

// renderGo is the files of the fixture of the cell and of its user's program, each by path below its directory.
func renderGo(goVersion string, c Cell, t Table) (fixture, user map[string][]byte, errs []string) {
	var units, defaults, funcs, table []string
	for _, typ := range types {
		s, ok := axes.SlotsOf("go", typ)
		if !ok {
			return nil, nil, []string{"no type slots for " + typ}
		}
		for _, role := range roles {
			name := role + s.N
			fill := strings.NewReplacer("{F}", name, "{T}", s.T, "{SRC}", s.Src, "{SINK}", s.Sink, "{K}", s.K)
			lines := t.Lib
			switch role {
			case "Ctrl":
				lines = t.Ctrl.apply(lines)
			case "Ctrl2":
				lines = t.Ctrl2.apply(lines)
			}
			units = append(units, fill.Replace(strings.Join(lines, "\n")))
			defaults = append(defaults, fill.Replace(strings.Join(t.Default, "\n")))
			fn := "Run" + name
			funcs = append(funcs, fmt.Sprintf("func %s() {\n%s\n}", fn, fill.Replace(strings.Join(t.User, "\n"))))
			table = append(table, fmt.Sprintf("%q: %s,", fn, fn))
		}
	}

	// probed is a file in gofmt's form with the entry probes in it. A probe goes right after the opening brace, so the result is not
	// gofmt-clean: to format it again would move the positions that the probes name.
	probed := func(name, text string) []byte {
		src, err := format.Source([]byte(text))
		if err != nil {
			errs = append(errs, name+": "+err.Error())
			return nil
		}
		out, perrs := gen.InsertProbesIn(name, src)
		errs = append(errs, perrs...)
		return out
	}

	imports := "import (\n\t\"" + libPath + "/gate\"\n\n\t" + rtImport + "\n)\n\n"
	gate := probed("gate/gate.go", "package gate\n\nimport (\n\t"+rtImport+"\n)\n\n"+strings.Join(units, "\n\n")+"\n")
	main := probed("start/main.go", "package main\n\n"+imports+"func main() {\n"+strings.Join(defaults, "\n")+"\n}\n")
	calls := probed("fixture.go", "package main\n\n"+imports+strings.Join(funcs, "\n\n")+
		"\n\nvar flowVariants = map[string]func(){\n"+strings.Join(table, "\n")+"\n}\n")

	fixture = map[string][]byte{
		"go.mod": []byte("module " + libPath + "\n\ngo " + goVersion + "\n\nrequire " + rtModule + " v0.0.0\n\nreplace " +
			rtModule + " => " + toRoot + "\n"),
		"gate/gate.go":  append(gate, wrappers...),
		"start/main.go": main,
	}
	user = map[string][]byte{
		"go.mod": []byte("module " + userPath + "\n\ngo " + goVersion + "\n\nrequire (\n\t" + libPath + " v0.0.0\n\t" + rtModule +
			" v0.0.0\n)\n\nreplace (\n\t" + libPath + " => ../../fixtures/" + c.ID() + "\n\t" + rtModule + " => " + toRoot + "\n)\n"),
		"fixture.go": calls,
		"main.go":    []byte(axes.GoDriver),
	}
	return fixture, user, errs
}
