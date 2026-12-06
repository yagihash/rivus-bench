package scale

import (
	"fmt"
	"strings"
)

// The -pkgs form of Go (PLAN §1.10): chain as a line of packages p0 ... p(P-1) and dispatch as a star (api holds the interface, p<k>
// the implementations, the entry package main imports all). Module scalebench; every name that crosses a package is exported
// (C0, SC0 for the string lane); the support code is the package bench. The rows are those of the unsplit shape, at the positions
// of the split files (`p1/u0000.go:3:2`).

// goPkgBench is bench/bench.go: the selection state and the sources and sinks, exported.
const goPkgBench = `package bench

import "strconv"

var (
	SelLane string
	SelSrc  = -1
	SelVal  int
	Sinks   = map[int]any{}
)

func Source(k int) int {
	if SelLane == "int" && SelSrc == k {
		return SelVal
	}
	return 100 + k
}

func SourceString(k int) string {
	if SelLane == "string" && SelSrc == k {
		return "src" + strconv.Itoa(SelVal)
	}
	return "c" + strconv.Itoa(k)
}

func Sink(j, v int) { Sinks[j] = v }

func SinkString(j int, v string) { Sinks[j] = v }
`

// goPkgMain is bench.go of the package main: the text of goBench from main on, with the state taken from package bench.
func goPkgMain() []byte {
	tail := goBench[strings.Index(goBench, "func main()"):]
	tail = strings.NewReplacer("selLane, selSrc, selVal", "bench.SelLane, bench.SelSrc, bench.SelVal",
		"sinks = ", "bench.Sinks = ", "v, sinks}", "v, bench.Sinks}").Replace(tail)
	head := goBench[:strings.Index(goBench, "var (\n\tselLane")]
	head = strings.Replace(head, "\t\"strings\"\n)", "\t\"strings\"\n\n\t\"scalebench/bench\"\n)", 1)
	return []byte(head + tail)
}

// goExp is the exported name of a unit: C0, SC0.
func goExp(l Lane, letter string, i int) string {
	return fmt.Sprintf("%s%s%d", strings.ToUpper(l.Prefix[:min(1, len(l.Prefix))]), letter, i)
}

// goBenchName is the exported support function of a lane's function: bench.Sink, bench.SourceString.
func goBenchName(l Lane, f string) string {
	if l.Name == "string" {
		return "bench." + f + "String"
	}
	return "bench." + f
}

// goPkgRange is the units [lo, hi) of package k: N/P each, the remainder spread to the first ones.
func goPkgRange(o Options, k int) (lo, hi int) { return k * o.N / o.Pkgs, (k + 1) * o.N / o.Pkgs }

// goPkgFile is the file f of package k.
func goPkgFile(k, f int) string { return fmt.Sprintf("p%d/%s", k, goUnitFile(f)) }

// goPkgRun is run.go: it imports bench if useBench and the packages in imps and the entry of each lane is the lines calls(l).
func goPkgRun(lanes []Lane, sources int, useBench bool, imps []string, calls func(Lane, *Writer)) Source {
	w := &Writer{Indent: "\t"}
	w.Line("package main")
	w.Line("")
	w.Line("import (")
	w.Open()
	if useBench {
		w.Line(`"scalebench/bench"`)
	}
	for _, p := range imps {
		w.Line(fmt.Sprintf("%q", "scalebench/"+p))
	}
	w.Close()
	w.Line(")")
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("func run_%s() {", l.Name))
		w.Open()
		calls(l, w)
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

// goChainPkgs renders chain over P packages in a line: the last function of p_k calls the first of p_(k+1).
func goChainPkgs(o Options) (Program, error) {
	shape, _ := ShapeByName("chain")
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	sinkPos, sinkFn, srcPos := map[string]map[int]string{}, map[string]map[int]string{}, map[string]map[int]string{}
	for _, l := range lanes {
		sinkPos[l.Name], sinkFn[l.Name], srcPos[l.Name] = map[int]string{}, map[int]string{}, map[int]string{}
	}
	var srcs []Source
	for k := 0; k < o.Pkgs; k++ {
		lo, hi := goPkgRange(o, k)
		for f := 0; f*o.PerFile < hi-lo; f++ {
			file := goPkgFile(k, f)
			w := &Writer{Indent: "\t"}
			w.Line(fmt.Sprintf("package p%d", k))
			w.Line("")
			w.Line("import (")
			w.Open()
			w.Line(`"scalebench/bench"`)
			if k+1 < o.Pkgs && lo+min(hi-lo, (f+1)*o.PerFile) == hi {
				w.Line(fmt.Sprintf("%q", fmt.Sprintf("scalebench/p%d", k+1)))
			}
			w.Close()
			w.Line(")")
			for i := lo + f*o.PerFile; i < min(hi, lo+(f+1)*o.PerFile); i++ {
				for _, l := range lanes {
					rec := func(id int, arg string) {
						p := w.Tok(goBenchName(l, "Sink") + "(")
						w.Tok(fmt.Sprintf("%d, %s)", id, arg))
						w.End()
						sinkPos[l.Name][id], sinkFn[l.Name][id] = p.At(file), goExp(l, "C", i)
					}
					w.Line("")
					w.Line(fmt.Sprintf("func %s(x, y %s) {", goExp(l, "C", i), l.Type))
					w.Open()
					rec(i, "x")
					switch {
					case i+1 == hi && i+1 < o.N:
						w.Line(fmt.Sprintf("p%d.%s(x, y)", k+1, goExp(l, "C", i+1)))
					case i+1 < o.N:
						w.Line(fmt.Sprintf("%s(x, y)", goExp(l, "C", i+1)))
					default:
						rec(o.N, "y")
						w.Line(fmt.Sprintf("z := %s", l.Zero))
						w.Line(fmt.Sprintf("if %s {", l.Cond("x")))
						w.Open()
						w.Line("z = " + l.Lit)
						w.Close()
						w.Line("}")
						rec(o.N+1, "z")
					}
					w.Close()
					w.Line("}")
				}
			}
			srcs = append(srcs, Source{file, w.Bytes()})
		}
	}
	run := goPkgRun(lanes, 2, true, []string{"p0"}, func(l Lane, w *Writer) {
		w.Tok("p0." + goExp(l, "C", 0) + "(")
		for j := 0; j < 2; j++ {
			if j > 0 {
				w.Tok(", ")
			}
			srcPos[l.Name][j] = w.Tok(goBenchName(l, "Source") + "(").At("run.go")
			w.Tok(fmt.Sprintf("%d)", j))
		}
		w.Tok(")")
		w.End()
	})
	srcs = append(srcs, Source{"bench.go", goPkgMain()}, Source{"bench/bench.go", []byte(goPkgBench)}, run, mod)
	var rows []Flow
	for _, l := range lanes {
		for _, r := range shape.Rows(o.N, l.Name) {
			r.Func, r.Sink, r.Source = sinkFn[l.Name][r.SinkID], sinkPos[l.Name][r.SinkID], srcPos[l.Name][r.SrcID]
			rows = append(rows, r)
		}
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * shape.Functions(o.N),
		Sources: n * shape.Sources(o.N), Sinks: n * shape.Sinks(o.N)}}}, nil
}

