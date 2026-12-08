use crate::rt::{p, d, sink, sink_string};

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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let x: String = 'b: {
        if k {
            break 'b ctx_src;
        }
        "c20".to_string()
    };
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:55:8 ctx_file_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let x: String = 'b: {
        if k {
            break 'b "c10".to_string();
        }
        "c20".to_string()
    };
    sink_string(x);
}
