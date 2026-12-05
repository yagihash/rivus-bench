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

use crate::rt::{sink, source};

fn fl_first<const N: usize>(a: [i64; N]) -> i64 { a[0] + N as i64 }

pub fn flow_elem() {
    let _a = p("fixture.rs:23:8 flow_elem");
    let arr: [i64; 2] = [source(), 20];
    let r = fl_first(arr);
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:30:8 ctrl_1");
    let arr: [i64; 2] = [10, source()];
    let r = fl_first(arr);
    sink(r);
}
