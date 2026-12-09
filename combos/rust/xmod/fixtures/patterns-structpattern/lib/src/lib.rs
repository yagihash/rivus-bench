#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let s = S { a, b };
    let _u: i64 = 30;
    let S { a, b: r } = s;
    let z: i64 = a + &r;
    sink(z);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:21:8 ctx_xmod_c");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let s = S { a, b };
    let _u: i64 = ctx_src;
    let S { a, b: r } = s;
    let z: i64 = a + &r;
    sink(z);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:36:8 ctx_xmod_se");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let s = S { a, b };
    let _u: String = "c30".to_string();
    let S { a, b: r } = s;
    let z: String = a + &r;
    sink_string(z);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:51:8 ctx_xmod_sc");
    struct S<T> {
        a: T,
        b: T,
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let s = S { a, b };
    let _u: String = ctx_src;
    let S { a, b: r } = s;
    let z: String = a + &r;
    sink_string(z);
}
