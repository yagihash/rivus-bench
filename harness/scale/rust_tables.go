package scale

import (
	"fmt"
	"strings"
)

func init() { RegisterShape("rust", "tables", rustTables) }

// rustTableValues are what differs between the lanes in the Value enum of tables: the variant, the zero and the constant.
func rustTableValues(l Lane) (variant, zero, lit string) {
	if l.Name == "string" {
		return "Str", "String::new()", "String::from(" + l.Lit + ")"
	}
	return "Int", "0", l.Lit
}

// rustTableText is tableText with the placeholders of Rust's Value: $V the lane's variant, $Z the lane's zero.
func rustTableText(tmpl string, l Lane, t, n int) string {
	variant, zero, _ := rustTableValues(l)
	return tableText(strings.NewReplacer("$V", variant, "$Z", zero).Replace(tmpl), l, t, n)
}

// rustTables renders tables (see tables.go). With -place app the library is the module tablelib/ of the program; with -place dep it
// is the path crate tablelib.
func rustTables(o Options) (Program, error) {
	lanes := rustLanes(o)
	dep := o.Place == PlaceDep
	dir, use := tableLib+"/", "use crate::"+tableLib+"::*;"
	if dep {
		dir, use = tableLib+"/src/", "use "+tableLib+"::*;"
	}
	var lib []Source
	var mods strings.Builder
	for f := 0; f < rustFiles(o.N, o.PerFile); f++ {
		var b strings.Builder
		if f > 0 {
			b.WriteString("use super::*;\nuse std::any::Any;\n") // the runtime, which l0000 declares
		} else {
			b.WriteString("use std::any::Any;\nuse std::rc::Rc;\n")
			for _, l := range lanes {
				b.WriteString(rustTableText(rustTableRuntime, l, 0, o.N))
			}
		}
		for t := f * o.PerFile; t < min(o.N, (f+1)*o.PerFile); t++ {
			for _, l := range lanes {
				rustTableTypes(&b, o, l, t)
			}
		}
		name := fmt.Sprintf("l%04d", f)
		fmt.Fprintf(&mods, "pub mod %[1]s;\npub use %[1]s::*;\n", name)
		lib = append(lib, Source{dir + name + ".rs", []byte(b.String())})
	}

	hooks, fields, preds := o.knob("hooks"), o.knob("fields"), o.knob("preds")
	var support strings.Builder
	support.WriteString("use std::any::Any;\nuse std::rc::Rc;\n" + use + "\n")
	for _, l := range lanes {
		rustTableSupport(&support, l, hooks, o.N)
	}

	at := newLaneSites()
	calls, sources := map[string][]string{}, map[string]int{}
	var units []Source
	top := []string{"app"}
	for f := 0; f < rustFiles(o.N, o.PerFile); f++ {
		file := rustFile(f)
		w := &Writer{Indent: "    "}
		w.Line(rustUses(lanes))
		w.Line(use)
		for t := f * o.PerFile; t < min(o.N, (f+1)*o.PerFile); t++ {
			for _, l := range lanes {
				src, sink := at.lane(l)
				variant, _, lit := rustTableValues(l)
				typ := laneType(l, fmt.Sprintf("T%d", t))
				create, update, query := tableCalls(t, fields, preds)
				w.Line("")
				w.Line(fmt.Sprintf("pub fn %su%d(cfg: &%s) {", l.Prefix, t, laneType(l, "Config")))
				w.Open()
				for _, c := range []struct {
					builder, end, result string
					call                 tableCall
				}{{"Create", "save();", "c", create}, {"Update", "save();", "u", update}, {"Query", "first();", "r", query}} {
					head := typ + c.builder + "::new(cfg)"
					if c.call.sink != tableConst {
						head = "let " + c.result + " = " + head
					}
					w.Line(head)
					w.Open()
					for _, a := range c.call.preds {
						tableArg(w, l, file, src, a, lit, fmt.Sprintf(`.where_(%seq("f0", %s::%s(`, l.Prefix, laneType(l, "Value"), variant), ")))")
					}
					for i, a := range c.call.sets {
						tableArg(w, l, file, src, a, lit, fmt.Sprintf(".set_f%d(", i), ")")
					}
					w.Line("." + c.end)
					w.Close()
					if c.call.sink != tableConst {
						sink[c.call.sink] = w.Tok(l.Sink + "(").At(file)
						w.Tok(fmt.Sprintf("%d, %s%s.f0);", c.call.sink, ampOf(l), c.result))
						w.End()
					}
				}
				w.Close()
				w.Line("}")
			}
		}
		units = append(units, Source{file, w.Bytes()})
		top = append(top, rustMod(f))
	}
	for _, l := range lanes {
		c := []string{fmt.Sprintf("let cfg = crate::app::%snew_config()", l.Prefix)}
		for t := range o.N {
			c = append(c, fmt.Sprintf("crate::%s::%su%d(&cfg)", rustMod(rustUnitFile(t, o.PerFile)), l.Prefix, t))
		}
		calls[l.Name], sources[l.Name] = c, tableSources
	}

	var srcs []Source
	if dep {
		srcs = append([]Source{{tableLib + "/Cargo.toml", []byte(rustLibCargo(tableLib))},
			{dir + "lib.rs", []byte("#![allow(unused, non_camel_case_types, non_snake_case)]\n\n" + mods.String())}}, lib...)
		srcs = append(srcs, rustPathDep(rustSupportMods(top), tableLib)...)
	} else {
		srcs = append([]Source{{dir + "mod.rs", []byte(mods.String())}}, lib...)
		srcs = append(srcs, rustSupportMods(append([]string{tableLib}, top...))...)
	}
	srcs = append(append(srcs, Source{"app.rs", []byte(support.String())}, rustRun(calls, sources)), units...)
	return tablesProgram(o, lanes, at, srcs, len(lib)+2), nil // the sources, lib.rs and Cargo.toml
}

