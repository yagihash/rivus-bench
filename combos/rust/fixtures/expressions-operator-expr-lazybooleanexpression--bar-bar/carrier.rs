use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:14:8 ctx_file_i");
    let a = (ctx_src & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = 20;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:25:8 ctx_file_c");
    let a = (10 & 1) == 1;
    let b = (30 & 1) == 1;
    let _k = ctx_src;
    let mut s: i64 = 0;
    let r = (a || b) as i64;
    let _t = a || { s = 1; true };
    sink(r * 2 + s);
}
