use crate::rt::{p, sink};

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_i");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_c");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}