// rustTableSupport writes the application's support of one lane: the driver, the hooks, the interceptor and new_config.
func rustTableSupport(b *strings.Builder, l Lane, hooks, n int) {
	text := func(s string) { b.WriteString(rustTableText(s, l, 0, n)) }
	text(`
pub struct $SAppDriver;

impl $SDriver for $SAppDriver {
    fn store(&self, _column: &str, v: $SValue) -> $SValue {
        v
    }

    fn join(&self, _table: &str) {}

    fn first(&self, s: &$SSelector) -> $SValue {
        s.args[0].clone()
    }
}
`)
	for h := range hooks {
		text(fmt.Sprintf(`
pub fn $phook%d(next: Box<dyn $SMutator>) -> Box<dyn $SMutator> {
    Box::new(move |m: &mut dyn $SMutation| -> Box<dyn Any> { next.mutate(m) })
}
`, h))
	}
	text(`
pub fn $pintercept(next: Box<dyn $SQuerier>) -> Box<dyn $SQuerier> {
    Box::new(move |s: &mut $SSpec| -> Box<dyn Any> { next.query(s) })
}

pub fn $pnew_config() -> $SConfig {
    let hooks: Vec<$SHook> = vec![
`)
	for h := range hooks {
		text(fmt.Sprintf("        Box::new($phook%d),\n", h))
	}
	text("    ];\n    $SConfig { driver: Rc::new($SAppDriver), hooks, inters: vec![Box::new($pintercept)] }\n}\n")
}

