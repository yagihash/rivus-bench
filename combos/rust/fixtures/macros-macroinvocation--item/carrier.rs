use crate::rt::{p, sink, sink_string};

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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:37:8 ctx_file_se");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: String) -> String {
                let _a = p("carrier.rs:41:16 alpha");
                n + &"mark".to_string()
            }
        };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    declare!(y);
    let r = alpha(x);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:54:8 ctx_file_sc");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: String) -> String {
                let _a = p("carrier.rs:58:16 alpha");
                n + &"mark".to_string()
            }
        };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    declare!(y);
    let r = alpha(x);
    sink_string(r);
}
