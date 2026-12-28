use crate::rt::{p, sink, sink_string, source, source_string};

// chan--field: for each type a flow function and its control, which differs from it in one line.

struct ChansInt {
    a: std::sync::mpsc::Sender<i64>,
    b: std::sync::mpsc::Sender<i64>,
    from_a: std::sync::mpsc::Receiver<i64>,
    from_b: std::sync::mpsc::Receiver<i64>,
}

fn work_int(v: i64, out: std::sync::mpsc::Sender<i64>) {
    let _a = p("fixture.rs:12:4 work_int");
    out.send(v).unwrap();
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:17:15 flow_int");
    let (a, from_a) = std::sync::mpsc::channel::<i64>();
    let (b, from_b) = std::sync::mpsc::channel::<i64>();
    let chans = ChansInt { a, b, from_a, from_b };
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:22:37 closure");
        work_int(source(), chans.a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:26:37 closure");
        work_int(20, chans.b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink(chans.from_a.recv().unwrap());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:35:15 ctrl_int");
    let (a, from_a) = std::sync::mpsc::channel::<i64>();
    let (b, from_b) = std::sync::mpsc::channel::<i64>();
    let chans = ChansInt { a, b, from_a, from_b };
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:40:37 closure");
        work_int(source(), chans.a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:44:37 closure");
        work_int(20, chans.b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink(chans.from_b.recv().unwrap());
}

struct ChansString {
    a: std::sync::mpsc::Sender<String>,
    b: std::sync::mpsc::Sender<String>,
    from_a: std::sync::mpsc::Receiver<String>,
    from_b: std::sync::mpsc::Receiver<String>,
}

fn work_string(v: String, out: std::sync::mpsc::Sender<String>) {
    let _a = p("fixture.rs:60:4 work_string");
    out.send(v).unwrap();
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:65:15 flow_string");
    let (a, from_a) = std::sync::mpsc::channel::<String>();
    let (b, from_b) = std::sync::mpsc::channel::<String>();
    let chans = ChansString { a, b, from_a, from_b };
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:70:37 closure");
        work_string(source_string(), chans.a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:74:37 closure");
        work_string("c20".to_string(), chans.b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink_string(chans.from_a.recv().unwrap());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:83:15 ctrl_string");
    let (a, from_a) = std::sync::mpsc::channel::<String>();
    let (b, from_b) = std::sync::mpsc::channel::<String>();
    let chans = ChansString { a, b, from_a, from_b };
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:88:37 closure");
        work_string(source_string(), chans.a);
    });
    let g = std::thread::spawn(move || {
        let _a = p("fixture.rs:92:37 closure");
        work_string("c20".to_string(), chans.b);
    });
    h.join().unwrap();
    g.join().unwrap();
    sink_string(chans.from_b.recv().unwrap());
}
