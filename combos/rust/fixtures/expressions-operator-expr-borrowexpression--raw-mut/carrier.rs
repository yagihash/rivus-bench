use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut x: i64 = ctx_src;
    let _k = 30;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    sink(if crate::rt::d() { seen } else { x });
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    let mut x: i64 = 10;
    let _k = ctx_src;
    let p = &raw mut x;
    let seen = unsafe { (*p).clone() };
    unsafe { *p = 20; }
    sink(if crate::rt::d() { seen } else { x });
}
