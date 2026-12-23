use crate::rt::{p, sink, sink_string, source, source_string};

// alias--held-static: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    v: i64,
}

static ONE_INT: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjInt>>>> = std::sync::Mutex::new(None);
static TWO_INT: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjInt>>>> = std::sync::Mutex::new(None);

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:12:15 flow_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    *ONE_INT.lock().unwrap() = Some(a.clone());
    *TWO_INT.lock().unwrap() = Some(b.clone());
    ONE_INT.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source();
    sink(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:22:15 ctrl_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    *ONE_INT.lock().unwrap() = Some(a.clone());
    *TWO_INT.lock().unwrap() = Some(b.clone());
    ONE_INT.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source();
    sink(b.lock().unwrap().v.clone());
}

struct ObjString {
    v: String,
}

static ONE_STRING: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjString>>>> = std::sync::Mutex::new(None);
static TWO_STRING: std::sync::Mutex<Option<std::sync::Arc<std::sync::Mutex<ObjString>>>> = std::sync::Mutex::new(None);

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:39:15 flow_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    *ONE_STRING.lock().unwrap() = Some(a.clone());
    *TWO_STRING.lock().unwrap() = Some(b.clone());
    ONE_STRING.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source_string();
    sink_string(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:49:15 ctrl_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    *ONE_STRING.lock().unwrap() = Some(a.clone());
    *TWO_STRING.lock().unwrap() = Some(b.clone());
    ONE_STRING.lock().unwrap().as_ref().unwrap().lock().unwrap().v = source_string();
    sink_string(b.lock().unwrap().v.clone());
}
