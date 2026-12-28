use crate::rt::{p, sink, sink_string, source, source_string};

// chan--reply: for each type a flow function and its control, which differs from it in one line.

struct ReqInt {
    s: i64,
    t: i64,
    c: std::sync::mpsc::Sender<i64>,
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:11:15 flow_int");
    let (q, jobs) = std::sync::mpsc::channel::<ReqInt>();
    let (reply, answer) = std::sync::mpsc::channel::<i64>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:15:37 closure");
        let r = jobs.recv().unwrap();
        r.c.send(r.s).unwrap();
    });
    q.send(ReqInt { s: source(), t: 20, c: reply }).unwrap();
    sink(answer.recv().unwrap());
    h.join().unwrap();
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:25:15 ctrl_int");
    let (q, jobs) = std::sync::mpsc::channel::<ReqInt>();
    let (reply, answer) = std::sync::mpsc::channel::<i64>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:29:37 closure");
        let r = jobs.recv().unwrap();
        r.c.send(r.s).unwrap();
    });
    q.send(ReqInt { s: 20, t: source(), c: reply }).unwrap();
    sink(answer.recv().unwrap());
    h.join().unwrap();
}

struct ReqString {
    s: String,
    t: String,
    c: std::sync::mpsc::Sender<String>,
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:45:15 flow_string");
    let (q, jobs) = std::sync::mpsc::channel::<ReqString>();
    let (reply, answer) = std::sync::mpsc::channel::<String>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:49:37 closure");
        let r = jobs.recv().unwrap();
        r.c.send(r.s).unwrap();
    });
    q.send(ReqString { s: source_string(), t: "c20".to_string(), c: reply }).unwrap();
    sink_string(answer.recv().unwrap());
    h.join().unwrap();
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:59:15 ctrl_string");
    let (q, jobs) = std::sync::mpsc::channel::<ReqString>();
    let (reply, answer) = std::sync::mpsc::channel::<String>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:63:37 closure");
        let r = jobs.recv().unwrap();
        r.c.send(r.s).unwrap();
    });
    q.send(ReqString { s: "c20".to_string(), t: source_string(), c: reply }).unwrap();
    sink_string(answer.recv().unwrap());
    h.join().unwrap();
}
