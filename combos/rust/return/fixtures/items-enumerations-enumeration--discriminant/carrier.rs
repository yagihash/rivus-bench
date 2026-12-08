use crate::rt::{p};

pub fn ctx_file_i(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = ctx_src & 1;
    let u: i64 = 20;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    r
}

pub fn ctx_file_c(ctx_src: i64) -> i64 {
    let _a = p("carrier.rs:21:8 ctx_file_c");
    enum FlK {
        X = 1,
        Y = 5,
        Z,
    }
    let n: i64 = 10 & 1;
    let u: i64 = ctx_src;
    let k = if n == 0 {
        FlK::X
    } else {
        FlK::Y
    };
    let r = k as i64;
    r
}
