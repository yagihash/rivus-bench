use crate::rt::{p, sink, sink_string, source, source_string};

// late--method-task: for each type a flow function and its control, which differs from it in one line.

struct JobInt {
    a: std::sync::Mutex<i64>,
}

impl JobInt {
    fn run(&self, open: std::sync::mpsc::Receiver<()>) {
        let _a = p("fixture.rs:10:8 run");
        open.recv().unwrap();
        sink(self.a.lock().unwrap().clone());
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let o = std::sync::Arc::new(JobInt { a: std::sync::Mutex::new(20) });
    let q = std::sync::Arc::new(JobInt { a: std::sync::Mutex::new(20) });
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let worker = o.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:23:37 closure");
        worker.run(open);
    });
    *o.a.lock().unwrap() = source();
    gate.send(()).unwrap();
    h.join().unwrap();
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:32:15 ctrl_int");
    let o = std::sync::Arc::new(JobInt { a: std::sync::Mutex::new(20) });
    let q = std::sync::Arc::new(JobInt { a: std::sync::Mutex::new(20) });
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let worker = o.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:38:37 closure");
        worker.run(open);
    });
    *q.a.lock().unwrap() = source();
    gate.send(()).unwrap();
    h.join().unwrap();
}

struct JobString {
    a: std::sync::Mutex<String>,
}

impl JobString {
    fn run(&self, open: std::sync::mpsc::Receiver<()>) {
        let _a = p("fixture.rs:52:8 run");
        open.recv().unwrap();
        sink_string(self.a.lock().unwrap().clone());
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:59:15 flow_string");
    let o = std::sync::Arc::new(JobString { a: std::sync::Mutex::new("c20".to_string()) });
    let q = std::sync::Arc::new(JobString { a: std::sync::Mutex::new("c20".to_string()) });
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let worker = o.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:65:37 closure");
        worker.run(open);
    });
    *o.a.lock().unwrap() = source_string();
    gate.send(()).unwrap();
    h.join().unwrap();
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:74:15 ctrl_string");
    let o = std::sync::Arc::new(JobString { a: std::sync::Mutex::new("c20".to_string()) });
    let q = std::sync::Arc::new(JobString { a: std::sync::Mutex::new("c20".to_string()) });
    let (gate, open) = std::sync::mpsc::channel::<()>();
    let worker = o.clone();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:80:37 closure");
        worker.run(open);
    });
    *q.a.lock().unwrap() = source_string();
    gate.send(()).unwrap();
    h.join().unwrap();
}
