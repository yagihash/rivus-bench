use crate::rt::{p, sink};

unsafe fn flow_arg_file_id(a: i64) -> i64 { a }

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:5:8 ctx_file_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_file_id(a) };
    sink(r);
}

unsafe fn ctrl_1_file_id(a: i64) -> i64 { a }

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_file_id(a) };
    sink(r);
}
