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

use crate::rt::{sink, source};

struct OvX([i64; 2]);

impl std::ops::Index<usize> for OvX {
    type Output = i64;
    fn index(&self, i: usize) -> &i64 {
        let _a = p("fixture.rs:43:8 index");
        &self.0[i]
    }
}

impl std::ops::IndexMut<usize> for OvX {
    fn index_mut(&mut self, i: usize) -> &mut i64 {
        let _a = p("fixture.rs:50:8 index_mut");
        &mut self.0[i]
    }
}

pub fn flow_written() {
    let _a = p("fixture.rs:56:8 flow_written");
    let arr = [10, 20];
    let mut x = OvX(arr);
    x[0] = source();
    sink(x[0] * 100 + x[1]);
}

pub fn flow_second() {
    let _a = p("fixture.rs:64:8 flow_second");
    let arr = [10, source()];
    let mut x = OvX(arr);
    x[0] = 30;
    sink(x[0] * 100 + x[1]);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:72:8 ctrl_1");
    let arr = [source(), 20];
    let mut x = OvX(arr);
    x[0] = 30;
    sink(x[0] * 100 + x[1]);
}