// goDispatchPkgs renders dispatch as a star: package api holds the interfaces, p_k the implementations and their units, main calls
// the units of every package.
func goDispatchPkgs(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	type at struct{ src, sink string }
	pos := map[string][]at{}
	w := &Writer{Indent: "\t"}
	w.Line("package api")
	for _, l := range lanes {
		w.Line("")
		w.Line(fmt.Sprintf("type %sOp interface{ Apply(x %s) %s }", strings.ToUpper(l.Prefix[:min(1, len(l.Prefix))]), l.Type, l.Type))
	}
	srcs := []Source{{"api/api.go", w.Bytes()}}
	var imps []string
	for k := 0; k < o.Pkgs; k++ {
		lo, hi := goPkgRange(o, k)
		imps = append(imps, fmt.Sprintf("p%d", k))
		for f := 0; f*o.PerFile < hi-lo; f++ {
			file := goPkgFile(k, f)
			w := &Writer{Indent: "\t"}
			w.Line(fmt.Sprintf("package p%d", k))
			w.Line("")
			w.Line("import (")
			w.Open()
			w.Line(`"scalebench/api"`)
			w.Line(`"scalebench/bench"`)
			w.Close()
			w.Line(")")
			for i := lo + f*o.PerFile; i < min(hi, lo+(f+1)*o.PerFile); i++ {
				for _, l := range lanes {
					c := fmt.Sprint(10 + i)
					if l.Name == "string" {
						c = `"` + c + `"`
					}
					a, op := goExp(l, "A", i), strings.ToUpper(l.Prefix[:min(1, len(l.Prefix))])+"Op"
					w.Line("")
					w.Line(fmt.Sprintf("type %s struct{ c %s }", a, l.Type))
					w.Line("")
					w.Line(fmt.Sprintf("func (a %s) Apply(x %s) %s { return x + a.c }", a, l.Type, l.Type))
					w.Line("")
					w.Line(fmt.Sprintf("func %s() {", goExp(l, "U", i)))
					w.Open()
					w.Line(fmt.Sprintf("var o api.%s = %s{c: %s}", op, a, c))
					s := w.Tok(goBenchName(l, "Sink") + "(")
					w.Tok(fmt.Sprintf("%d, o.Apply(", i))
					r := w.Tok(goBenchName(l, "Source") + "(")
					w.Tok(fmt.Sprintf("%d)))", i))
					w.End()
					w.Close()
					w.Line("}")
					pos[l.Name] = append(pos[l.Name], at{r.At(file), s.At(file)})
				}
			}
			srcs = append(srcs, Source{file, w.Bytes()})
		}
	}
	// pos[lane] is in unit order, since the packages and files are visited in order.
	run := goPkgRun(lanes, o.N, false, imps, func(l Lane, w *Writer) {
		for i := 0; i < o.N; i++ {
			for k := 0; k < o.Pkgs; k++ {
				if lo, hi := goPkgRange(o, k); i >= lo && i < hi {
					w.Line(fmt.Sprintf("p%d.%s()", k, goExp(l, "U", i)))
				}
			}
		}
	})
	srcs = append(srcs, Source{"bench.go", goPkgMain()}, Source{"bench/bench.go", []byte(goPkgBench)}, run, mod)
	var rows []Flow
	for _, l := range lanes {
		for i := 0; i < o.N; i++ {
			c := (i + 1) % o.N
			fn := goExp(l, "U", i)
			rows = append(rows,
				Flow{Flow: true, Func: fn, ID: fmt.Sprintf("%s-%d-%d", l.Name, i, i), Sink: pos[l.Name][i].sink, Source: pos[l.Name][i].src, Type: l.Name, SrcID: i, SinkID: i},
				Flow{Func: fn, ID: fmt.Sprintf("%s-%d-%d", l.Name, c, i), Sink: pos[l.Name][i].sink, Source: pos[l.Name][c].src, Type: l.Name, SrcID: c, SinkID: i})
		}
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * o.N, Types: n * (o.N + 1), Sources: n * o.N, Sinks: n * o.N}}}, nil
}
