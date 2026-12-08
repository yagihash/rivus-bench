use crate::rt::{p, d, sink, sink_string};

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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:67:8 ctx_file_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}
