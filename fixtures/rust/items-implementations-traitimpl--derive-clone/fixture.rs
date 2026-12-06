use crate::rt::{p, t};

struct Id {
    n: i32,
}
impl Clone for Id {
    fn clone(&self) -> Id {
        let _a = p("fixture.rs:7:8 clone");
        t(5);
        Id { n: self.n }
    }
}

// `#[derive(Clone)]` writes `impl Clone for Pair` for us: its `clone` calls `Id::clone` for the field.
#[derive(Clone)]
struct Pair {
    id: Id,
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let a = Pair { id: Id { n: 1 } };
    let b = a.clone();
    t(100 + b.id.n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[derive(Clone)]
struct FlP<T> { v: T }

pub fn flow_clone() {
    let _a = p("fixture.rs:36:8 flow_clone");
    let a = FlP { v: source() };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn flow_clone_string() {
    let _a = p("fixture.rs:44:8 flow_clone_string");
    let a = FlP { v: source_string() };
    let u: String = "c20".to_string();
    let b = a.clone();
    sink_string(b.v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:52:8 ctrl_1");
    let a = FlP { v: 10 };
    let u: i64 = source();
    let b = a.clone();
    sink(b.v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:60:8 ctrl_2");
    let a = FlP { v: "c10".to_string() };
    let u: String = source_string();
    let b = a.clone();
    sink_string(b.v);
}
