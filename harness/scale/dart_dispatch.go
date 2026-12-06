package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("dart", "dispatch", dartDispatch) }

// dartDispatch is `dispatch` (PLAN §1.7): one interface with one method, N implementations each with its own constant field, N
// units that build implementation i as the interface and call it with source i. The meaning table: source i reaches sink i
// through `apply` of implementation i only; the control of sink i is source (i+1) mod N. The string lane's names start with S_.
func dartDispatch(o Options) (Program, error) {
	lanes := dartLanes(o)
	fs := dartLayout(o.N, o.PerFile, o.Pkgs)
	api := dartUnitFile(0) // the file of the interface: the first unit file, or api/api.dart when split into packages
	if o.Pkgs > 1 {
		api = "api/api.dart"
	}
	type at struct{ src, sink string }
	pos := map[string][]at{}
	var srcs []Source
	iface := func(w *Writer, l Lane) {
		w.Line("")
		w.Line(fmt.Sprintf("abstract class %sOp {", strings.ToUpper(l.Prefix)))
		w.Open()
		w.Line(fmt.Sprintf("%s apply(%s x);", l.Type, l.Type))
		w.Close()
		w.Line("}")
	}
	if o.Pkgs > 1 {
		w := &Writer{Indent: "  "}
		for _, l := range lanes {
			iface(w, l)
		}
		srcs = append(srcs, Source{api, w.Bytes()})
	}
	for _, df := range fs {
		w := &Writer{Indent: "  "}
		file := df.Path
		w.Line(dartImportLine(file, "bench.dart"))
		if file != api {
			w.Line(dartImportLine(file, api))
		}
		for _, l := range lanes {
			p := strings.ToUpper(l.Prefix)
			if file == api {
				iface(w, l)
			}
			for i := df.Lo; i < df.Hi; i++ {
				c := fmt.Sprint(10 + i)
				if l.Name == "string" {
					c = "'" + c + "'"
				}
				w.Line("")
				w.Line(fmt.Sprintf("class %sA%d implements %sOp {", p, i, p))
				w.Open()
				w.Line(fmt.Sprintf("final %s c;", l.Type))
				w.Line(fmt.Sprintf("%sA%d(this.c);", p, i))
				w.Line(fmt.Sprintf("%s apply(%s x) => x + c;", l.Type, l.Type))
				w.Close()
				w.Line("}")
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d() {", l.Prefix, i))
				w.Open()
				w.Line(fmt.Sprintf("final %sOp o = %sA%d(%s);", p, p, i, c))
				k := w.Tok(l.Sink + "(")
				w.Tok(fmt.Sprintf("%d, o.apply(", i))
				s := w.Tok(l.Source + "(")
				w.Tok(fmt.Sprintf("%d)));", i))
				w.End()
				w.Close()
				w.Line("}")
				pos[l.Name] = append(pos[l.Name], at{s.At(file), k.At(file)})
			}
		}
		srcs = append(srcs, Source{file, w.Bytes()})
	}
	srcs = append(srcs, Source{"bench.dart", []byte(dartBench)}, dartRunPaths(dartPaths(fs), lanes, o.N, func(l Lane) []string {
		var c []string
		for i := 0; i < o.N; i++ {
			c = append(c, fmt.Sprintf("%su%d();", l.Prefix, i))
		}
		return c
	}))
	var rows []Flow
	for _, l := range lanes {
		for i := 0; i < o.N; i++ {
			c := (i + 1) % o.N
			fn := fmt.Sprintf("%su%d", l.Prefix, i)
			rows = append(rows,
				Flow{Flow: true, Func: fn, ID: fmt.Sprintf("%s-%d-%d", l.Name, i, i), Sink: pos[l.Name][i].sink, Source: pos[l.Name][i].src, Type: l.Name, SrcID: i, SinkID: i},
				Flow{Func: fn, ID: fmt.Sprintf("%s-%d-%d", l.Name, c, i), Sink: pos[l.Name][i].sink, Source: pos[l.Name][c].src, Type: l.Name, SrcID: c, SinkID: i})
		}
	}
	n := len(lanes)
	return Program{Sources: srcs, Flows: rows, Meta: Meta{Counts: Counts{Functions: n * o.N, Types: n * (o.N + 1), Sources: n * o.N, Sinks: n * o.N}}}, nil
}
