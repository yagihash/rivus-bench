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
	toRoot   = "../../../.." // from library/<lang>/fixtures/<id>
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

// renderGo is the files of a fixture of the table, each by path below its directory.
func renderGo(goVersion string, t Table) (files map[string][]byte, errs []string) {
	var libs, funcs, calls []string
	for _, u := range units("go") {
		s, ok := axes.SlotsOf("go", u.typ)
		if !ok {
			return nil, []string{"no type slots for " + u.typ}
		}
		fill := strings.NewReplacer("{F}", u.name, "{T}", s.T, "{SRC}", s.Src, "{SINK}", s.Sink, "{K}", s.K)
		lib, body := t.Lib, t.On
		switch u.role {
		case "Ctrl":
			body = t.Off
		case "Ctrl2":
			lib = t.Ctrl2.apply(lib)
		}
		libs = append(libs, fill.Replace(strings.Join(lib, "\n")))
		funcs = append(funcs, fmt.Sprintf("func %s() {\n%s\n}", u.mainFunc(), fill.Replace(strings.Join(body, "\n"))))
		calls = append(calls, u.mainFunc()+"()")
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

	gate := probed("gate/gate.go", "package gate\n\nimport (\n\t"+rtImport+"\n)\n\n"+strings.Join(libs, "\n\n")+"\n")
	main := probed("start/main.go", "package main\n\nimport (\n\t\""+libPath+"/gate\"\n\n\t"+rtImport+"\n)\n\n"+
		strings.Join(funcs, "\n\n")+"\n\nfunc main() {\n"+strings.Join(calls, "\n")+"\n}\n")

	return map[string][]byte{
		"go.mod": []byte("module " + libPath + "\n\ngo " + goVersion + "\n\nrequire " + rtModule + " v0.0.0\n\nreplace " +
			rtModule + " => " + toRoot + "\n"),
		"gate/gate.go":  append(gate, wrappers...),
		"start/main.go": main,
	}, errs
}
