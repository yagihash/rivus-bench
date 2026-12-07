use crate::rt::{p, sink};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("carrier.rs:7:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:20:8 ctx_file_c");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("carrier.rs:24:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    sink(r);
}