// rustTableTypes writes the entity, the mutation and the three builders of table t.
func rustTableTypes(b *strings.Builder, o Options, l Lane, t int) {
	fields := o.knob("fields")
	text := func(s string) { b.WriteString(rustTableText(s, l, t, o.N)) }
	getter := "int"
	if l.Name == "string" {
		getter = "string"
	}

	text("\n#[derive(Default)]\npub struct $ST$t {\n")
	for i := range fields {
		fmt.Fprintf(b, "    pub f%d: %s,\n", i, l.Type)
	}
	text("}\n\nimpl $ST$t {\n    fn assign(&mut self, fields: &[$SField]) {\n        for f in fields {\n            match f.column {\n")
	for i := range fields {
		fmt.Fprintf(b, "                \"f%[1]d\" => self.f%[1]d = f.value.%[2]s(),\n", i, getter)
	}
	b.WriteString("                _ => {}\n            }\n        }\n    }\n}\n")

	text("\n#[derive(Default)]\npub struct $ST$tMutation {\n")
	for i := range fields {
		fmt.Fprintf(b, "    f%d: Option<%s>,\n", i, l.Type)
	}
	text(`    preds: Vec<$SPred>,
}

impl $SMutation for $ST$tMutation {
    fn spec(&mut self) -> $SSpec {
        let mut s = $SSpec { table: "t$t", query: false, fields: Vec::new(), preds: std::mem::take(&mut self.preds), edges: vec![$SEdge { table: "t$n" }] };
`)
	for i := range fields {
		text(fmt.Sprintf("        if let Some(v) = self.f%[1]d.clone() {\n            s.fields.push($SField { column: \"f%[1]d\", value: $SValue::$V(v) });\n        }\n", i))
	}
	b.WriteString("        s\n    }\n}\n")

	for _, kind := range []string{"Create", "Update"} {
		self := rustTableText("$ST$t", l, t, o.N) + kind
		fmt.Fprintf(b, rustTableText(`
pub struct %[1]s<'a> {
    cfg: &'a $SConfig,
    m: $ST$tMutation,
}

impl<'a> %[1]s<'a> {
    pub fn new(cfg: &'a $SConfig) -> Self {
        %[1]s { cfg, m: Default::default() }
    }
`, l, t, o.N), self)
		if kind == "Update" {
			text("\n    pub fn where_(mut self, p: $SPred) -> Self {\n        self.m.preds.push(p);\n        self\n    }\n")
		}
		for i := range fields {
			fmt.Fprintf(b, "\n    pub fn set_f%[1]d(mut self, v: %[2]s) -> Self {\n        self.m.f%[1]d = Some(v);\n        self\n    }\n", i, l.Type)
		}
		text(`
    pub fn save(mut self) -> $ST$t {
        let d = self.cfg.driver.clone();
        let exec = move |m: &mut dyn $SMutation| -> Box<dyn Any> {
            let mut s = m.spec();
            $pexecute(&*d, &mut s);
            let mut e = $ST$t::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        *$pwith_hooks(exec, &self.cfg.hooks).mutate(&mut self.m).downcast::<$ST$t>().unwrap()
    }
}
`)
	}

	text(`
pub struct $ST$tQuery<'a> {
    cfg: &'a $SConfig,
    preds: Vec<$SPred>,
}

impl<'a> $ST$tQuery<'a> {
    pub fn new(cfg: &'a $SConfig) -> Self {
        $ST$tQuery { cfg, preds: Vec::new() }
    }

    pub fn where_(mut self, p: $SPred) -> Self {
        self.preds.push(p);
        self
    }

    pub fn first(self) -> $ST$t {
        let d = self.cfg.driver.clone();
        let run = move |s: &mut $SSpec| -> Box<dyn Any> {
            $pexecute(&*d, s);
            let mut e = $ST$t::default();
            e.assign(&s.fields);
            Box::new(e)
        };
        let mut s = $SSpec { table: "t$t", query: true, fields: Vec::new(), preds: self.preds, edges: vec![$SEdge { table: "t$n" }] };
`)
	for i := range fields {
		text(fmt.Sprintf("        s.fields.push($SField { column: \"f%d\", value: $SValue::$V($Z) });\n", i))
	}
	text("        *$pwith_inters(run, &self.cfg.inters).query(&mut s).downcast::<$ST$t>().unwrap()\n    }\n}\n")
}

