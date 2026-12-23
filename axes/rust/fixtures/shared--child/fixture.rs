use crate::rt::{p, sink, sink_string, source, source_string};

// shared--child: for each type a flow function and its control, which differs from it in one line.

#[derive(Default)]
struct LeafInt {
    v: std::sync::Mutex<i64>,
}

#[derive(Default)]
struct RegInt {
    l: LeafInt,
    r: LeafInt,
}

impl RegInt {
    fn left(&self) -> &LeafInt {
        let _a = p("fixture.rs:17:8 left");
        &self.l
    }

    fn right(&self) -> &LeafInt {
        let _a = p("fixture.rs:22:8 right");
        &self.r
    }
}

fn one_int() -> &'static RegInt {
    let _a = p("fixture.rs:28:4 one_int");
    #[allow(non_upper_case_globals)]
    static cell_int: std::sync::OnceLock<RegInt> = std::sync::OnceLock::new();
    cell_int.get_or_init(Default::default)
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:35:15 flow_int");
    *one_int().left().v.lock().unwrap() = source();
    sink(one_int().left().v.lock().unwrap().clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:41:15 ctrl_int");
    *one_int().left().v.lock().unwrap() = source();
    sink(one_int().right().v.lock().unwrap().clone());
}

#[derive(Default)]
struct LeafString {
    v: std::sync::Mutex<String>,
}

#[derive(Default)]
struct RegString {
    l: LeafString,
    r: LeafString,
}

impl RegString {
    fn left(&self) -> &LeafString {
        let _a = p("fixture.rs:59:8 left");
        &self.l
    }

    fn right(&self) -> &LeafString {
        let _a = p("fixture.rs:64:8 right");
        &self.r
    }
}

fn one_string() -> &'static RegString {
    let _a = p("fixture.rs:70:4 one_string");
    #[allow(non_upper_case_globals)]
    static cell_string: std::sync::OnceLock<RegString> = std::sync::OnceLock::new();
    cell_string.get_or_init(Default::default)
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:77:15 flow_string");
    *one_string().left().v.lock().unwrap() = source_string();
    sink_string(one_string().left().v.lock().unwrap().clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:83:15 ctrl_string");
    *one_string().left().v.lock().unwrap() = source_string();
    sink_string(one_string().right().v.lock().unwrap().clone());
}
