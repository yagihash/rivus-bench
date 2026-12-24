package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("dart", "tables", dartTables) }

// dartTables renders tables (see tables.go). With -place app the library is files of the program, behind tablelib.dart; with -place
// dep it is the hosted package tablelib 1.0.0 (dart_pubcache.go), behind lib/tablelib.dart.
func dartTables(o Options) (Program, error) {
	lanes := dartLanes(o)
	ver, _, err := readToolchain(o.Root, "dart")
	if err != nil {
		return Program{}, err
	}
	env := "environment:\n  sdk: ^" + ver + "\n"
	dep := o.Place == PlaceDep
	srcDir, barrelImport, appImport, appPath := "", tableLib+".dart", tableLib+".dart", ""
	if dep {
		srcDir, barrelImport, appImport, appPath = "src/", "../"+tableLib+".dart", "package:"+tableLib+"/"+tableLib+".dart", pubApp+"/"
	}
	var lib []Source
	var exports strings.Builder
	for f := 0; f < dartSplit(o.N, o.PerFile); f++ {
		var b strings.Builder
		if f > 0 {
			b.WriteString("import '" + barrelImport + "';\n") // the runtime, which l0000 declares
		} else {
			for _, l := range lanes {
				b.WriteString(tableText(dartTableRuntime, l, 0, o.N))
			}
		}
		for t := f * o.PerFile; t < min(o.N, (f+1)*o.PerFile); t++ {
			for _, l := range lanes {
				dartTableTypes(&b, o, l, t)
			}
		}
		name := fmt.Sprintf("l%04d.dart", f)
		fmt.Fprintf(&exports, "export '%s%s';\n", srcDir, name)
		lib = append(lib, Source{srcDir + name, []byte(strings.TrimPrefix(b.String(), "\n"))})
	}
	lib = append(lib, Source{tableLib + ".dart", []byte(exports.String())})

	hooks, fields, preds := o.knob("hooks"), o.knob("fields"), o.knob("preds")
	var support strings.Builder
	support.WriteString("import '" + appImport + "';\n")
	for _, l := range lanes {
		dartTableSupport(&support, l, hooks, o.N)
	}

	at := newLaneSites()
	var units []Source
	paths := []string{"app.dart"}
	for f := 0; f < dartSplit(o.N, o.PerFile); f++ {
		file := dartUnitFile(f)
		path := appPath + file
		w := &Writer{Indent: "  "}
		w.Line("import '" + appImport + "';")
		w.Line("import 'bench.dart';")
		for t := f * o.PerFile; t < min(o.N, (f+1)*o.PerFile); t++ {
			for _, l := range lanes {
				src, sink := at.lane(l)
				typ := laneType(l, fmt.Sprintf("T%d", t))
				create, update, query := tableCalls(t, fields, preds)
				w.Line("")
				w.Line(fmt.Sprintf("void %su%d(%s cfg) {", l.Prefix, t, laneType(l, "Config")))
				w.Open()
				for _, c := range []struct {
					builder, end, result string
					call                 tableCall
				}{{"Create", "save();", "c", create}, {"Update", "save();", "u", update}, {"Query", "first();", "r", query}} {
					head := typ + c.builder + "(cfg)"
					if c.call.sink != tableConst {
						head = "final " + c.result + " = " + head
					}
					w.Line(head)
					w.Open()
					w.Open()
					for _, a := range c.call.preds {
						tableArg(w, l, path, src, a, l.Lit, fmt.Sprintf(".where(%seq('f0', ", l.Prefix), "))")
					}
					for i, a := range c.call.sets {
						tableArg(w, l, path, src, a, l.Lit, fmt.Sprintf(".setF%d(", i), ")")
					}
					w.Line("." + c.end)
					w.Close()
					w.Close()
					if c.call.sink != tableConst {
						sink[c.call.sink] = w.Tok(l.Sink + "(").At(path)
						w.Tok(fmt.Sprintf("%d, %s.f0);", c.call.sink, c.result))
						w.End()
					}
				}
				w.Close()
				w.Line("}")
			}
		}
		units = append(units, Source{file, w.Bytes()})
		paths = append(paths, file)
	}

	run := dartRunPaths(paths, lanes, tableSources, func(l Lane) []string {
		c := []string{fmt.Sprintf("final cfg = %snewConfig();", l.Prefix)}
		for t := range o.N {
			c = append(c, fmt.Sprintf("%su%d(cfg);", l.Prefix, t))
		}
		return c
	})
	app := append([]Source{{"bench.dart", []byte(dartBench)}, run, {"app.dart", []byte(support.String())}}, units...)
	if !dep {
		return tablesProgram(o, lanes, at, append(app, lib...), 0), nil
	}
	pkg := []Source{{"pubspec.yaml", []byte("name: " + tableLib + "\nversion: 1.0.0\n\n" + env)}}
	for _, s := range lib {
		pkg = append(pkg, Source{"lib/" + s.Name, s.Text})
	}
	hosted := dartHosted(tableLib, ver, pkg)
	return tablesProgram(o, lanes, at, hosted.program(env, app), len(pkg)), nil
}

// dartTableSupport writes the application's support of one lane: the driver, the hooks, the interceptor and newConfig.
func dartTableSupport(b *strings.Builder, l Lane, hooks, n int) {
	text := func(s string) { b.WriteString(tableText(s, l, 0, n)) }
	text(`
class $SAppDriver implements $SDriver {
  @override
  Object store(String column, Object v) => v;

  @override
  void join(String table) {}

  @override
  Object first($SSelector s) => s.args[0];
}
`)
	for h := range hooks {
		text(fmt.Sprintf("\n$SMutator $phook%d($SMutator next) =>\n    (m) => next(m);\n", h))
	}
	text(`
$SQuerier $pintercept($SQuerier next) =>
    (s) => next(s);

$SConfig $pnewConfig() {
  final hooks = <$SHook>[
`)
	for h := range hooks {
		text(fmt.Sprintf("    $phook%d,\n", h))
	}
	text("  ];\n  return $SConfig($SAppDriver(), hooks, [$pintercept]);\n}\n")
}

