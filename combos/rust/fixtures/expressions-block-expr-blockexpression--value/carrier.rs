use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = {
        let _s: i64 = 20;
        ctx_src
    };
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:12:8 ctx_file_c");
    let x: i64 = {
        let _s: i64 = ctx_src;
        10
    };
    sink(x);
}
