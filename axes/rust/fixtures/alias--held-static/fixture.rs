use crate::rt::{p, sink, sink_string, source, source_string};

// alias--held-static: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    v: i64,
}

#[allow(non_upper_case_globals)]
static one_int: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjInt>>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static two_int: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjInt>>>> = std::sync::Mutex::new(None);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    *one_int.lock().unwrap() = Some(a.clone());
    *two_int.lock().unwrap() = Some(b.clone());
    one_int.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source();
    sink(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:24:15 ctrl_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    *one_int.lock().unwrap() = Some(a.clone());
    *two_int.lock().unwrap() = Some(b.clone());
    one_int.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source();
    sink(b.lock().unwrap().v.clone());
}

struct ObjString {
    v: String,
}

#[allow(non_upper_case_globals)]
static one_string: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjString>>>> = std::sync::Mutex::new(None);
#[allow(non_upper_case_globals)]
static two_string: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjString>>>> = std::sync::Mutex::new(None);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:43:15 flow_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    *one_string.lock().unwrap() = Some(a.clone());
    *two_string.lock().unwrap() = Some(b.clone());
    one_string.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source_string();
    sink_string(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:53:15 ctrl_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    *one_string.lock().unwrap() = Some(a.clone());
    *two_string.lock().unwrap() = Some(b.clone());
    one_string.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source_string();
    sink_string(b.lock().unwrap().v.clone());
}
