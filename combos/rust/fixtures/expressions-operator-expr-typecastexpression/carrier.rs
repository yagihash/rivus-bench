use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:11:8 ctx_file_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}
