use crate::rt::{p, sink};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_file_ext(x: i64) -> i64 { x }

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:6:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_file_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_file_ext(x: i64) -> i64 { x }

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_file_ext;
    let r = unsafe { f(a) };
    sink(r);
}
