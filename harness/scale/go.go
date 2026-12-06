package scale

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// The Lane values of Go (PLAN §5a). Step takes the constant as text without quotes.
var (
	GoInt = Lane{Name: "int", Type: "int", Source: "source", Sink: "sink", Lit: "1", Zero: "0",
		Step: func(x, c string) string { return x + " + " + c },
		Cond: func(x string) string { return x + " >= 0" }}
	GoString = Lane{Name: "string", Type: "string", Source: "sourceString", Sink: "sinkString", Lit: `"a"`, Zero: `""`, Prefix: "s_",
		Step: func(x, c string) string { return x + ` + "` + c + `"` },
		Cond: func(x string) string { return "len(" + x + ") > 5" }}
)

func init() { RegisterLang("go", checkGo) }

// goLanes are the lanes of the options, as Lane values.
func goLanes(o Options) []Lane {
	var ls []Lane
	for _, n := range o.Lanes() {
		if n == "int" {
			ls = append(ls, GoInt)
		} else {
			ls = append(ls, GoString)
		}
	}
	return ls
}

func goUnitFile(f int) string { return fmt.Sprintf("u%04d.go", f) }

// goFileOf is the file splitter: unit i lives in file i/perFile; goFiles is how many files n units need.
func goFileOf(i, perFile int) int { return i / perFile }
func goFiles(n, perFile int) int  { return (n + perFile - 1) / perFile }

// goBench is the support file, the same text for every shape (PLAN §2.4): the selection state, the sources and sinks, and main.
// run.go has `var lanes` (the lanes that exist, their source counts and entries).
const goBench = `package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type lane struct {
	name    string
	sources int
	run     func()
}

type pass struct {
	Lane  string      ` + "`json:\"lane\"`" + `
	Src   int         ` + "`json:\"src\"`" + `
	Val   int         ` + "`json:\"val\"`" + `
	Sinks map[int]any ` + "`json:\"sinks\"`" + `
}

var (
	selLane string
	selSrc  = -1
	selVal  int
	sinks   = map[int]any{}
)

func source(k int) int {
	if selLane == "int" && selSrc == k {
		return selVal
	}
	return 100 + k
}

func sourceString(k int) string {
	if selLane == "string" && selSrc == k {
		return "src" + strconv.Itoa(selVal)
	}
	return "c" + strconv.Itoa(k)
}

func sink(j, v int) { sinks[j] = v }

func sinkString(j int, v string) { sinks[j] = v }

func main() {
	if len(os.Args) == 1 {
		for _, l := range lanes {
			l.run()
		}
		return
	}
	if len(os.Args) != 3 || os.Args[1] != "-flows" {
		fmt.Fprintln(os.Stderr, "usage: bench [-flows v1,v2,...]")
		os.Exit(2)
	}
	var vals []int
	for _, s := range strings.Split(os.Args[2], ",") {
		v, err := strconv.Atoi(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		vals = append(vals, v)
	}
	passes := []pass{}
	for _, l := range lanes {
		for k := 0; k < l.sources; k++ {
			for _, v := range vals {
				sinks = map[int]any{}
				selLane, selSrc, selVal = l.name, k, v
				l.run()
				passes = append(passes, pass{l.name, k, v, sinks})
			}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(passes); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
`

// goRun is run.go: the shape's helpers (declaration lines, written as they are), the entry of each lane (calls(l) are its lines) and
// the table of lanes with their source counts.
func goRun(lanes []Lane, sources int, helpers []string, calls func(Lane) []string) Source {
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	for _, h := range helpers {
		w.Line("")
		w.Line(h)
	}
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("func run_%s() {", l.Name))
		w.Open()
		for _, c := range calls(l) {
			w.Line(c)
		}
		w.Close()
		w.Line("}")
	}
	w.Line("")
	w.Line("var lanes = []lane{")
	w.Open()
	for _, l := range lanes {
		w.Line(fmt.Sprintf("{%q, %d, run_%s},", l.Name, sources, l.Name))
	}
	w.Close()
	w.Line("}")
	return Source{"run.go", w.Bytes()}
}

// goMod is go.mod: module scalebench and the go line of the repository's toolchain (truth/go/_meta.json).
func goMod(o Options) (Source, error) {
	ver, _, err := readToolchain(o.Root, "go")
	if err != nil {
		return Source{}, err
	}
	return Source{"go.mod", []byte("module scalebench\n\ngo " + strings.TrimPrefix(ver, "go") + "\n")}, nil
}

// checkGo builds the directory and runs it once, then once per source value with -flows, and checks the truth (PLAN §4.3).
func checkGo(dir string, m Meta) error {
	tmp, err := os.MkdirTemp("", "scalebench")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := checkToolchain(m); err != nil {
		return err
	}
	bin := filepath.Join(tmp, "bin")
	build := exec.Command("go", "build", "-o", bin, "./")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("go build: %v\n%s", err, out)
	}
	if out, err := exec.Command(bin).CombinedOutput(); err != nil {
		return fmt.Errorf("run: %v\n%s", err, out)
	}
	vals := make([]string, len(m.FlowSources))
	for i, v := range m.FlowSources {
		vals[i] = strconv.Itoa(v)
	}
	out, err := exec.Command(bin, "-flows", strings.Join(vals, ",")).Output()
	if err != nil {
		return fmt.Errorf("run -flows: %v", err)
	}
	ps, err := DecodePasses(out)
	if err != nil {
		return err
	}
	return CheckPasses(dir, ps)
}

// checkToolchain fails when the toolchain that runs is not the one the truth records (PLAN §3).
func checkToolchain(m Meta) error {
	out, err := exec.Command("go", "env", "GOVERSION").Output()
	if err != nil {
		return fmt.Errorf("go env GOVERSION: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != m.Toolchain {
		return fmt.Errorf("meta.json says toolchain %s, go %s is running", m.Toolchain, got)
	}
	return nil
}
