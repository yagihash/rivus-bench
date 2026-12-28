use crate::rt::{p, sink, sink_string, source, source_string};

// chan--of-chan: for each type a flow function and its control, which differs from it in one line.

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:5:15 flow_int");
    let (a, from_a) = std::sync::mpsc::channel::<i64>();
    let (b, from_b) = std::sync::mpsc::channel::<i64>();
    let (cc, inbox) = std::sync::mpsc::channel::<std::sync::mpsc::Sender<i64>>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:10:37 closure");
        let c = inbox.recv().unwrap();
        c.send(source()).unwrap();
    });
    b.send(20).unwrap();
    cc.send(a).unwrap();
    h.join().unwrap();
    sink(from_a.recv().unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:21:15 ctrl_int");
    let (a, from_a) = std::sync::mpsc::channel::<i64>();
    let (b, from_b) = std::sync::mpsc::channel::<i64>();
    let (cc, inbox) = std::sync::mpsc::channel::<std::sync::mpsc::Sender<i64>>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:26:37 closure");
        let c = inbox.recv().unwrap();
        c.send(source()).unwrap();
    });
    b.send(20).unwrap();
    cc.send(a).unwrap();
    h.join().unwrap();
    sink(from_b.recv().unwrap());
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:37:15 flow_string");
    let (a, from_a) = std::sync::mpsc::channel::<String>();
    let (b, from_b) = std::sync::mpsc::channel::<String>();
    let (cc, inbox) = std::sync::mpsc::channel::<std::sync::mpsc::Sender<String>>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:42:37 closure");
        let c = inbox.recv().unwrap();
        c.send(source_string()).unwrap();
    });
    b.send("c20".to_string()).unwrap();
    cc.send(a).unwrap();
    h.join().unwrap();
    sink_string(from_a.recv().unwrap());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:53:15 ctrl_string");
    let (a, from_a) = std::sync::mpsc::channel::<String>();
    let (b, from_b) = std::sync::mpsc::channel::<String>();
    let (cc, inbox) = std::sync::mpsc::channel::<std::sync::mpsc::Sender<String>>();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:58:37 closure");
        let c = inbox.recv().unwrap();
        c.send(source_string()).unwrap();
    });
    b.send("c20".to_string()).unwrap();
    cc.send(a).unwrap();
    h.join().unwrap();
    sink_string(from_b.recv().unwrap());
}
