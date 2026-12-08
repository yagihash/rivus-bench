use crate::rt::{p, d};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let _k = 30;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let t = (a, b);
    if crate::rt::d() { t.0 } else { t.1 }
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let _k = ctx_src;
    let a: i64 = 10;
    let b: i64 = 20;
    let t = (a, b);
    if crate::rt::d() { t.0 } else { t.1 }
}
