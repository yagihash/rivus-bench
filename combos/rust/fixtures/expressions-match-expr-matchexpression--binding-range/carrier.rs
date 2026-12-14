use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = match ctx_src {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    let x: i64 = match 20 {
        n @ 100.. => n,
        _ => 10,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
