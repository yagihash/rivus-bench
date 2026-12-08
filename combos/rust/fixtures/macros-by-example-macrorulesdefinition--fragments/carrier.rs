use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    sink(r + &m);
}

pub fn ctx_file_i(ctx_src: i64) {
    let _a = p("carrier.rs:22:8 ctx_file_i");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let u: i64 = 30;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    sink(r + &m);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:41:8 ctx_file_c");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = 0;
    let mark = -5;
    let m = arm!(y & 1 => 1, zero, mark);
    sink(r + &m);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:60:8 ctx_file_se");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = ctx_src;
    let y: i64 = 20;
    let u: String = "c30".to_string();
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:79:8 ctx_file_sc");
    macro_rules! blk {
        ($b:block) => { $b };
    }
    macro_rules! arm {
        ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
    }
    let x: String = "c10".to_string();
    let y: i64 = 20;
    let u: String = ctx_src;
    let other = blk!({ u });
    let r = blk!({ x });
    let zero = String::new();
    let mark = "mark".to_string();
    let m = arm!(y & 1 => 1, zero, mark);
    sink_string(r + &m);
}
