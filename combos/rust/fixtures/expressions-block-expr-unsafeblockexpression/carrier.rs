use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let w: i64 = 20;
    let ptr = &raw const x;
    let v = unsafe { (*ptr).clone() };
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let x: i64 = 10;
    let w: i64 = ctx_src;
    let ptr = &raw const x;
    let v = unsafe { (*ptr).clone() };
    sink(v);
}
