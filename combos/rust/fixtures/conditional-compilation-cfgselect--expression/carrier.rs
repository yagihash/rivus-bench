use crate::rt::{p, sink, sink_string};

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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:23:8 ctx_file_se");
    let n: String = cfg_select! {
        false => "c10".to_string(),
        true => ctx_src,
        _ => String::new(),
    };
    sink_string(n);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_sc");
    let n: String = cfg_select! {
        false => ctx_src,
        true => "c20".to_string(),
        _ => String::new(),
    };
    sink_string(n);
}
