use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    #[allow(unused_parens)]
    let r = (if crate::rt::d() { a } else { b });
    sink(r);
}
