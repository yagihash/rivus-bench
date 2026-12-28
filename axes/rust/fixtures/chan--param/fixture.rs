use crate::rt::{p, sink, sink_string, source, source_string};

// chan--param: for each type a flow function and its control, which differs from it in one line.

fn work_int(v: i64, out: std::sync::mpsc::Sender<i64>) {
    let _a = p("fixture.rs:5:4 work_int");
    out.send(v).unwrap();
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:10:15 flow_int");
    let (a, from_a) = std::sync::mpsc::channel::<i64>();
    let (b, from_b) = std::sync::mpsc::channel::<i64>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:14:37 closure");
        work_int(source(), a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:18:37 closure");
        work_int(20, b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink(from_a.recv().unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:27:15 ctrl_int");
    let (a, from_a) = std::sync::mpsc::channel::<i64>();
    let (b, from_b) = std::sync::mpsc::channel::<i64>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:31:37 closure");
        work_int(source(), a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:35:37 closure");
        work_int(20, b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink(from_b.recv().unwrap());
}

fn work_string(v: String, out: std::sync::mpsc::Sender<String>) {
    let _a = p("fixture.rs:44:4 work_string");
    out.send(v).unwrap();
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:49:15 flow_string");
    let (a, from_a) = std::sync::mpsc::channel::<String>();
    let (b, from_b) = std::sync::mpsc::channel::<String>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:53:37 closure");
        work_string(source_string(), a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:57:37 closure");
        work_string("c20".to_string(), b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink_string(from_a.recv().unwrap());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:66:15 ctrl_string");
    let (a, from_a) = std::sync::mpsc::channel::<String>();
    let (b, from_b) = std::sync::mpsc::channel::<String>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:70:37 closure");
        work_string(source_string(), a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:74:37 closure");
        work_string("c20".to_string(), b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink_string(from_b.recv().unwrap());
}
