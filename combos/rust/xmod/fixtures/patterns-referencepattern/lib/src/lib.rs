#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = ctx_src;
    let z: String = y.clone() + x;
    sink_string(z);
}
