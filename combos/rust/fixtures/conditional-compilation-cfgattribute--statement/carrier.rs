use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}
