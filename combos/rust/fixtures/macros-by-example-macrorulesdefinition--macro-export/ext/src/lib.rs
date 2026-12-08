#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

#[macro_export]
macro_rules! flow_macro_export_arg_pkg_exp {
    ($e:expr) => { $e };
}

pub fn ctx_pkg_e(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:11:8 ctx_pkg_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_pkg_exp!(y);
    let r = crate::flow_macro_export_arg_pkg_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_1_pkg_exp {
    ($e:expr) => { $e };
}

pub fn ctx_pkg_c(ctx_src: i64) {
    let _a = p("ext/src/lib.rs:25:8 ctx_pkg_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_pkg_exp!(y);
    let r = crate::ctrl_1_pkg_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_pkg_exp {
    ($e:expr) => { $e };
}

pub fn ctx_pkg_se(ctx_src: String) {
    let _a = p("ext/src/lib.rs:39:8 ctx_pkg_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_pkg_exp!(y);
    let r = crate::flow_macro_export_arg_string_pkg_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! ctrl_2_pkg_exp {
    ($e:expr) => { $e };
}

pub fn ctx_pkg_sc(ctx_src: String) {
    let _a = p("ext/src/lib.rs:53:8 ctx_pkg_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_pkg_exp!(y);
    let r = crate::ctrl_2_pkg_exp!(x);
    sink_string(r);
}
