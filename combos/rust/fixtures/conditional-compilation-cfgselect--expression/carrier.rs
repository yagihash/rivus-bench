use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let n: i64 = cfg_select! {
        false => 10,
        true => ctx_src,
        _ => 0,
    };
    sink(n);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:13:8 ctx_file_c");
    let n: i64 = cfg_select! {
        false => ctx_src,
        true => 20,
        _ => 0,
    };
    sink(n);
}