// rustTableRuntime is the library's runtime part of one lane.
const rustTableRuntime = `
#[derive(Clone)]
pub enum $SValue {
    Nil,
    Int(i64),
    Str(String),
}

impl $SValue {
    pub fn int(&self) -> i64 {
        match self {
            $SValue::Int(v) => *v,
            _ => 0,
        }
    }

    pub fn string(&self) -> String {
        match self {
            $SValue::Str(v) => v.clone(),
            _ => String::new(),
        }
    }
}

pub trait $SDriver {
    fn store(&self, column: &str, v: $SValue) -> $SValue;
    fn join(&self, table: &str);
    fn first(&self, s: &$SSelector) -> $SValue;
}

pub struct $SSelector {
    pub table: &'static str,
    pub columns: Vec<&'static str>,
    pub args: Vec<$SValue>,
}

pub type $SPred = Box<dyn Fn(&mut $SSelector)>;

pub fn $peq(column: &'static str, v: $SValue) -> $SPred {
    Box::new(move |s: &mut $SSelector| {
        s.columns.push(column);
        s.args.push(v.clone());
    })
}

pub struct $SField {
    pub column: &'static str,
    pub value: $SValue,
}

pub struct $SEdge {
    pub table: &'static str,
}

pub struct $SSpec {
    pub table: &'static str,
    pub query: bool,
    pub fields: Vec<$SField>,
    pub preds: Vec<$SPred>,
    pub edges: Vec<$SEdge>,
}

pub trait $SMutation {
    fn spec(&mut self) -> $SSpec;
}

pub trait $SMutator {
    fn mutate(&self, m: &mut dyn $SMutation) -> Box<dyn Any>;
}

impl<F: Fn(&mut dyn $SMutation) -> Box<dyn Any>> $SMutator for F {
    fn mutate(&self, m: &mut dyn $SMutation) -> Box<dyn Any> {
        self(m)
    }
}

pub trait $SQuerier {
    fn query(&self, s: &mut $SSpec) -> Box<dyn Any>;
}

impl<F: Fn(&mut $SSpec) -> Box<dyn Any>> $SQuerier for F {
    fn query(&self, s: &mut $SSpec) -> Box<dyn Any> {
        self(s)
    }
}

pub type $SHook = Box<dyn Fn(Box<dyn $SMutator>) -> Box<dyn $SMutator>>;

pub type $SInterceptor = Box<dyn Fn(Box<dyn $SQuerier>) -> Box<dyn $SQuerier>>;

pub struct $SConfig {
    pub driver: Rc<dyn $SDriver>,
    pub hooks: Vec<$SHook>,
    pub inters: Vec<$SInterceptor>,
}

pub fn $pwith_hooks(exec: impl Fn(&mut dyn $SMutation) -> Box<dyn Any> + 'static, hooks: &[$SHook]) -> Box<dyn $SMutator> {
    let mut next: Box<dyn $SMutator> = Box::new(exec);
    for h in hooks.iter().rev() {
        next = h(next);
    }
    next
}

pub fn $pwith_inters(q: impl Fn(&mut $SSpec) -> Box<dyn Any> + 'static, inters: &[$SInterceptor]) -> Box<dyn $SQuerier> {
    let mut next: Box<dyn $SQuerier> = Box::new(q);
    for i in inters.iter().rev() {
        next = i(next);
    }
    next
}

pub fn $pexecute(d: &dyn $SDriver, s: &mut $SSpec) {
    let mut sel = $SSelector { table: s.table, columns: Vec::new(), args: Vec::new() };
    for p in &s.preds {
        p(&mut sel);
    }
    for e in &s.edges {
        d.join(e.table);
    }
    if s.query {
        s.fields[0].value = d.first(&sel);
    }
    for f in &mut s.fields {
        f.value = d.store(f.column, f.value.clone());
    }
}
`
