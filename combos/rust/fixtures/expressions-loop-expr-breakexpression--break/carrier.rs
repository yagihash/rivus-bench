use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:35:8 ctx_file_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}
