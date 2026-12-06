use crate::rt::{d, p, t};

// Parameters, a return type and a call that passes arguments.
fn add(a: i32, b: i32) -> i32 {
    let _a = p("fixture.rs:4:4 add");
    t(2);
    a + b
}

pub fn fixture() {
    let _a = p("fixture.rs:10:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let s = add(x, 2);
    t(100 + s);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_arg_first_add(a: i64, b: i64) -> i64 { a + &b }

pub fn flow_arg_first() {
    let _a = p("fixture.rs:28:8 flow_arg_first");
    let a: i64 = source();
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_arg_first_add(a, b);
    sink(r);
}

fn flow_arg_second_add(a: i64, b: i64) -> i64 { a + &b }

pub fn flow_arg_second() {
    let _a = p("fixture.rs:39:8 flow_arg_second");
    let a: i64 = 10;
    let b: i64 = source();
    let u: i64 = 30;
    let r = flow_arg_second_add(a, b);
    sink(r);
}

fn flow_arg_first_string_add(a: String, b: String) -> String { a + &b }

pub fn flow_arg_first_string() {
    let _a = p("fixture.rs:50:8 flow_arg_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_arg_first_string_add(a, b);
    sink_string(r);
}

fn flow_arg_second_string_add(a: String, b: String) -> String { a + &b }

pub fn flow_arg_second_string() {
    let _a = p("fixture.rs:61:8 flow_arg_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let u: String = "c30".to_string();
    let r = flow_arg_second_string_add(a, b);
    sink_string(r);
}

fn ctrl_1_add(a: i64, b: i64) -> i64 { a + &b }

pub fn ctrl_1() {
    let _a = p("fixture.rs:72:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = source();
    let r = ctrl_1_add(a, b);
    sink(r);
}

fn ctrl_2_add(a: String, b: String) -> String { a + &b }

pub fn ctrl_2() {
    let _a = p("fixture.rs:83:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = source_string();
    let r = ctrl_2_add(a, b);
    sink_string(r);
}
