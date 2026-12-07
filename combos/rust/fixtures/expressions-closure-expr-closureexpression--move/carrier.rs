use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("carrier.rs:6:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("carrier.rs:19:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}
