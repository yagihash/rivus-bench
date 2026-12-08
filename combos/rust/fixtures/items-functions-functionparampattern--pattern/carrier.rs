use crate::rt::{p, sink, sink_string};

fn flow_part_first_file_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:5:8 ctx_file_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let r = flow_part_first_file_cat((a, b));
    sink(r);
}

fn ctrl_1_file_cat((a, b): (i64, i64)) -> i64 { a + &b }

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:16:8 ctx_file_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let r = ctrl_1_file_cat((a, b));
    sink(r);
}

fn flow_part_first_string_file_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = flow_part_first_string_file_cat((a, b));
    sink_string(r);
}

fn ctrl_2_file_cat((a, b): (String, String)) -> String { a + &b }

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:38:8 ctx_file_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let r = ctrl_2_file_cat((a, b));
    sink_string(r);
}
