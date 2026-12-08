use crate::rt::{p, d, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("carrier.rs:9:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:19:8 ctx_file_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("carrier.rs:25:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:35:8 ctx_file_se");
    let i1: String = ctx_src;
    let i2: String = "c20".to_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = "c30".to_string();
    v.sort_by(|a, b| {
        let _a = p("carrier.rs:41:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:51:8 ctx_file_sc");
    let i1: String = "c10".to_string();
    let i2: String = "c20".to_string();
    let mut v: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("carrier.rs:57:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}
