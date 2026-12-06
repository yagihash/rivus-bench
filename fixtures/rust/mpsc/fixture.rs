use crate::rt::{d, p, t};

use std::sync::mpsc;

// A message goes through an `mpsc` channel from a spawned thread to the spawner. The spawner joins the child before it
// receives, so one thread is alive at a time. The message is dropped where its last owner ends: on the receiving thread, by the
// drop glue at the end of `fixture`, not on the thread that made it.
struct Msg {
    n: i32,
}

impl Drop for Msg {
    fn drop(&mut self) {
        let _a = p("fixture.rs:13:8 drop");
        t(12);
    }
}

fn make(n: i32) -> Msg {
    let _a = p("fixture.rs:19:4 make");
    t(10);
    Msg { n }
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let ch = mpsc::channel();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:31:32 closure");
        let m = make(1);
        let _s = tx.send(m);
        t(11);
    });
    let _r = h.join();
    let got = rx.recv();
    if d() {
        t(2);
    }
    if got.is_ok() {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_mpsc_send() {
    let _a = p("fixture.rs:52:8 flow_mpsc_send");
    let x: i64 = source();
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:59:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn flow_mpsc_send_string() {
    let _a = p("fixture.rs:69:8 flow_mpsc_send_string");
    let x: String = source_string();
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:76:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:86:8 ctrl_1");
    let x: i64 = 10;
    let y: i64 = source();
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:93:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:103:8 ctrl_2");
    let x: String = "c10".to_string();
    let y: String = source_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:110:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}
