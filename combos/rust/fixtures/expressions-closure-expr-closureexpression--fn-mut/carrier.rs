use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("carrier.rs:7:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("carrier.rs:22:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}
