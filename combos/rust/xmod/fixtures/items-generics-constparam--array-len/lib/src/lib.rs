#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

fn flow_elem_xmod_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("lib/src/lib.rs:6:4 flow_elem_xmod_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:12:8 ctx_xmod_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_xmod_first(arr);
    sink(r);
}

fn ctrl_1_xmod_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("lib/src/lib.rs:21:4 ctrl_1_xmod_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:27:8 ctx_xmod_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_xmod_first(arr);
    sink(r);
}

fn flow_elem_string_xmod_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("lib/src/lib.rs:36:4 flow_elem_string_xmod_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:42:8 ctx_xmod_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_xmod_first(arr);
    sink_string(r);
}

fn ctrl_2_xmod_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("lib/src/lib.rs:51:4 ctrl_2_xmod_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:57:8 ctx_xmod_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_xmod_first(arr);
    sink_string(r);
}
