use crate::rt::{d, p, t};

// The children of the scope that are not joined by hand are joined at its end, in the order they were spawned. One thread is
// alive at a time (a child is joined before the next spawn).
fn child() -> i32 {
    let _a = p("fixture.rs:5:4 child");
    t(10);
    1
}

fn last() -> i32 {
    let _a = p("fixture.rs:11:4 last");
    t(11);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    std::thread::scope(|s| {
        let _a = p("fixture.rs:20:25 closure");
        t(2);
        let h = s.spawn(child);
        let r = h.join();
        if r.is_ok() {
            t(3);
        }
        if d() {
            let _l = s.spawn(last);
        }
        t(4);
    });
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_scope_join() {
    let _a = p("fixture.rs:40:8 flow_scope_join");
    let x: i64 = source();
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:45:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:47:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_string() {
    let _a = p("fixture.rs:57:8 flow_scope_join_string");
    let x: String = source_string();
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:62:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:64:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:74:8 ctrl_1");
    let x: i64 = 10;
    let y: i64 = source();
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:79:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:81:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:91:8 ctrl_2");
    let x: String = "c10".to_string();
    let y: String = source_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:96:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:98:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}
