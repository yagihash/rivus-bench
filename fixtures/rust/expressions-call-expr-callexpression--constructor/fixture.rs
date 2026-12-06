use crate::rt::{p, t};

struct W(i32);

enum E {
    V(i32),
}

fn one() -> i32 {
    let _a = p("fixture.rs:9:4 one");
    t(5);
    1
}

fn two() -> i32 {
    let _a = p("fixture.rs:15:4 two");
    t(7);
    2
}

fn double(x: i32) -> i32 {
    let _a = p("fixture.rs:21:4 double");
    t(6);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    // A tuple struct and an enum variant are built by a call-shaped expression; it calls no function of the fixture, only its argument does.
    let w = W(
        one(),
    );
    let e = E::V(
        two(),
    );
    let E::V(x) = e;
    t(100 + w.0 * 10 + x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvT<T>(T, T);

pub fn flow_arg() {
    let _a = p("fixture.rs:48:8 flow_arg");
    let a: i64 = source();
    let b: i64 = 20;
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn flow_arg_string() {
    let _a = p("fixture.rs:57:8 flow_arg_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let t = OvT(a, b);
    let r = t.0;
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:66:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = source();
    let t = OvT(a, b);
    let r = t.0;
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:75:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let t = OvT(a, b);
    let r = t.0;
    sink_string(r);
}
