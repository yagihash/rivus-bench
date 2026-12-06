use crate::rt::{p, t};
use std::ops::Index;

// A type of the fixture with its own Index: `b[i]` calls index, or index_mut when it is assigned to (an implicit call).
struct B {
    v: [i32; 3],
}

impl Index<usize> for B {
    type Output = i32;
    fn index(&self, i: usize) -> &i32 {
        let _a = p("fixture.rs:11:8 index");
        t(6);
        &self.v[i]
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:18:8 fixture");
    t(1);
    let b = B { v: [10, 20, 30] };
    t(100 + b[1]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvX<T>([T; 2]);

impl<T> std::ops::Index<usize> for OvX<T> {
    type Output = T;
    fn index(&self, i: usize) -> &T {
        let _a = p("fixture.rs:34:8 index");
        &self.0[i]
    }
}

pub fn flow_first() {
    let _a = p("fixture.rs:40:8 flow_first");
    let _k = 30;
    let p = source();
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_second() {
    let _a = p("fixture.rs:53:8 flow_second");
    let _k = 30;
    let p = 10;
    let q = source();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_first_string() {
    let _a = p("fixture.rs:66:8 flow_first_string");
    let _k = "c30".to_string();
    let p = source_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn flow_second_string() {
    let _a = p("fixture.rs:79:8 flow_second_string");
    let _k = "c30".to_string();
    let p = "c10".to_string();
    let q = source_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:92:8 ctrl_1");
    let _k = source();
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:105:8 ctrl_2");
    let _k = source_string();
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}
