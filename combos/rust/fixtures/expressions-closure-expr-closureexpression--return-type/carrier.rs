use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let u: i64 = 20;
    let f = |x: i64| -> i64 {
        let _a = p("carrier.rs:6:13 closure");
        x
    };
    let a: i64 = ctx_src;
    let r = f(a);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    let u: i64 = ctx_src;
    let f = |x: i64| -> i64 {
        let _a = p("carrier.rs:18:13 closure");
        x
    };
    let a: i64 = 10;
    let r = f(a);
    sink(r);
}
