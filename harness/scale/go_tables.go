package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("go", "tables", goTables) }

// goTables renders tables (see tables.go). With -place app the library is files of package main; with -place dep it is the module
// example.invalid/tablelib v1.0.0 in a module cache of the program's own (go_modcache.go).
func goTables(o Options) (Program, error) {
	lanes := goLanes(o)
	mod, err := goMod(o)
	if err != nil {
		return Program{}, err
	}
	dep := o.Place == PlaceDep
	pkg, q := "main", ""
	if dep {
		pkg, q = tableLib, tableLib+"."
	}
	var lib []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		var b strings.Builder
		b.WriteString("package " + pkg + "\n")
		if f == 0 {
			for _, l := range lanes {
				b.WriteString(tableText(goTableRuntime, l, 0, o.N))
			}
		}
		for t := f * o.PerFile; t < min(o.N, (f+1)*o.PerFile); t++ {
			for _, l := range lanes {
				goTableTypes(&b, o, l, t)
			}
		}
		lib = append(lib, Source{fmt.Sprintf("l%04d.go", f), []byte(b.String())})
	}

	header := func(w *Writer) {
		w.Line("package main")
		if dep {
			w.Line("")
			w.Line(`import "example.invalid/` + tableLib + `"`)
		}
	}
	hooks, fields, preds := o.knob("hooks"), o.knob("fields"), o.knob("preds")

	support := &Writer{Indent: "\t"}
	header(support)
	for _, l := range lanes {
		goTableSupport(support, l, q, hooks, o.N)
	}

	at := newLaneSites()
	var units []Source
	for f := 0; f < goFiles(o.N, o.PerFile); f++ {
		file := goUnitFile(f)
		w := &Writer{Indent: "\t"}
		header(w)
		for t := f * o.PerFile; t < min(o.N, (f+1)*o.PerFile); t++ {
			for _, l := range lanes {
				src, sink := at.lane(l)
				typ := q + laneType(l, fmt.Sprintf("T%d", t))
				create, update, query := tableCalls(t, fields, preds)
				w.Line("")
				w.Line(fmt.Sprintf("func %su%d(cfg *%s%s) {", l.Prefix, t, q, laneType(l, "Config")))
				w.Open()
				for _, c := range []struct {
					name, builder, end, result string
					call                       tableCall
				}{{"c", "Create", "Save()", "c", create}, {"u", "Update", "Save()", "u", update}, {"q", "Query", "First()", "r", query}} {
					head := fmt.Sprintf("(&%s%s{Cfg: cfg}).", typ, c.builder)
					if c.call.sink != tableConst {
						head = c.result + " := " + head
					}
					w.Line(head)
					w.Open()
					for _, a := range c.call.preds {
						tableArg(w, l, file, src, a, l.Lit, fmt.Sprintf(`Where(%s%s("f0", `, q, laneType(l, "EQ")), ")).")
					}
					for i, a := range c.call.sets {
						tableArg(w, l, file, src, a, l.Lit, fmt.Sprintf("SetF%d(", i), ").")
					}
					w.Line(c.end)
					w.Close()
					if c.call.sink != tableConst {
						sink[c.call.sink] = w.Tok(l.Sink + "(").At(file)
						w.Tok(fmt.Sprintf("%d, %s.F0)", c.call.sink, c.result))
						w.End()
					}
				}
				w.Close()
				w.Line("}")
			}
		}
		units = append(units, Source{file, w.Bytes()})
	}

	run := goRun(lanes, tableSources, nil, func(l Lane) []string {
		c := []string{fmt.Sprintf("cfg := %snewConfig()", l.Prefix)}
		for t := range o.N {
			c = append(c, fmt.Sprintf("%su%d(cfg)", l.Prefix, t))
		}
		return c
	})
	srcs := []Source{{"bench.go", []byte(goBench)}}
	libFiles := 0
	if dep {
		root, cache, err := goCached(mod, "example.invalid/"+tableLib, lib)
		if err != nil {
			return Program{}, err
		}
		mod, lib, libFiles = root, cache, len(lib)+1 // the sources and go.mod
	}
	srcs = append(append(srcs, mod), lib...)
	srcs = append(append(srcs, Source{"app.go", support.Bytes()}, run), units...)
	return tablesProgram(o, lanes, at, srcs, libFiles), nil
}

