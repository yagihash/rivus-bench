package scale

import (
	"fmt"
	"strconv"
	"strings"
)

// What the renderers of tables (see tables in shapes.go) share. The library is the runtime (the Driver interface, the selector and
// its predicates, the spec, the hook and interceptor types, the configuration, the two wrap functions and the one execute function)
// and, per table t, the entity Tt, its mutation and its builders TtCreate, TtUpdate and TtQuery, in files of -per-file tables; it
// holds no source and no sink. The application has the driver, -hooks pass-through hooks, one pass-through interceptor, newConfig
// (app.*) and per table a unit ut that calls Create, Update and Query (u%04d.*); the entry of a lane builds one configuration and
// calls every unit with it. The driver keeps no state: it returns what it is given, and a query returns a row whose first column is
// the selector's first argument.

// tableLib is the name of the library.
const tableLib = "tablelib"

// tableSources is the number of source ids of tables, per lane.
const tableSources = 4

// tableCall is one builder call of a unit: the arguments of its predicates and of its setters, in order, each a source id or
// tableConst, and the sink that reads the first column of its result, or tableConst for none.
type tableCall struct {
	preds, sets []int
	sink        int
}

const tableConst = -1

// tableCalls are the Create, the Update and the Query of table t, with fields columns and preds predicates on the observed query.
// Source 0 is F0 of the Create of table 0 (read back at sink 0), source 1 F0 of the Update of table 1 (sink 1), source 2 the value of
// the first predicate of the Query of table 2 (sink 2). Source 3, which nothing reads, is F1 of the Create of table 0, or with one
// column F0 of the Create of table 1.
func tableCalls(t, fields, preds int) (create, update, query tableCall) {
	consts := func(n int) []int {
		s := make([]int, n)
		for i := range s {
			s[i] = tableConst
		}
		return s
	}
	create = tableCall{sets: consts(fields), sink: tableConst}
	update = tableCall{preds: consts(1), sets: consts(fields), sink: tableConst}
	query = tableCall{preds: consts(1), sink: tableConst}
	switch t {
	case 0:
		create.sets[0], create.sink = 0, 0
		if fields > 1 {
			create.sets[1] = 3
		}
	case 1:
		update.sets[0], update.sink = 1, 1
		if fields == 1 {
			create.sets[0] = 3
		}
	case 2:
		query.preds = consts(preds)
		query.preds[0], query.sink = 2, 2
	}
	return
}

// tableText fills the placeholders of a library or application template for lane l: $S the prefix of a type name ("S" in the string
// lane), $p the prefix of a function name, $T the lane's type, $t the table and $n the table its edge names.
func tableText(tmpl string, l Lane, t, n int) string {
	return strings.NewReplacer("$S", laneType(l, ""), "$p", l.Prefix, "$T", l.Type, "$t", strconv.Itoa(t), "$n", strconv.Itoa((t+1)%n)).Replace(tmpl)
}

// tableArg writes one line of a unit: before, the argument (a call of the source id, recorded in src, or the constant lit), after.
func tableArg(w *Writer, l Lane, file string, src map[int]string, id int, lit, before, after string) {
	w.Tok(before)
	if id == tableConst {
		w.Tok(lit)
	} else {
		src[id] = w.Tok(l.Source + "(").At(file)
		w.Tok(fmt.Sprintf("%d)", id))
	}
	w.Tok(after)
	w.End()
}

// tablesProgram is the rows and the counts of a tables program. libFiles is how many files the dependency has; it is written only
// for -place dep.
func tablesProgram(o Options, lanes []Lane, at laneSites, sources []Source, libFiles int) Program {
	sh := tables(o.Knobs)
	var flows []Flow
	for _, l := range lanes {
		for _, r := range sh.Rows(o.N, l.Name) {
			r.Func = fmt.Sprintf("%su%d", l.Prefix, r.SinkID) // unit t holds sink t
			r.Source, r.Sink = at.src[l.Name][r.SrcID], at.sink[l.Name][r.SinkID]
			flows = append(flows, r)
		}
	}
	nl := len(lanes)
	c := Counts{Functions: sh.Functions(o.N) * nl, Types: sh.Types(o.N) * nl, Sources: sh.Sources(o.N) * nl, Sinks: sh.Sinks(o.N) * nl}
	if o.Place == PlaceDep {
		c.LibFuncs, c.LibFiles = tableLibFuncs(o.N, o.knob("fields"))*nl, libFiles
	}
	return Program{Sources: sources, Flows: flows, Meta: Meta{Counts: c, Dependency: dependencyOf(o)}}
}

// tableLibFuncs is the named functions of the library in one lane: per table the setters of the two mutating builders, their Where
// (Update only) and Save, the query's Where and First, the mutation's spec and the entity's assign; and eq, the two wrap functions
// and execute.
func tableLibFuncs(n, fields int) int { return n*(2*fields+7) + 4 }
