use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_se");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let z: String = "c30".to_string();
    let r = tail!(x, y, z);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_sc");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { String::new() $( + &$rest )+ };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let z: String = "c30".to_string();
    let r = tail!(x, y, z);
    sink_string(r);
}
