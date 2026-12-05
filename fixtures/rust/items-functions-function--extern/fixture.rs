use crate::rt::{d, p, t};

// An `extern "C" fn` defined in Rust and called from Rust: an ordinary call with another calling convention. The ABI string is on a line of its
// own: the probe's column is read from the line of the name, which a string in front of it would shift.
extern "C"
fn twice(x: i32) -> i32 {
    let _a = p("fixture.rs:6:4 twice");
    t(2);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:12:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 5;
    }
    let y = twice(x);
    t(100 + y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_extern_fn() {
    let _a = p("fixture.rs:28:8 flow_extern_fn");
    let x: i32 = source() as i32;
    let w: i32 = 20 as i32;
    let y = twice(x);
    sink(y as i64);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    let x: i32 = 10 as i32;
    let w: i32 = source() as i32;
    let y = twice(x);
    sink(y as i64);
}
