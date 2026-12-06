use crate::rt::{p, t};
use std::ops::{Index, IndexMut};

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

impl IndexMut<usize> for B {
    fn index_mut(&mut self, i: usize) -> &mut i32 {
        let _a = p("fixture.rs:19:8 index_mut");
        t(7);
        &mut self.v[i]
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let mut b = B { v: [10, 20, 30] };
    b[1] = 25;
    t(100 + b.v[1]);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

struct OvX<T>([T; 2]);

impl<T> std::ops::Index<usize> for OvX<T> {
    type Output = T;
    fn index(&self, i: usize) -> &T {
        let _a = p("fixture.rs:43:8 index");
        &self.0[i]
    }
}

impl<T> std::ops::IndexMut<usize> for OvX<T> {
    fn index_mut(&mut self, i: usize) -> &mut T {
        let _a = p("fixture.rs:50:8 index_mut");
        &mut self.0[i]
    }
}

pub fn flow_written() {
    let _a = p("fixture.rs:56:8 flow_written");
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = source();
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_second() {
    let _a = p("fixture.rs:69:8 flow_second");
    let p = 10;
    let q = source();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn flow_written_string() {
    let _a = p("fixture.rs:82:8 flow_written_string");
    let p = "c10".to_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = source_string();
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn flow_second_string() {
    let _a = p("fixture.rs:95:8 flow_second_string");
    let p = "c10".to_string();
    let q = source_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = "c30".to_string();
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:108:8 ctrl_1");
    let p = source();
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:121:8 ctrl_2");
    let p = source_string();
    let q = "c20".to_string();
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = "c30".to_string();
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    sink_string(r);
}
