use crate::rt::{p, sink, sink_string, source, source_string};

// shared--first-use: for each type a flow function and its control, which differs from it in one line.

struct RegInt {
    v: i64,
    w: i64,
}

#[allow(non_upper_case_globals)]
static cache_int: std::sync::Mutex<Option<RegInt>> = std::sync::Mutex::new(None);

fn new_int() -> RegInt {
    let _a = p("fixture.rs:13:4 new_int");
    RegInt { v: 20, w: 30 }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:18:15 flow_int");
    *cache_int.lock().unwrap() = None;
    cache_int.lock().unwrap().get_or_insert_with(new_int).v = source();
    sink(cache_int.lock().unwrap().get_or_insert_with(new_int).v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    *cache_int.lock().unwrap() = None;
    cache_int.lock().unwrap().get_or_insert_with(new_int).v = source();
    sink(cache_int.lock().unwrap().get_or_insert_with(new_int).w.clone());
}

struct RegString {
    v: String,
    w: String,
}

#[allow(non_upper_case_globals)]
static cache_string: std::sync::Mutex<Option<RegString>> = std::sync::Mutex::new(None);

fn new_string() -> RegString {
    let _a = p("fixture.rs:40:4 new_string");
    RegString { v: "c20".to_string(), w: "c30".to_string() }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    *cache_string.lock().unwrap() = None;
    cache_string.lock().unwrap().get_or_insert_with(new_string).v = source_string();
    sink_string(cache_string.lock().unwrap().get_or_insert_with(new_string).v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:52:15 ctrl_string");
    *cache_string.lock().unwrap() = None;
    cache_string.lock().unwrap().get_or_insert_with(new_string).v = source_string();
    sink_string(cache_string.lock().unwrap().get_or_insert_with(new_string).w.clone());
}
