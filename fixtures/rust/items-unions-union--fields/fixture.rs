use crate::rt::{d, p, t};

// The fields of a union share their memory: the bits written through `f` are read through `i`.
union U {
    i: u32,
    f: f32,
}

pub fn fixture() {
    let _a = p("fixture.rs:9:8 fixture");
    t(1);
    let mut u = U { f: 1.0 };
    if d() {
        u = U { f: 2.0 };
    }
    t(unsafe { u.i } as i32 >> 23);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

union FlU {
    i: i64,
    u: u64,
}

pub fn flow_overlap() {
    let _a = p("fixture.rs:29:8 flow_overlap");
    let w = FlU { i: source() };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:38:8 ctrl_1");
    let w = FlU { i: 10 };
    let u: i64 = source();
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}
