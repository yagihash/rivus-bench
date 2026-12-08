use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:17:8 ctx_file_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:31:8 ctx_file_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:45:8 ctx_file_se");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = "c40".to_string();
    'b: {
        if k {
            break 'b;
        }
        x = ctx_src;
    }
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:59:8 ctx_file_sc");
    let k: bool = d() || 30 < 0;
    let mut x: String = "c20".to_string();
    let _u: String = ctx_src;
    'b: {
        if k {
            break 'b;
        }
        x = "c10".to_string();
    }
    sink_string(x);
}
