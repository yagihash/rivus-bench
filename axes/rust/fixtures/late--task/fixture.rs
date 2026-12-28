use crate::rt::{p, sink, sink_string, source, source_string};

// late--task: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let s = std::sync::Arc::new(std::sync::Mutex::new(20));
    let t = std::sync::Arc::new(std::sync::Mutex::new(20));
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let shared = s.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:11:37 closure");
        open.recv().unwrap();
        sink(shared.lock().unwrap().clone());
    });
    *s.lock().unwrap() = source();
    gate.send(()).unwrap();
    h.join().unwrap();
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let s = std::sync::Arc::new(std::sync::Mutex::new(20));
    let t = std::sync::Arc::new(std::sync::Mutex::new(20));
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let shared = s.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:27:37 closure");
        open.recv().unwrap();
        sink(shared.lock().unwrap().clone());
    });
    *t.lock().unwrap() = source();
    gate.send(()).unwrap();
    h.join().unwrap();
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let s = std::sync::Arc::new(std::sync::Mutex::new("c20".to_string()));
    let t = std::sync::Arc::new(std::sync::Mutex::new("c20".to_string()));
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let shared = s.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:43:37 closure");
        open.recv().unwrap();
        sink_string(shared.lock().unwrap().clone());
    });
    *s.lock().unwrap() = source_string();
    gate.send(()).unwrap();
    h.join().unwrap();
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:53:15 ctrl_string");
    let s = std::sync::Arc::new(std::sync::Mutex::new("c20".to_string()));
    let t = std::sync::Arc::new(std::sync::Mutex::new("c20".to_string()));
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let shared = s.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:59:37 closure");
        open.recv().unwrap();
        sink_string(shared.lock().unwrap().clone());
    });
    *t.lock().unwrap() = source_string();
    gate.send(()).unwrap();
    h.join().unwrap();
}
