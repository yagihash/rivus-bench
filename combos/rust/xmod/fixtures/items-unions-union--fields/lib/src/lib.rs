#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: ctx_src };
    let u: i64 = 20;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    union FlU {
        i: i64,
        u: u64,
    }
    let w = FlU { i: 10 };
    let u: i64 = ctx_src;
    let r = unsafe { w.u };
    let s = r as i64;
    sink(s);
}
