use crate::rt::{d, p, t};

// A type with a Drop of the fixture: where its drop runs shows whether a binding moved the value out of its owner. A binding
// by value moves it, so it is dropped at the end of the arm that owns the binding; `ref`, `ref mut` and the default binding
// mode through a reference only borrow it, so it is dropped with its owner, at the end of fixture.
struct Noisy {
    n: u8,
}

impl Drop for Noisy {
    fn drop(&mut self) {
        let _a = p("fixture.rs:11:8 drop");
        t(20);
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let mut s = None;
    if d() {
        s = Some(Noisy { n: 1 });
    }
    // `whole @ Some(_)` binds the whole value by move and also matches the sub-pattern (which binds nothing).
    match s {
        whole @ Some(_) => {
            t(2);
        }
        None => {
            t(3);
        }
    }
    t(4);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_at_whole() {
    let _a = p("fixture.rs:41:8 flow_at_whole");
    let c: i64 = source();
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_at_miss() {
    let _a = p("fixture.rs:53:8 flow_at_miss");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => source(),
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_at_whole_string() {
    let _a = p("fixture.rs:65:8 flow_at_whole_string");
    let c: String = source_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn flow_at_miss_string() {
    let _a = p("fixture.rs:77:8 flow_at_miss_string");
    let c: String = "c20".to_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => source_string(),
    };
    let _u: String = "c30".to_string();
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:89:8 ctrl_1");
    let c: i64 = 20;
    let k: bool = d();
    let x: i64 = match (c, k) {
        n @ (_, true) => n.0,
        _ => 10,
    };
    let _u: i64 = source();
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:101:8 ctrl_2");
    let c: String = "c20".to_string();
    let k: bool = d();
    let x: String = match (c, k) {
        n @ (_, true) => n.0,
        _ => "c10".to_string(),
    };
    let _u: String = source_string();
    sink_string(x);
}
