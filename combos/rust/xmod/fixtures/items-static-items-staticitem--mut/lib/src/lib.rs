#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    static mut FL_S: i64 = 0;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink(r);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:19:8 ctx_xmod_c");
    static mut FL_S: i64 = 0;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink(r);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:32:8 ctx_xmod_se");
    static mut FL_S: String = String::new();
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink_string(r);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:45:8 ctx_xmod_sc");
    static mut FL_S: String = String::new();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink_string(r);
}
