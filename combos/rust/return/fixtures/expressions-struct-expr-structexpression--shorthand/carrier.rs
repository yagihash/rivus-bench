use crate::rt::{p, d};

pub fn ctx_file_e(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = 30;
    let f: i64 = ctx_src;
    let g: i64 = 20;
    let s = OvS { f, g };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let _k = ctx_src;
    let f: i64 = 10;
    let g: i64 = 20;
    let s = OvS { f, g };
    if crate::rt::d() { s.f } else { s.g }
}
