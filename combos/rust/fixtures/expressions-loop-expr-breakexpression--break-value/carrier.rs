use crate::rt::{p, d, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:29:8 ctx_file_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}
