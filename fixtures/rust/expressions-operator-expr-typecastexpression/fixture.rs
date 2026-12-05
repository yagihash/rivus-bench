use crate::rt::{d, p, t};

// `as` converts between built-in types and calls nothing: 300 does not fit u8 and wraps to 44, and a float
// saturates at the bounds of the integer type. Both values come from a decision, so the marks differ in each run.
pub fn fixture() {
    let _a = p("fixture.rs:5:8 fixture");
    t(1);
    let mut a: i32 = 5;
    let mut f: f64 = 2.5;
    if d() {
        a = 300;
        f = 1e10;
    }
    let b = a as u8;
    let g = f as i32;
    t(100 + b as i32);
    t(200 + (g % 100));
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_operand() {
    let _a = p("fixture.rs:25:8 flow_operand");
    let a: i64 = source();
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:33:8 ctrl_1");
    let a: i64 = 10;
    let _k = source();
    let r = a as u8 as i64;
    sink(r);
}