// goTableSupport writes the application's support of one lane: the driver, the hooks, the interceptor and newConfig. q qualifies a
// name of the library, and stands where the templates have @.
func goTableSupport(w *Writer, l Lane, q string, hooks, n int) {
	var b strings.Builder
	b.WriteString(strings.ReplaceAll(`
type $pdriver struct{}

func ($pdriver) Store(column string, v any) any {
	return v
}

func ($pdriver) Join(table string) {}

func ($pdriver) First(s *@$SSelector) any {
	return s.Args[0]
}
`, "@", q))
	for h := range hooks {
		fmt.Fprintf(&b, strings.ReplaceAll(`
func $phook%d(next @$SMutator) @$SMutator {
	return @$SMutateFunc(func(m @$SMutation) any {
		return next.Mutate(m)
	})
}
`, "@", q), h)
	}
	b.WriteString(strings.ReplaceAll(`
func $pintercept(next @$SQuerier) @$SQuerier {
	return @$SQuerierFunc(func(s *@$SSpec) any {
		return next.Query(s)
	})
}

func $pnewConfig() *@$SConfig {
	hooks := []@$SHook{
`, "@", q))
	for h := range hooks {
		fmt.Fprintf(&b, "\t\t$phook%d,\n", h)
	}
	b.WriteString(strings.ReplaceAll("\t}\n\treturn &@$SConfig{Driver: $pdriver{}, Hooks: hooks, Inters: []@$SInterceptor{$pintercept}}\n}\n", "@", q))
	for _, s := range strings.Split(strings.TrimSuffix(tableText(b.String(), l, 0, n), "\n"), "\n") {
		w.Line(s)
	}
}

// goStruct writes a struct type, its field names padded as gofmt aligns them.
func goStruct(b *strings.Builder, name string, fields [][2]string) {
	width := 0
	for _, f := range fields {
		width = max(width, len(f[0]))
	}
	fmt.Fprintf(b, "\ntype %s struct {\n", name)
	for _, f := range fields {
		fmt.Fprintf(b, "\t%-*s %s\n", width, f[0], f[1])
	}
	b.WriteString("}\n")
}

// goTableTypes writes the entity, the mutation and the three builders of table t.
func goTableTypes(b *strings.Builder, o Options, l Lane, t int) {
	fields := o.knob("fields")
	text := func(s string) { b.WriteString(tableText(s, l, t, o.N)) }
	name := func(s string) string { return tableText(s, l, t, o.N) }
	var entity, mutation [][2]string
	for i := range fields {
		entity = append(entity, [2]string{fmt.Sprintf("F%d", i), l.Type})
		mutation = append(mutation, [2]string{fmt.Sprintf("f%d", i), l.Type})
	}
	for i := range fields {
		mutation = append(mutation, [2]string{fmt.Sprintf("hasF%d", i), "bool"})
	}
	mutation = append(mutation, [2]string{"preds", "[]" + name("$SPred")})

	goStruct(b, name("$ST$t"), entity)
	text("\nfunc (e *$ST$t) assign(fields []$SField) {\n\tfor _, f := range fields {\n\t\tswitch f.Column {\n")
	for i := range fields {
		fmt.Fprintf(b, "\t\tcase \"f%[1]d\":\n\t\t\te.F%[1]d = f.Value.(%[2]s)\n", i, l.Type)
	}
	b.WriteString("\t\t}\n\t}\n}\n")

	goStruct(b, name("$ST$tMutation"), mutation)
	text("\nfunc (m *$ST$tMutation) Spec() *$SSpec {\n\ts := &$SSpec{Table: \"t$t\", Preds: m.preds, Edges: []$SEdge{{\"t$n\"}}}\n")
	for i := range fields {
		fmt.Fprintf(b, name("\tif m.hasF%[1]d {\n\t\ts.Fields = append(s.Fields, $SField{\"f%[1]d\", m.f%[1]d})\n\t}\n"), i)
	}
	b.WriteString("\treturn s\n}\n")

	for _, kind := range []string{"Create", "Update"} {
		goStruct(b, name("$ST$t")+kind, [][2]string{{"Cfg", name("*$SConfig")}, {"m", name("$ST$tMutation")}})
		self := name("$ST$t") + kind
		if kind == "Update" {
			fmt.Fprintf(b, name("\nfunc (b *%[1]s) Where(p $SPred) *%[1]s {\n\tb.m.preds = append(b.m.preds, p)\n\treturn b\n}\n"), self)
		}
		for i := range fields {
			fmt.Fprintf(b, "\nfunc (b *%[1]s) SetF%[2]d(v %[3]s) *%[1]s {\n\tb.m.f%[2]d, b.m.hasF%[2]d = v, true\n\treturn b\n}\n", self, i, l.Type)
		}
		fmt.Fprintf(b, name(`
func (b *%s) Save() *$ST$t {
	exec := $SMutateFunc(func(m $SMutation) any {
		s := m.Spec()
		$SExecute(b.Cfg.Driver, s)
		e := &$ST$t{}
		e.assign(s.Fields)
		return e
	})
	return $SWithHooks(exec, b.Cfg.Hooks).Mutate(&b.m).(*$ST$t)
}
`), self)
	}

	goStruct(b, name("$ST$tQuery"), [][2]string{{"Cfg", name("*$SConfig")}, {"preds", name("[]$SPred")}})
	text(`
func (q *$ST$tQuery) Where(p $SPred) *$ST$tQuery {
	q.preds = append(q.preds, p)
	return q
}

func (q *$ST$tQuery) First() *$ST$t {
	run := $SQuerierFunc(func(s *$SSpec) any {
		$SExecute(q.Cfg.Driver, s)
		e := &$ST$t{}
		e.assign(s.Fields)
		return e
	})
	s := &$SSpec{Table: "t$t", Query: true, Preds: q.preds, Edges: []$SEdge{{"t$n"}}}
`)
	for i := range fields {
		fmt.Fprintf(b, name("\ts.Fields = append(s.Fields, $SField{\"f%d\", %s})\n"), i, l.Zero)
	}
	text("\treturn $SWithInters(run, q.Cfg.Inters).Query(s).(*$ST$t)\n}\n")
}

