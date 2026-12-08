use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = 30;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let mut x: &i64 = &a;
    let r: &&i64 = &x;
    let &y = r;
    x = &b;
    let _u: i64 = ctx_src;
    let z: i64 = y.clone() + x;
    sink(z);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:29:8 ctx_file_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = "c30".to_string();
    let z: String = y.clone() + x;
    sink_string(z);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:42:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let mut x: &String = &a;
    let r: &&String = &x;
    let &y = r;
    x = &b;
    let _u: String = ctx_src;
    let z: String = y.clone() + x;
    sink_string(z);
}
