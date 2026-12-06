use crate::rt::{p, t};

fn len<const N: usize>(_a: [i32; N]) -> i32 {
    let _a = p("fixture.rs:3:4 len");
    t(7);
    N as i32
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    let v = len([1, 2, 3]);
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:21:4 flow_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem() {
    let _a = p("fixture.rs:27:8 flow_elem");
    let a: i64 = source();
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_first(arr);
    sink(r);
}

fn flow_elem_string_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:36:4 flow_elem_string_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string() {
    let _a = p("fixture.rs:42:8 flow_elem_string");
    let a: String = source_string();
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_first(arr);
    sink_string(r);
}

fn ctrl_1_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:51:4 ctrl_1_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:57:8 ctrl_1");
    let a: i64 = 10;
    let u: i64 = source();
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_first(arr);
    sink(r);
}

fn ctrl_2_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:66:4 ctrl_2_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:72:8 ctrl_2");
    let a: String = "c10".to_string();
    let u: String = source_string();
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_first(arr);
    sink_string(r);
}
