use crate::rt::{p, sink, sink_string, source, source_string};

// branch--table-call: for each type a flow function and its control, which differs from it in one line.

struct HoldInt {
    a: i64,
    b: i64,
}

struct HdlInt {
    name: &'static str,
    f: fn(&mut HoldInt, i64),
}

fn set_int(o: &mut HoldInt, v: i64) {
    let _a = p("fixture.rs:15:4 set_int");
    o.a = v;
}

fn clr_int(o: &mut HoldInt, _v: i64) {
    let _a = p("fixture.rs:20:4 clr_int");
    o.a = 30;
}

fn run_int(hs: &Vec<HdlInt>, name: &str, o: &mut HoldInt, v: i64) {
    let _a = p("fixture.rs:25:4 run_int");
    for h in hs {
        if h.name == name {
            (h.f)(o, v);
            return;
        }
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:35:15 flow_int");
    let mut o = HoldInt { a: 20, b: 20 };
    let hs = vec![HdlInt { name: "set", f: set_int }, HdlInt { name: "clr", f: clr_int }];
    run_int(&hs, "set", &mut o, source());
    sink(o.a.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:43:15 ctrl_int");
    let mut o = HoldInt { a: 20, b: 20 };
    let hs = vec![HdlInt { name: "set", f: set_int }, HdlInt { name: "clr", f: clr_int }];
    run_int(&hs, "clr", &mut o, source());
    sink(o.a.clone());
}

struct HoldString {
    a: String,
    b: String,
}

struct HdlString {
    name: &'static str,
    f: fn(&mut HoldString, String),
}

fn set_string(o: &mut HoldString, v: String) {
    let _a = p("fixture.rs:61:4 set_string");
    o.a = v;
}

fn clr_string(o: &mut HoldString, _v: String) {
    let _a = p("fixture.rs:66:4 clr_string");
    o.a = "c30".to_string();
}

fn run_string(hs: &Vec<HdlString>, name: &str, o: &mut HoldString, v: String) {
    let _a = p("fixture.rs:71:4 run_string");
    for h in hs {
        if h.name == name {
            (h.f)(o, v);
            return;
        }
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:81:15 flow_string");
    let mut o = HoldString { a: "c20".to_string(), b: "c20".to_string() };
    let hs = vec![HdlString { name: "set", f: set_string }, HdlString { name: "clr", f: clr_string }];
    run_string(&hs, "set", &mut o, source_string());
    sink_string(o.a.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:89:15 ctrl_string");
    let mut o = HoldString { a: "c20".to_string(), b: "c20".to_string() };
    let hs = vec![HdlString { name: "set", f: set_string }, HdlString { name: "clr", f: clr_string }];
    run_string(&hs, "clr", &mut o, source_string());
    sink_string(o.a.clone());
}
