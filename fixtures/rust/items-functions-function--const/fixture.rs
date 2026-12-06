use crate::rt::{d, p, t};

// A `const fn` cannot call the probe (`p` is not `const`), so its body has none and a call of it at run time would not be seen: the fixture
// must not make one. It uses `square` only in a constant, which is evaluated at compile time and is not a call of the program.
const fn square(x: i32) -> i32 {
    x * x
}

const NINE: i32 = square(3);

pub fn fixture() {
    let _a = p("fixture.rs:11:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    t(100 + NINE + x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

const fn flow_arg_id(a: i64) -> i64 { a }

pub fn flow_arg() {
    let _a = p("fixture.rs:28:8 flow_arg");
    let a: i64 = source();
    let u: i64 = 20;
    let r = flow_arg_id(a);
    sink(r);
}

const fn flow_arg_string_id(a: String) -> String { a }

pub fn flow_arg_string() {
    let _a = p("fixture.rs:38:8 flow_arg_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let r = flow_arg_string_id(a);
    sink_string(r);
}

const fn ctrl_1_id(a: i64) -> i64 { a }

pub fn ctrl_1() {
    let _a = p("fixture.rs:48:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let r = ctrl_1_id(a);
    sink(r);
}

const fn ctrl_2_id(a: String) -> String { a }

pub fn ctrl_2() {
    let _a = p("fixture.rs:58:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let r = ctrl_2_id(a);
    sink_string(r);
}
