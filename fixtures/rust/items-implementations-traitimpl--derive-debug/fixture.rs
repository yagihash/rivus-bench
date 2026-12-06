use crate::rt::{p, t};
use std::fmt;

struct Id {
    n: i32,
}
impl fmt::Debug for Id {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:8:8 fmt");
        t(5);
        f.write_str("Id")
    }
}

// `#[derive(Debug)]` writes `impl Debug for Pair`: its `fmt` formats the field with `Id::fmt`.
#[derive(Debug)]
struct Pair {
    id: Id,
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let a = Pair { id: Id { n: 1 } };
    let s = format!("{:?}", a);
    t(100 + s.len() as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[derive(Debug)]
struct FlP<T> { v: T }

trait FlOut { fn fl_out(s: String) -> Self; }
impl FlOut for i64 {
    fn fl_out(s: String) -> i64 {
        let _a = p("fixture.rs:39:8 FlOut::fl_out");
        s.len() as i64
    }
}
impl FlOut for String { fn fl_out(s: String) -> String { s } }

pub fn flow_debug_text() {
    let _a = p("fixture.rs:46:8 flow_debug_text");
    let a = FlP { v: source() };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn flow_debug_text_string() {
    let _a = p("fixture.rs:55:8 flow_debug_text_string");
    let a = FlP { v: source_string() };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:64:8 ctrl_1");
    let a = FlP { v: 10 };
    let u: i64 = source();
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:73:8 ctrl_2");
    let a = FlP { v: "c10".to_string() };
    let u: String = source_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}
