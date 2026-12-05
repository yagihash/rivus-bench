use crate::rt::{d, p, t};

// A type of the fixture with its own `Drop`. The mark in `drop` is the one the value is made with, so the marks of the
// run give the order of the drops.
struct D(i32);

impl Drop for D {
    fn drop(&mut self) {
        let _a = p("fixture.rs:8:8 drop");
        t(self.0);
    }
}

// A slice is borrowed: the function reads through `&[D]` and nothing is dropped when it returns; the owner of the array drops its elements.
fn first(xs: &[D]) -> i32 {
    let _a = p("fixture.rs:15:4 first");
    t(3);
    xs[0].0
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let x = D(11);
    let y = D(12);
    let a = [x, y];
    t(2);
    let mut n = 0;
    if d() {
        n = first(&a[..]);
    }
    t(100 + n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_elem_first() {
    let _a = p("fixture.rs:40:8 flow_elem_first");
    let arr: [i64; 2] = [source(), 20];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0];
    let y = s[1];
    sink(x - y);
}

pub fn flow_elem_second() {
    let _a = p("fixture.rs:50:8 flow_elem_second");
    let arr: [i64; 2] = [10, source()];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0];
    let y = s[1];
    sink(x - y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:60:8 ctrl_1");
    let arr: [i64; 2] = [10, 20];
    let u: i64 = source();
    let s: &[i64] = &arr;
    let x = s[0];
    let y = s[1];
    sink(x - y);
}
