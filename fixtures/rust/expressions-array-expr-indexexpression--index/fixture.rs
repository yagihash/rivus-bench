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

use crate::rt::{sink, source};

struct OvX([i64; 2]);

impl std::ops::Index<usize> for OvX {
    type Output = i64;
    fn index(&self, i: usize) -> &i64 {
        let _a = p("fixture.rs:34:8 index");
        &self.0[i]
    }
}

pub fn flow_first() {
    let _a = p("fixture.rs:40:8 flow_first");
    let _k = 30;
    let arr = [source(), 20];
    let x = OvX(arr);
    sink(x[0] * 100 + x[1]);
}

pub fn flow_second() {
    let _a = p("fixture.rs:48:8 flow_second");
    let _k = 30;
    let arr = [10, source()];
    let x = OvX(arr);
    sink(x[0] * 100 + x[1]);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:56:8 ctrl_1");
    let _k = source();
    let arr = [10, 20];
    let x = OvX(arr);
    sink(x[0] * 100 + x[1]);
}
