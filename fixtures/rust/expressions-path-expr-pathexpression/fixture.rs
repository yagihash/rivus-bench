use crate::rt::{d, p, t};

const C: i32 = 5;
static S: i32 = 6;

struct K;

impl K {
    const V: i32 = 7;

    fn make() -> i32 {
        let _a = p("fixture.rs:11:8 make");
        t(5);
        8
    }
}

fn one() -> i32 {
    let _a = p("fixture.rs:18:4 one");
    t(6);
    1
}

pub fn fixture() {
    let _a = p("fixture.rs:24:8 fixture");
    t(1);
    let mut x = 1;
    if d() {
        x = 2;
    }
    // A path names a local variable, a constant, a static, an associated constant or std's (`u8::MAX`); a function item is a value
    // too, and `K::make()` is a call through a path.
    let f: fn() -> i32 = one;
    let _ = f;
    let v = x + C + S + K::V + K::make() + u8::MAX as i32;
    t(100 + v);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

static mut OVG: i64 = 0;

pub fn flow_local() {
    let _a = p("fixture.rs:46:8 flow_local");
    let x: i64 = source();
    let _k = 20;
    let c: i64 = 30;
    unsafe { OVG = c; }
    let g = unsafe { OVG };
    let y = x;
    sink(y ^ g);
}

pub fn flow_static() {
    let _a = p("fixture.rs:57:8 flow_static");
    let x: i64 = 10;
    let _k = 20;
    let c: i64 = source();
    unsafe { OVG = c; }
    let g = unsafe { OVG };
    let y = x;
    sink(y ^ g);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:68:8 ctrl_1");
    let x: i64 = 10;
    let _k = source();
    let c: i64 = 30;
    unsafe { OVG = c; }
    let g = unsafe { OVG };
    let y = x;
    sink(y ^ g);
}
