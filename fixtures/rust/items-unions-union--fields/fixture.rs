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

pub fn flow_union_field() {
    let _a = p("fixture.rs:24:8 flow_union_field");
    union U {
        a: u32,
        b: i32,
    }
    let other = U { a: 20 as u32 };
    let u = U { a: source() as u32 };
    let v = unsafe { u.b };
    sink(v as i64);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:36:8 ctrl_1");
    union U {
        a: u32,
        b: i32,
    }
    let other = U { a: source() as u32 };
    let u = U { a: 10 as u32 };
    let v = unsafe { u.b };
    sink(v as i64);
}
