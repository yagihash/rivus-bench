use crate::rt::{p, sink, sink_string, source, source_string};

// recv--call: for each type a flow function and its control, which differs from it in one line.

struct HolderInt {
    v: i64,
}

trait GetInt {
    fn get(&self) -> i64;
}

impl GetInt for HolderInt {
    fn get(&self) -> i64 {
        let _a = p("fixture.rs:14:8 get");
        self.v.clone()
    }
}

fn read_int(g: &dyn GetInt) -> i64 {
    let _a = p("fixture.rs:20:4 read_int");
    g.get()
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:25:15 flow_int");
    let a = HolderInt { v: source() };
    let b = HolderInt { v: 20 };
    sink(read_int(&a));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let a = HolderInt { v: source() };
    let b = HolderInt { v: 20 };
    sink(read_int(&b));
}

struct HolderString {
    v: String,
}

trait GetString {
    fn get(&self) -> String;
}

impl GetString for HolderString {
    fn get(&self) -> String {
        let _a = p("fixture.rs:48:8 get");
        self.v.clone()
    }
}

fn read_string(g: &dyn GetString) -> String {
    let _a = p("fixture.rs:54:4 read_string");
    g.get()
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let a = HolderString { v: source_string() };
    let b = HolderString { v: "c20".to_string() };
    sink_string(read_string(&a));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:66:15 ctrl_string");
    let a = HolderString { v: source_string() };
    let b = HolderString { v: "c20".to_string() };
    sink_string(read_string(&b));
}