// dartTableTypes writes the entity, the mutation and the three builders of table t.
func dartTableTypes(b *strings.Builder, o Options, l Lane, t int) {
	fields := o.knob("fields")
	text := func(s string) { b.WriteString(tableText(s, l, t, o.N)) }

	text("\nclass $ST$t {\n")
	for i := range fields {
		fmt.Fprintf(b, "  %s f%d = %s;\n", l.Type, i, l.Zero)
	}
	text("\n  void assign(List<$SField> fields) {\n    for (final f in fields) {\n      switch (f.column) {\n")
	for i := range fields {
		fmt.Fprintf(b, "        case 'f%[1]d':\n          f%[1]d = f.value as %[2]s;\n", i, l.Type)
	}
	b.WriteString("      }\n    }\n  }\n}\n")

	text("\nclass $ST$tMutation implements $SMutation {\n")
	for i := range fields {
		fmt.Fprintf(b, "  %s? f%d;\n", l.Type, i)
	}
	text("  final List<$SPred> preds = [];\n\n  @override\n  $SSpec spec() {\n    return $SSpec('t$t', fields: [\n")
	for i := range fields {
		text(fmt.Sprintf("      if (f%[1]d case final v?) $SField('f%[1]d', v),\n", i))
	}
	text("    ], preds: preds, edges: [$SEdge('t$n')]);\n  }\n}\n")

	for _, kind := range []string{"Create", "Update"} {
		self := tableText("$ST$t", l, t, o.N) + kind
		fmt.Fprintf(b, tableText("\nclass %[1]s {\n  %[1]s(this.cfg);\n  final $SConfig cfg;\n  final $ST$tMutation m = $ST$tMutation();\n", l, t, o.N), self)
		if kind == "Update" {
			fmt.Fprintf(b, tableText("\n  %s where($SPred p) {\n    m.preds.add(p);\n    return this;\n  }\n", l, t, o.N), self)
		}
		for i := range fields {
			fmt.Fprintf(b, "\n  %s setF%d(%s v) {\n    m.f%d = v;\n    return this;\n  }\n", self, i, l.Type, i)
		}
		text(`
  $ST$t save() {
    Object exec($SMutation mutation) {
      final s = mutation.spec();
      $pexecute(cfg.driver, s);
      return $ST$t()..assign(s.fields);
    }

    return $pwithHooks(exec, cfg.hooks)(m) as $ST$t;
  }
}
`)
	}

	text(`
class $ST$tQuery {
  $ST$tQuery(this.cfg);
  final $SConfig cfg;
  final List<$SPred> preds = [];

  $ST$tQuery where($SPred p) {
    preds.add(p);
    return this;
  }

  $ST$t first() {
    Object run($SSpec s) {
      $pexecute(cfg.driver, s);
      return $ST$t()..assign(s.fields);
    }

    final s = $SSpec('t$t', query: true, fields: [
`)
	for i := range fields {
		text(fmt.Sprintf("      $SField('f%d', %s),\n", i, l.Zero))
	}
	text("    ], preds: preds, edges: [$SEdge('t$n')]);\n    return $pwithInters(run, cfg.inters)(s) as $ST$t;\n  }\n}\n")
}

// dartTableRuntime is the library's runtime part of one lane.
const dartTableRuntime = `
abstract interface class $SDriver {
  Object store(String column, Object v);
  void join(String table);
  Object first($SSelector s);
}

class $SSelector {
  $SSelector(this.table);
  final String table;
  final List<String> columns = [];
  final List<Object> args = [];
}

typedef $SPred = void Function($SSelector);

$SPred $peq(String column, Object v) => (s) {
  s.columns.add(column);
  s.args.add(v);
};

class $SField {
  $SField(this.column, this.value);
  final String column;
  Object value;
}

class $SEdge {
  $SEdge(this.table);
  final String table;
}

class $SSpec {
  $SSpec(this.table, {this.query = false, required this.fields, required this.preds, required this.edges});
  final String table;
  final bool query;
  final List<$SField> fields;
  final List<$SPred> preds;
  final List<$SEdge> edges;
}

abstract interface class $SMutation {
  $SSpec spec();
}

typedef $SMutator = Object Function($SMutation);
typedef $SQuerier = Object Function($SSpec);
typedef $SHook = $SMutator Function($SMutator);
typedef $SInterceptor = $SQuerier Function($SQuerier);

class $SConfig {
  $SConfig(this.driver, this.hooks, this.inters);
  final $SDriver driver;
  final List<$SHook> hooks;
  final List<$SInterceptor> inters;
}

$SMutator $pwithHooks($SMutator exec, List<$SHook> hooks) {
  var next = exec;
  for (var i = hooks.length - 1; i >= 0; i--) {
    next = hooks[i](next);
  }
  return next;
}

$SQuerier $pwithInters($SQuerier q, List<$SInterceptor> inters) {
  var next = q;
  for (var i = inters.length - 1; i >= 0; i--) {
    next = inters[i](next);
  }
  return next;
}

void $pexecute($SDriver d, $SSpec s) {
  final sel = $SSelector(s.table);
  for (final p in s.preds) {
    p(sel);
  }
  for (final e in s.edges) {
    d.join(e.table);
  }
  if (s.query) {
    s.fields[0].value = d.first(sel);
  }
  for (final f in s.fields) {
    f.value = d.store(f.column, f.value);
  }
}
`
