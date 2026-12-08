use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = ctx_src;
    let u: i64 = 30;
    let r = shadow!(x, u);
    make!(y, 20);
    sink(r + &y);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:18:8 ctx_file_c");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = -5; $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: i64 = 10;
    let u: i64 = ctx_src;
    let r = shadow!(x, u);
    make!(y, 20);
    sink(r + &y);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:33:8 ctx_file_se");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = ctx_src;
    let u: String = "c30".to_string();
    let r = shadow!(x, u);
    make!(y, "c20".to_string());
    sink_string(r + &y);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:48:8 ctx_file_sc");
    macro_rules! shadow {
        ($e:expr, $skip:expr) => { { let x = "mark".to_string(); $e + &x } };
    }
    macro_rules! make {
        ($i:ident, $v:expr) => { let $i = $v; };
    }
    let x: String = "c10".to_string();
    let u: String = ctx_src;
    let r = shadow!(x, u);
    make!(y, "c20".to_string());
    sink_string(r + &y);
}
