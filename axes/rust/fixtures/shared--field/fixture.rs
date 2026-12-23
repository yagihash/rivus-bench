use crate::rt::{p, sink, sink_string, source, source_string};

// shared--field: for each type a flow function and its control, which differs from it in one line.

#[derive(Default)]
struct RegInt {
    v: i64,
}

#[allow(non_upper_case_globals)]
static one_int: std::sync::LazyLock<std::sync::Mutex<RegInt>> = std::sync::LazyLock::new(Default::default);
#[allow(non_upper_case_globals)]
static two_int: std::sync::LazyLock<std::sync::Mutex<RegInt>> = std::sync::LazyLock::new(Default::default);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:15:15 flow_int");
    one_int.lock().unwrap().v = source();
    sink(one_int.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    one_int.lock().unwrap().v = source();
    sink(two_int.lock().unwrap().v.clone());
}

#[derive(Default)]
struct RegString {
    v: String,
}

#[allow(non_upper_case_globals)]
static one_string: std::sync::LazyLock<std::sync::Mutex<RegString>> = std::sync::LazyLock::new(Default::default);
#[allow(non_upper_case_globals)]
static two_string: std::sync::LazyLock<std::sync::Mutex<RegString>> = std::sync::LazyLock::new(Default::default);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    one_string.lock().unwrap().v = source_string();
    sink_string(one_string.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:43:15 ctrl_string");
    one_string.lock().unwrap().v = source_string();
    sink_string(two_string.lock().unwrap().v.clone());
}
