use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    macro_rules! which {
        ($e:expr) => { -5 };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink(first + &second);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:48:8 ctx_file_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    macro_rules! which {
        ($e:expr) => { "mark".to_string() };
    }
    let first = which!(y);
    macro_rules! which {
        ($e:expr) => { $e };
    }
    let second = which!(x);
    sink_string(first + &second);
}
