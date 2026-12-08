use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let r = add!(x, y, u);
    sink(r);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:15:8 ctx_file_c");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let r = add!(x, y, u);
    sink(r);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:27:8 ctx_file_se");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = add!(x, y, u);
    sink_string(r);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:39:8 ctx_file_sc");
    macro_rules! add {
        ($a:expr, $b:expr, $skip:expr) => { $a + &$b };
    }
    let x: String = "c10".to_string();
    let y: String = "c20".to_string();
    let u: String = ctx_src;
    let r = add!(x, y, u);
    sink_string(r);
}
