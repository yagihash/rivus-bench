use crate::rt::{p, sink, sink_string, source, source_string};

// alias--held-global-list: for each type a flow function and its control, which differs from it in one line.

struct ObjInt {
    v: i64,
}

static LIST_INT: std::sync::Mutex<Vec<std::sync::Arc<std::sync::Mutex<ObjInt>>>> = std::sync::Mutex::new(Vec::new());

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:11:15 flow_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    *LIST_INT.lock().unwrap() = vec![a.clone(), b.clone()];
    LIST_INT.lock().unwrap()[0].lock().unwrap().v = source();
    sink(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:20:15 ctrl_int");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 20 }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjInt { v: 30 }));
    *LIST_INT.lock().unwrap() = vec![a.clone(), b.clone()];
    LIST_INT.lock().unwrap()[0].lock().unwrap().v = source();
    sink(b.lock().unwrap().v.clone());
}

struct ObjString {
    v: String,
}

static LIST_STRING: std::sync::Mutex<Vec<std::sync::Arc<std::sync::Mutex<ObjString>>>> = std::sync::Mutex::new(Vec::new());

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:35:15 flow_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    *LIST_STRING.lock().unwrap() = vec![a.clone(), b.clone()];
    LIST_STRING.lock().unwrap()[0].lock().unwrap().v = source_string();
    sink_string(a.lock().unwrap().v.clone());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:44:15 ctrl_string");
    let a = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c20".to_string() }));
    let b = std::sync::Arc::new(std::sync::Mutex::new(ObjString { v: "c30".to_string() }));
    *LIST_STRING.lock().unwrap() = vec![a.clone(), b.clone()];
    LIST_STRING.lock().unwrap()[0].lock().unwrap().v = source_string();
    sink_string(b.lock().unwrap().v.clone());
}
