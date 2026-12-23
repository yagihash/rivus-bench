use crate::rt::{p, sink, sink_string, source, source_string};

// alias--held-global-map: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    v: i64,
}

static MAP_INT: std::sync::Mutex<std::collections::BTreeMap<&str, std::sync::Arc<std::sync::Mutex<ObjInt>>>> = std::sync::Mutex::new(std::collections::BTreeMap::new());

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:11:15 flow_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    MAP_INT.lock().unwrap().insert("one", a.clone());
    MAP_INT.lock().unwrap().insert("two", b.clone());
    MAP_INT.lock().unwrap().get("one").unwrap().lock().unwrap().v = source();
    sink(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    MAP_INT.lock().unwrap().insert("one", a.clone());
    MAP_INT.lock().unwrap().insert("two", b.clone());
    MAP_INT.lock().unwrap().get("one").unwrap().lock().unwrap().v = source();
    sink(b.lock().unwrap().v.clone());
}

struct ObjString {
    v: String,
}

static MAP_STRING: std::sync::Mutex<std::collections::BTreeMap<&str, std::sync::Arc<std::sync::Mutex<ObjString>>>> = std::sync::Mutex::new(std::collections::BTreeMap::new());

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    MAP_STRING.lock().unwrap().insert("one", a.clone());
    MAP_STRING.lock().unwrap().insert("two", b.clone());
    MAP_STRING.lock().unwrap().get("one").unwrap().lock().unwrap().v = source_string();
    sink_string(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:47:15 ctrl_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    MAP_STRING.lock().unwrap().insert("one", a.clone());
    MAP_STRING.lock().unwrap().insert("two", b.clone());
    MAP_STRING.lock().unwrap().get("one").unwrap().lock().unwrap().v = source_string();
    sink_string(b.lock().unwrap().v.clone());
}