// goTableRuntime is the library's runtime part of one lane.
const goTableRuntime = `
type $SDriver interface {
	Store(column string, v any) any
	Join(table string)
	First(s *$SSelector) any
}

type $SSelector struct {
	Table   string
	Columns []string
	Args    []any
}

type $SPred func(*$SSelector)

func $SEQ(column string, v any) $SPred {
	return func(s *$SSelector) {
		s.Columns = append(s.Columns, column)
		s.Args = append(s.Args, v)
	}
}

type $SField struct {
	Column string
	Value  any
}

type $SEdge struct {
	Table string
}

type $SSpec struct {
	Table  string
	Query  bool
	Fields []$SField
	Preds  []$SPred
	Edges  []$SEdge
}

type $SMutation interface {
	Spec() *$SSpec
}

type $SMutator interface {
	Mutate(m $SMutation) any
}

type $SMutateFunc func($SMutation) any

func (f $SMutateFunc) Mutate(m $SMutation) any {
	return f(m)
}

type $SQuerier interface {
	Query(s *$SSpec) any
}

type $SQuerierFunc func(*$SSpec) any

func (f $SQuerierFunc) Query(s *$SSpec) any {
	return f(s)
}

type $SHook func($SMutator) $SMutator

type $SInterceptor func($SQuerier) $SQuerier

type $SConfig struct {
	Driver $SDriver
	Hooks  []$SHook
	Inters []$SInterceptor
}

func $SWithHooks(exec $SMutator, hooks []$SHook) $SMutator {
	next := exec
	for i := len(hooks) - 1; i >= 0; i-- {
		next = hooks[i](next)
	}
	return next
}

func $SWithInters(q $SQuerier, inters []$SInterceptor) $SQuerier {
	next := q
	for i := len(inters) - 1; i >= 0; i-- {
		next = inters[i](next)
	}
	return next
}

func $SExecute(d $SDriver, s *$SSpec) {
	sel := &$SSelector{Table: s.Table}
	for _, p := range s.Preds {
		p(sel)
	}
	for _, e := range s.Edges {
		d.Join(e.Table)
	}
	if s.Query {
		s.Fields[0].Value = d.First(sel)
	}
	for j := range s.Fields {
		s.Fields[j].Value = d.Store(s.Fields[j].Column, s.Fields[j].Value)
	}
}
`
